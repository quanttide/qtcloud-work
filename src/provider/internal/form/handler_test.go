package form

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-work-provider/internal/auth"
	"github.com/quanttide/qtcloud-work-provider/internal/store"
)

const (
	testToken   = "test-form-token"
	testBaseURL = "https://lite.example.test"
)

func newTestMux(t *testing.T) (*http.ServeMux, *store.FileStore, *Handler) {
	t.Helper()
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	authn, err := auth.New(auth.Config{LegacyToken: testToken})
	if err != nil {
		t.Fatalf("auth: %v", err)
	}
	h := NewHandler(st, authn, testBaseURL)
	mux := http.NewServeMux()
	h.Register(mux)
	return mux, st, h
}

func do(mux *http.ServeMux, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(auth.LegacyHeader, testToken)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func decodeForm(t *testing.T, rec *httptest.ResponseRecorder) Form {
	t.Helper()
	var form Form
	if err := json.Unmarshal(rec.Body.Bytes(), &form); err != nil {
		t.Fatalf("响应不是 Form: %v; %s", err, rec.Body.String())
	}
	return form
}

func decodeErrorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var payload struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("错误体不是 {\"error\":{code,message}}: %v; %s", err, rec.Body.String())
	}
	if payload.Error.Message == "" {
		t.Fatalf("错误体缺少 message: %s", rec.Body.String())
	}
	return payload.Error.Code
}

func createForm(t *testing.T, mux *http.ServeMux, body string) Form {
	t.Helper()
	rec := do(mux, http.MethodPost, "/forms", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("创建表单 = %d %s", rec.Code, rec.Body.String())
	}
	return decodeForm(t, rec)
}

func TestFormsRequireServiceJWT(t *testing.T) {
	mux, _, _ := newTestMux(t)

	req := httptest.NewRequest(http.MethodGet, "/forms", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("无凭据 = %d, want 401", rec.Code)
	}
	if code := decodeErrorCode(t, rec); code != "unauthorized" {
		t.Fatalf("无凭据 code = %s", code)
	}

	req = httptest.NewRequest(http.MethodGet, "/forms", nil)
	req.Header.Set(auth.LegacyHeader, "wrong")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("错误过渡令牌 = %d, want 401", rec.Code)
	}

	// 服务 JWT：scope 不足回 403，合法 scope 通过
	priv, pemText := jwtTestKey(t)
	authn, err := auth.New(auth.Config{PublicKeyPEM: pemText})
	if err != nil {
		t.Fatal(err)
	}
	jwtMux := http.NewServeMux()
	NewHandler(mustStore(t), authn, testBaseURL).Register(jwtMux)

	req = httptest.NewRequest(http.MethodGet, "/forms", nil)
	req.Header.Set("Authorization", "Bearer "+signJWT(t, priv, serviceClaims("work:read")))
	rec = httptest.NewRecorder()
	jwtMux.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("scope 不足 = %d, want 403", rec.Code)
	}
	if code := decodeErrorCode(t, rec); code != "forbidden" {
		t.Fatalf("scope 不足 code = %s", code)
	}

	req = httptest.NewRequest(http.MethodGet, "/forms", nil)
	req.Header.Set("Authorization", "Bearer "+signJWT(t, priv, serviceClaims(auth.ScopeProvider)))
	rec = httptest.NewRecorder()
	jwtMux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("合法服务 JWT = %d %s", rec.Code, rec.Body.String())
	}
}

func mustStore(t *testing.T) *store.FileStore {
	t.Helper()
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	return st
}

func TestFormLifecycle(t *testing.T) {
	mux, st, h := newTestMux(t)
	clock := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	h.now = func() time.Time { return clock }

	created := createForm(t, mux, `{
		"title": "活动报名",
		"description": "请如实填写",
		"fields": [
			{"id": "name", "label": "姓名", "type": "text", "required": true},
			{"id": "role", "label": "身份", "type": "select", "required": true, "options": ["学生", "教师"]}
		]
	}`)
	if !strings.HasPrefix(created.ID, "fm-") {
		t.Fatalf("表单 id = %q", created.ID)
	}
	if created.Status != StatusDraft || created.Link != nil || created.PublishedAt != nil || created.ClosedAt != nil {
		t.Fatalf("新表单状态不对: %+v", created)
	}
	if created.CreatedAt != "2026-12-29T10:00:00Z" || created.UpdatedAt != created.CreatedAt {
		t.Fatalf("时间戳不对: %+v", created)
	}
	if len(created.Fields) != 2 || created.Fields[0].ID != "name" || !created.Fields[0].Required || created.Fields[1].Options[1] != "教师" {
		t.Fatalf("字段不对: %+v", created.Fields)
	}
	if !strings.Contains(mustGet(t, mux, "/forms/"+created.ID), `"description":"请如实填写"`) {
		t.Fatalf("读取表单未返回说明")
	}

	// 列表按 updatedAt 倒序
	clock = clock.Add(time.Second)
	second := createForm(t, mux, `{"title":"作业收集"}`)
	list := do(mux, http.MethodGet, "/forms", "")
	if list.Code != http.StatusOK {
		t.Fatalf("列表 = %d", list.Code)
	}
	var listed struct {
		Forms []Form `json:"forms"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Forms) != 2 || listed.Forms[0].ID != second.ID {
		t.Fatalf("列表顺序 = %+v", listed.Forms)
	}

	// 修改标题、说明与字段：fields 完整替换，状态与链接不变
	clock = clock.Add(time.Second)
	patched := do(mux, http.MethodPatch, "/forms/"+created.ID, `{
		"title": "活动报名（秋季）",
		"description": "",
		"fields": [
			{"id": "name", "label": "姓名", "type": "text", "required": true},
			{"id": "role", "label": "身份", "type": "select", "required": true, "options": ["学生", "教师"]},
			{"id": "note", "label": "备注", "type": "textarea"}
		]
	}`)
	if patched.Code != http.StatusOK {
		t.Fatalf("修改表单 = %d %s", patched.Code, patched.Body.String())
	}
	updated := decodeForm(t, patched)
	if updated.Title != "活动报名（秋季）" || updated.Description != "" || len(updated.Fields) != 3 {
		t.Fatalf("修改后表单 = %+v", updated)
	}
	if updated.Status != StatusDraft || updated.Link != nil || updated.UpdatedAt != "2026-12-29T10:00:02Z" {
		t.Fatalf("修改不应改状态/链接: %+v", updated)
	}

	// 发布：生成填写链接
	clock = clock.Add(time.Second)
	published := do(mux, http.MethodPost, "/forms/"+created.ID+"/publish", "")
	if published.Code != http.StatusOK {
		t.Fatalf("发布 = %d %s", published.Code, published.Body.String())
	}
	pub := decodeForm(t, published)
	if pub.Status != StatusPublished || pub.Link == nil || pub.PublishedAt == nil || pub.ClosedAt != nil {
		t.Fatalf("发布后 = %+v", pub)
	}
	if !strings.HasPrefix(*pub.Link, testBaseURL+"/form/") {
		t.Fatalf("填写链接 = %q", *pub.Link)
	}
	link := *pub.Link
	token := strings.TrimPrefix(link, testBaseURL+"/form/")
	if len(token) < 32 {
		t.Fatalf("填写令牌过短: %q", token)
	}
	raw, err := st.GetObject(formKey(created.ID))
	if err != nil {
		t.Fatalf("表单对象: %v", err)
	}
	if !strings.Contains(string(raw), `"token": "`+token+`"`) {
		t.Fatalf("表单对象未保存填写令牌: %s", raw)
	}
	if strings.Contains(string(raw), `"link"`) {
		t.Fatalf("表单对象不应保存派生链接: %s", raw)
	}

	// 已发布再次发布：幂等，链接与时间不变
	clock = clock.Add(time.Second)
	again := do(mux, http.MethodPost, "/forms/"+created.ID+"/publish", "")
	if again.Code != http.StatusOK {
		t.Fatalf("再次发布 = %d %s", again.Code, again.Body.String())
	}
	againForm := decodeForm(t, again)
	if againForm.Link == nil || *againForm.Link != link || againForm.UpdatedAt != pub.UpdatedAt || *againForm.PublishedAt != *pub.PublishedAt {
		t.Fatalf("再次发布应幂等: %+v", againForm)
	}

	// 关闭：记录 closedAt
	clock = clock.Add(time.Second)
	closed := do(mux, http.MethodPost, "/forms/"+created.ID+"/close", "")
	if closed.Code != http.StatusOK {
		t.Fatalf("关闭 = %d %s", closed.Code, closed.Body.String())
	}
	closedForm := decodeForm(t, closed)
	if closedForm.Status != StatusClosed || closedForm.ClosedAt == nil || *closedForm.ClosedAt != "2026-12-29T10:00:05Z" {
		t.Fatalf("关闭后 = %+v", closedForm)
	}
	if closedForm.Link == nil || *closedForm.Link != link {
		t.Fatalf("关闭后应保留原链接: %+v", closedForm)
	}

	// 已关闭再次关闭：幂等
	clock = clock.Add(time.Second)
	closedAgain := do(mux, http.MethodPost, "/forms/"+created.ID+"/close", "")
	if closedAgain.Code != http.StatusOK {
		t.Fatalf("再次关闭 = %d", closedAgain.Code)
	}
	closedAgainForm := decodeForm(t, closedAgain)
	if closedAgainForm.UpdatedAt != closedForm.UpdatedAt || *closedAgainForm.ClosedAt != *closedForm.ClosedAt {
		t.Fatalf("再次关闭应幂等: %+v", closedAgainForm)
	}

	// 已关闭重新发布：沿用原链接，清空 closedAt，刷新 publishedAt
	clock = clock.Add(time.Second)
	republished := do(mux, http.MethodPost, "/forms/"+created.ID+"/publish", "")
	if republished.Code != http.StatusOK {
		t.Fatalf("重新发布 = %d %s", republished.Code, republished.Body.String())
	}
	repubForm := decodeForm(t, republished)
	if repubForm.Status != StatusPublished || repubForm.ClosedAt != nil {
		t.Fatalf("重新发布后 = %+v", repubForm)
	}
	if repubForm.Link == nil || *repubForm.Link != link {
		t.Fatalf("重新发布应沿用原链接: %v, want %q", repubForm.Link, link)
	}
	if repubForm.PublishedAt == nil || *repubForm.PublishedAt != "2026-12-29T10:00:07Z" {
		t.Fatalf("重新发布 publishedAt = %v", repubForm.PublishedAt)
	}
}

func mustGet(t *testing.T, mux *http.ServeMux, target string) string {
	t.Helper()
	rec := do(mux, http.MethodGet, target, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d %s", target, rec.Code, rec.Body.String())
	}
	return rec.Body.String()
}

func TestFormStateConflicts(t *testing.T) {
	mux, _, _ := newTestMux(t)

	draft := createForm(t, mux, `{"title":"空表单"}`)
	if len(draft.Fields) != 0 {
		t.Fatalf("fields 默认应为空数组: %+v", draft.Fields)
	}

	rec := do(mux, http.MethodPost, "/forms/"+draft.ID+"/publish", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("无字段发布 = %d %s", rec.Code, rec.Body.String())
	}
	if code := decodeErrorCode(t, rec); code != "invalid_request" {
		t.Fatalf("无字段发布 code = %s", code)
	}

	rec = do(mux, http.MethodPost, "/forms/"+draft.ID+"/close", "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("草稿关闭 = %d %s", rec.Code, rec.Body.String())
	}
	if code := decodeErrorCode(t, rec); code != "conflict" {
		t.Fatalf("草稿关闭 code = %s", code)
	}

	// 有字段的表单修改为无字段后也不能发布
	withField := createForm(t, mux, `{"title":"有字段","fields":[{"id":"name","label":"姓名","type":"text"}]}`)
	rec = do(mux, http.MethodPatch, "/forms/"+withField.ID, `{"fields":[]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("清空字段 = %d %s", rec.Code, rec.Body.String())
	}
	if got := decodeForm(t, rec); len(got.Fields) != 0 {
		t.Fatalf("清空字段后 = %+v", got.Fields)
	}
	rec = do(mux, http.MethodPost, "/forms/"+withField.ID+"/publish", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("清空字段后发布 = %d %s", rec.Code, rec.Body.String())
	}
}

func TestFormNotFound(t *testing.T) {
	mux, _, _ := newTestMux(t)

	cases := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/forms/fm-missing", ""},
		{http.MethodPatch, "/forms/fm-missing", `{"title":"x"}`},
		{http.MethodPost, "/forms/fm-missing/publish", ""},
		{http.MethodPost, "/forms/fm-missing/close", ""},
	}
	for _, tc := range cases {
		rec := do(mux, tc.method, tc.path, tc.body)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s %s = %d %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
		if code := decodeErrorCode(t, rec); code != "not_found" {
			t.Fatalf("%s %s code = %s", tc.method, tc.path, code)
		}
	}
}

func TestFormCreateValidation(t *testing.T) {
	long := func(n int) string { return strings.Repeat("字", n) }
	fields := func(n int) string {
		items := make([]string, 0, n)
		for i := 0; i < n; i++ {
			items = append(items, fmt.Sprintf(`{"id":"f%d","label":"字段%d","type":"text"}`, i, i))
		}
		return "[" + strings.Join(items, ",") + "]"
	}
	options := func(n int) string {
		items := make([]string, 0, n)
		for i := 0; i < n; i++ {
			items = append(items, fmt.Sprintf(`"选项%d"`, i))
		}
		return "[" + strings.Join(items, ",") + "]"
	}

	cases := []struct {
		name string
		body string
	}{
		{"缺少标题", `{}`},
		{"标题过长", fmt.Sprintf(`{"title":%q}`, long(201))},
		{"说明过长", fmt.Sprintf(`{"title":"t","description":%q}`, long(1001))},
		{"字段 id 以数字开头", `{"title":"t","fields":[{"id":"1name","label":"x","type":"text"}]}`},
		{"字段 id 含连字符", `{"title":"t","fields":[{"id":"user-name","label":"x","type":"text"}]}`},
		{"字段 id 过长", `{"title":"t","fields":[{"id":"` + strings.Repeat("a", 65) + `","label":"x","type":"text"}]}`},
		{"字段 id 重复", `{"title":"t","fields":[{"id":"a","label":"x","type":"text"},{"id":"a","label":"y","type":"text"}]}`},
		{"字段名称为空", `{"title":"t","fields":[{"id":"a","label":" ","type":"text"}]}`},
		{"字段名称过长", fmt.Sprintf(`{"title":"t","fields":[{"id":"a","label":%q,"type":"text"}]}`, long(101))},
		{"字段类型非法", `{"title":"t","fields":[{"id":"a","label":"x","type":"rich"}]}`},
		{"单选无选项", `{"title":"t","fields":[{"id":"a","label":"x","type":"select"}]}`},
		{"单选空选项", `{"title":"t","fields":[{"id":"a","label":"x","type":"select","options":[]}]}`},
		{"单选选项重复", `{"title":"t","fields":[{"id":"a","label":"x","type":"select","options":["a","a"]}]}`},
		{"单选选项为空", `{"title":"t","fields":[{"id":"a","label":"x","type":"select","options":["a",""]}]}`},
		{"单选选项过多", `{"title":"t","fields":[{"id":"a","label":"x","type":"select","options":` + options(101) + `}]}`},
		{"文本字段带选项", `{"title":"t","fields":[{"id":"a","label":"x","type":"text","options":["a"]}]}`},
		{"字段过多", `{"title":"t","fields":` + fields(101) + `}`},
		{"非法 JSON", `{"title":`},
	}
	for _, tc := range cases {
		rec := do(muxFor(t), http.MethodPost, "/forms", tc.body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s = %d %s", tc.name, rec.Code, rec.Body.String())
		}
		if code := decodeErrorCode(t, rec); code != "invalid_request" {
			t.Fatalf("%s code = %s", tc.name, code)
		}
	}
}

func muxFor(t *testing.T) *http.ServeMux {
	t.Helper()
	mux, _, _ := newTestMux(t)
	return mux
}

func TestFormCreateBoundariesAccepted(t *testing.T) {
	mux, _, _ := newTestMux(t)
	chinese := strings.Repeat("字", 200)
	desc := strings.Repeat("说", 1000)
	body := fmt.Sprintf(`{"title":%q,"description":%q,"fields":[{"id":"note","label":%q,"type":"textarea"}]}`,
		chinese, desc, strings.Repeat("名", 100))
	rec := do(mux, http.MethodPost, "/forms", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("边界值应接受: %d %s", rec.Code, rec.Body.String())
	}
	form := decodeForm(t, rec)
	if form.Title != chinese || form.Description != desc {
		t.Fatalf("边界值被改写: %+v", form)
	}
}

func TestFormPatchValidation(t *testing.T) {
	mux, _, _ := newTestMux(t)
	form := createForm(t, mux, `{"title":"t","fields":[{"id":"a","label":"x","type":"text"}]}`)

	cases := []struct {
		name string
		body string
	}{
		{"空请求体", `{}`},
		{"仅未知字段", `{"status":"published"}`},
		{"标题为空", `{"title":""}`},
		{"说明过长", fmt.Sprintf(`{"description":%q}`, strings.Repeat("字", 1001))},
		{"字段非法", `{"fields":[{"id":"a","label":"x","type":"select"}]}`},
		{"字段重复", `{"fields":[{"id":"a","label":"x","type":"text"},{"id":"a","label":"y","type":"text"}]}`},
		{"非法 JSON", `{"title":`},
	}
	for _, tc := range cases {
		rec := do(mux, http.MethodPatch, "/forms/"+form.ID, tc.body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s = %d %s", tc.name, rec.Code, rec.Body.String())
		}
		if code := decodeErrorCode(t, rec); code != "invalid_request" {
			t.Fatalf("%s code = %s", tc.name, code)
		}
	}

	// description 可以是空字符串（提供即为修改）
	rec := do(mux, http.MethodPatch, "/forms/"+form.ID, `{"description":""}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("清空说明 = %d %s", rec.Code, rec.Body.String())
	}
	if got := decodeForm(t, rec); got.Description != "" {
		t.Fatalf("清空说明后 = %+v", got)
	}
}

func TestFormRequestBodyTooLarge(t *testing.T) {
	mux, _, _ := newTestMux(t)
	body := `{"title":"t","description":"` + strings.Repeat("a", 1<<20) + `"}`
	rec := do(mux, http.MethodPost, "/forms", body)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("超限请求体 = %d %s", rec.Code, rec.Body.String())
	}
	if code := decodeErrorCode(t, rec); code != "payload_too_large" {
		t.Fatalf("超限请求体 code = %s", code)
	}
}

func jwtTestKey(t *testing.T) (*rsa.PrivateKey, string) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	return priv, string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
}

func signJWT(t *testing.T, key *rsa.PrivateKey, claims map[string]any) string {
	t.Helper()
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	payload, _ := json.Marshal(claims)
	unsigned := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	sum := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func serviceClaims(scope string) map[string]any {
	now := time.Now()
	return map[string]any{
		"iss":   auth.DefaultServiceIssuer,
		"sub":   "qtcloud-provider",
		"aud":   auth.DefaultServiceAudience,
		"scope": scope,
		"iat":   now.Unix(),
		"exp":   now.Add(15 * time.Minute).Unix(),
	}
}
