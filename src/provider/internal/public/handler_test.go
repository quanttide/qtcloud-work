package public

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-work-provider/internal/auth"
	"github.com/quanttide/qtcloud-work-provider/internal/form"
	"github.com/quanttide/qtcloud-work-provider/internal/store"
	"github.com/quanttide/qtcloud-work-provider/internal/table"
)

const testToken = "test-public-token"

func newPublicMux(t *testing.T) (*http.ServeMux, *store.FileStore, *table.Handler) {
	t.Helper()
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	tableHandler := table.NewHandler(st, nil)
	mux := http.NewServeMux()
	NewHandler(st, tableHandler).Register(mux)
	return mux, st, tableHandler
}

func seedForm(t *testing.T, st store.Store, id, token, status string, fields []form.Field) *form.StoredForm {
	t.Helper()
	sf := &form.StoredForm{
		ID:          id,
		Title:       "测试表单",
		Description: "请如实填写",
		Status:      status,
		Token:       token,
		Fields:      fields,
		CreatedAt:   "2026-12-29T09:00:00Z",
		UpdatedAt:   "2026-12-29T09:00:00Z",
	}
	raw, err := json.MarshalIndent(sf, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.PutObject("forms/"+id+".json", raw); err != nil {
		t.Fatal(err)
	}
	return sf
}

func doPublic(mux *http.ServeMux, method, target, body, contentType string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func errorInfo(t *testing.T, rec *httptest.ResponseRecorder) (string, string) {
	t.Helper()
	var payload struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("错误体不合法: %v; %s", err, rec.Body.String())
	}
	if payload.Error.Code == "" || payload.Error.Message == "" {
		t.Fatalf("错误体缺少 code/message: %s", rec.Body.String())
	}
	return payload.Error.Code, payload.Error.Message
}

func assertError(t *testing.T, rec *httptest.ResponseRecorder, status int, code, messagePart string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("状态 = %d, want %d; %s", rec.Code, status, rec.Body.String())
	}
	gotCode, gotMessage := errorInfo(t, rec)
	if gotCode != code {
		t.Fatalf("code = %s, want %s; %s", gotCode, code, rec.Body.String())
	}
	if messagePart != "" && !strings.Contains(gotMessage, messagePart) {
		t.Fatalf("message = %q, 应包含 %q", gotMessage, messagePart)
	}
}

func submitBody(t *testing.T, data map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"data": data})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

type submitResponse struct {
	RecordID    string `json:"recordId"`
	SubmittedAt string `json:"submittedAt"`
}

func TestPublicFormReadOnlyPublicFields(t *testing.T) {
	mux, st, _ := newPublicMux(t)
	fields := []form.Field{
		{ID: "name", Label: "姓名", Type: form.TypeText, Required: true},
		{ID: "role", Label: "身份", Type: form.TypeSelect, Required: true, Options: []string{"学生", "教师"}},
	}
	seedForm(t, st, "fm-pub", "tok-pub", form.StatusPublished, fields)
	seedForm(t, st, "fm-closed", "tok-closed", form.StatusClosed, fields)
	seedForm(t, st, "fm-draft", "tok-draft", form.StatusDraft, fields)

	// 公开读取不需要服务凭据；只返回公开字段
	rec := doPublic(mux, http.MethodGet, "/public/forms/tok-pub", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("公开读取 = %d %s", rec.Code, rec.Body.String())
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if len(raw) != 4 || raw["status"] == nil || raw["title"] == nil || raw["description"] == nil || raw["fields"] == nil {
		t.Fatalf("公开读取不应返回管理字段: %s", rec.Body.String())
	}
	var payload publicForm
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Status != form.StatusPublished || payload.Title != "测试表单" || payload.Description != "请如实填写" || len(payload.Fields) != 2 {
		t.Fatalf("公开表单内容不对: %+v", payload)
	}
	if payload.Fields[1].Type != form.TypeSelect || len(payload.Fields[1].Options) != 2 {
		t.Fatalf("公开字段不对: %+v", payload.Fields[1])
	}

	closed := doPublic(mux, http.MethodGet, "/public/forms/tok-closed", "", "")
	if closed.Code != http.StatusOK {
		t.Fatalf("已关闭表单读取 = %d %s", closed.Code, closed.Body.String())
	}
	var closedForm publicForm
	if err := json.Unmarshal(closed.Body.Bytes(), &closedForm); err != nil || closedForm.Status != form.StatusClosed {
		t.Fatalf("已关闭表单应返回 status=closed: %v %s", err, closed.Body.String())
	}

	// 草稿令牌不可访问；无效令牌错误不回显令牌
	for _, token := range []string{"tok-draft", "tok-missing"} {
		rec := doPublic(mux, http.MethodGet, "/public/forms/"+token, "", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("令牌 %s 读取 = %d, want 404", token, rec.Code)
		}
		code, _ := errorInfo(t, rec)
		if code != "not_found" {
			t.Fatalf("令牌 %s code = %s", token, code)
		}
		if strings.Contains(rec.Body.String(), token) {
			t.Fatalf("错误响应不应包含令牌: %s", rec.Body.String())
		}
	}
}

func TestPublicSubmitValidation(t *testing.T) {
	mux, st, _ := newPublicMux(t)
	fields := []form.Field{
		{ID: "name", Label: "姓名", Type: form.TypeText, Required: true},
		{ID: "bio", Label: "简介", Type: form.TypeTextarea},
		{ID: "age", Label: "年龄", Type: form.TypeNumber},
		{ID: "role", Label: "身份", Type: form.TypeSelect, Required: true, Options: []string{"学生", "教师"}},
		{ID: "tags", Label: "标签", Type: form.TypeMultiselect, Options: []string{"a", "b", "c"}},
		{ID: "birthday", Label: "生日", Type: form.TypeDate},
		{ID: "proof", Label: "附件", Type: form.TypeFile},
	}
	seedForm(t, st, "fm-sub", "tok-sub", form.StatusPublished, fields)
	submitURL := "/public/forms/tok-sub/submissions"

	full := submitBody(t, map[string]any{
		"name":     "张三",
		"bio":      "简介",
		"age":      20,
		"role":     "学生",
		"tags":     []string{"a", "b"},
		"birthday": "2026-12-29",
	})
	rec := doPublic(mux, http.MethodPost, submitURL, full, "application/json")
	if rec.Code != http.StatusCreated {
		t.Fatalf("提交 = %d %s", rec.Code, rec.Body.String())
	}
	var created submitResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(created.RecordID, "rec-") || created.SubmittedAt == "" {
		t.Fatalf("提交响应不对: %+v", created)
	}
	rawRecord, err := st.GetObject("tables/fm-sub/records/" + created.RecordID + ".json")
	if err != nil {
		t.Fatalf("记录对象: %v", err)
	}
	var stored table.Record
	if err := json.Unmarshal(rawRecord, &stored); err != nil {
		t.Fatal(err)
	}
	if stored.Data["name"] != "张三" || stored.Data["age"] != float64(20) || stored.Data["birthday"] != "2026-12-29" {
		t.Fatalf("记录内容不对: %+v", stored.Data)
	}

	// 仅填必填项；可选空值不写入 data
	minimal := doPublic(mux, http.MethodPost, submitURL, `{"data":{"name":"李四","role":"学生","bio":"   ","tags":[],"birthday":""}}`, "application/json")
	if minimal.Code != http.StatusCreated {
		t.Fatalf("最小提交 = %d %s", minimal.Code, minimal.Body.String())
	}
	var minCreated submitResponse
	_ = json.Unmarshal(minimal.Body.Bytes(), &minCreated)
	rawMin, err := st.GetObject("tables/fm-sub/records/" + minCreated.RecordID + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var minStored table.Record
	if err := json.Unmarshal(rawMin, &minStored); err != nil {
		t.Fatal(err)
	}
	if len(minStored.Data) != 2 || minStored.Data["name"] != "李四" || minStored.Data["role"] != "学生" {
		t.Fatalf("可选空值不应写入 data: %+v", minStored.Data)
	}

	longText := strings.Repeat("字", 501)
	longArea := strings.Repeat("字", 5001)
	huge := strings.Repeat("a", 1<<20)
	cases := []struct {
		name        string
		body        string
		status      int
		code        string
		messagePart string
	}{
		{"缺少 data", `{}`, http.StatusBadRequest, "invalid_request", "data"},
		{"非法 JSON", `{"data":`, http.StatusBadRequest, "invalid_request", ""},
		{"缺少必填", `{"data":{"role":"学生"}}`, http.StatusBadRequest, "invalid_request", "name"},
		{"必填空白", `{"data":{"name":"   ","role":"学生"}}`, http.StatusBadRequest, "invalid_request", "name"},
		{"文本类型不符", `{"data":{"name":123,"role":"学生"}}`, http.StatusBadRequest, "invalid_request", "name"},
		{"文本过长", submitBody(t, map[string]any{"name": longText, "role": "学生"}), http.StatusBadRequest, "invalid_request", "name"},
		{"多行过长", submitBody(t, map[string]any{"name": "张三", "role": "学生", "bio": longArea}), http.StatusBadRequest, "invalid_request", "bio"},
		{"数字类型不符", `{"data":{"name":"张三","role":"学生","age":"20"}}`, http.StatusBadRequest, "invalid_request", "age"},
		{"单选非法选项", `{"data":{"name":"张三","role":"teacher"}}`, http.StatusBadRequest, "invalid_request", "role"},
		{"多选非法选项", `{"data":{"name":"张三","role":"学生","tags":["a","z"]}}`, http.StatusBadRequest, "invalid_request", "tags"},
		{"多选重复", `{"data":{"name":"张三","role":"学生","tags":["a","a"]}}`, http.StatusBadRequest, "invalid_request", "tags"},
		{"多选类型不符", `{"data":{"name":"张三","role":"学生","tags":"a"}}`, http.StatusBadRequest, "invalid_request", "tags"},
		{"日期格式不符", `{"data":{"name":"张三","role":"学生","birthday":"2026/01/01"}}`, http.StatusBadRequest, "invalid_request", "birthday"},
		{"日期不合法", `{"data":{"name":"张三","role":"学生","birthday":"2026-02-30"}}`, http.StatusBadRequest, "invalid_request", "birthday"},
		{"未知字段", `{"data":{"name":"张三","role":"学生","ghost":"y"}}`, http.StatusConflict, "conflict", "字段"},
		{"请求体超限", `{"data":{"name":"` + huge + `","role":"学生"}}`, http.StatusRequestEntityTooLarge, "payload_too_large", "1 MiB"},
	}
	for _, tc := range cases {
		rec := doPublic(mux, http.MethodPost, submitURL, tc.body, "application/json")
		if rec.Code != tc.status {
			t.Fatalf("%s = %d, want %d; %s", tc.name, rec.Code, tc.status, rec.Body.String())
		}
		code, message := errorInfo(t, rec)
		if code != tc.code {
			t.Fatalf("%s code = %s, want %s", tc.name, code, tc.code)
		}
		if tc.messagePart != "" && !strings.Contains(message, tc.messagePart) {
			t.Fatalf("%s message = %q, 应包含 %q", tc.name, message, tc.messagePart)
		}
	}

	// 已关闭表单：可读但不可提交
	seedForm(t, st, "fm-closed", "tok-closed", form.StatusClosed, fields)
	closed := doPublic(mux, http.MethodPost, "/public/forms/tok-closed/submissions",
		`{"data":{"name":"张三","role":"学生"}}`, "application/json")
	assertError(t, closed, http.StatusConflict, "conflict", "已关闭")

	// 草稿令牌与无效令牌
	draft := doPublic(mux, http.MethodPost, "/public/forms/tok-draft/submissions",
		`{"data":{"name":"张三","role":"学生"}}`, "application/json")
	assertError(t, draft, http.StatusNotFound, "not_found", "")
	missing := doPublic(mux, http.MethodPost, "/public/forms/tok-missing/submissions",
		`{"data":{"name":"张三","role":"学生"}}`, "application/json")
	assertError(t, missing, http.StatusNotFound, "not_found", "")
}

func multipartUpload(t *testing.T, fieldID, filename, contentType string, content []byte, includeFile bool) (string, string) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	if fieldID != "" {
		if err := writer.WriteField("fieldId", fieldID); err != nil {
			t.Fatal(err)
		}
	}
	if includeFile {
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename))
		if contentType != "" {
			header.Set("Content-Type", contentType)
		}
		part, err := writer.CreatePart(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.String(), writer.FormDataContentType()
}

func TestPublicAttachmentUploadAndSubmit(t *testing.T) {
	mux, st, _ := newPublicMux(t)
	fields := []form.Field{
		{ID: "name", Label: "姓名", Type: form.TypeText},
		{ID: "proof", Label: "证明材料", Type: form.TypeFile},
	}
	seedForm(t, st, "fm-up", "tok-up", form.StatusPublished, fields)
	uploadURL := "/public/forms/tok-up/attachments"

	body, contentType := multipartUpload(t, "proof", "报名表.pdf", "application/pdf", []byte("PDFDATA"), true)
	rec := doPublic(mux, http.MethodPost, uploadURL, body, contentType)
	if rec.Code != http.StatusCreated {
		t.Fatalf("上传附件 = %d %s", rec.Code, rec.Body.String())
	}
	var uploaded uploadResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &uploaded); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(uploaded.AttachmentID, "att-") || uploaded.FieldID != "proof" || uploaded.Name != "报名表.pdf" || uploaded.Size != 7 || uploaded.ContentType != "application/pdf" {
		t.Fatalf("上传响应不对: %+v", uploaded)
	}
	if strings.Contains(rec.Body.String(), "recordId") {
		t.Fatalf("上传响应不应包含记录信息: %s", rec.Body.String())
	}
	content, err := st.GetObject("attachments/fm-up/" + uploaded.AttachmentID + "/content")
	if err != nil || string(content) != "PDFDATA" {
		t.Fatalf("附件正文未保存: %v %q", err, content)
	}
	metaBytes, err := st.GetObject("attachments/fm-up/" + uploaded.AttachmentID + "/meta.json")
	if err != nil || strings.Contains(string(metaBytes), "recordId") {
		t.Fatalf("新附件应未绑定记录: %v %s", err, metaBytes)
	}

	// 上传校验
	badField, ct := multipartUpload(t, "name", "a.pdf", "application/pdf", []byte("x"), true)
	assertError(t, doPublic(mux, http.MethodPost, uploadURL, badField, ct), http.StatusBadRequest, "invalid_request", "")
	unknownField, ct := multipartUpload(t, "missing", "a.pdf", "application/pdf", []byte("x"), true)
	assertError(t, doPublic(mux, http.MethodPost, uploadURL, unknownField, ct), http.StatusBadRequest, "invalid_request", "")
	noFile, ct := multipartUpload(t, "proof", "", "", nil, false)
	assertError(t, doPublic(mux, http.MethodPost, uploadURL, noFile, ct), http.StatusBadRequest, "invalid_request", "")
	emptyFile, ct := multipartUpload(t, "proof", "empty.pdf", "application/pdf", nil, true)
	assertError(t, doPublic(mux, http.MethodPost, uploadURL, emptyFile, ct), http.StatusBadRequest, "invalid_request", "")
	oversized, ct := multipartUpload(t, "proof", "big.bin", "application/octet-stream", bytes.Repeat([]byte("x"), (16<<20)+1), true)
	assertError(t, doPublic(mux, http.MethodPost, uploadURL, oversized, ct), http.StatusRequestEntityTooLarge, "payload_too_large", "16 MiB")
	notMultipart := doPublic(mux, http.MethodPost, uploadURL, `{"fieldId":"proof"}`, "application/json")
	assertError(t, notMultipart, http.StatusBadRequest, "invalid_request", "")

	// 附件提交：首次引用绑定，重复引用 409
	submitURL := "/public/forms/tok-up/submissions"
	submit := doPublic(mux, http.MethodPost, submitURL, submitBody(t, map[string]any{
		"name":  "张三",
		"proof": map[string]any{"attachmentId": uploaded.AttachmentID},
	}), "application/json")
	if submit.Code != http.StatusCreated {
		t.Fatalf("带附件提交 = %d %s", submit.Code, submit.Body.String())
	}
	var created submitResponse
	if err := json.Unmarshal(submit.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	rawRecord, err := st.GetObject("tables/fm-up/records/" + created.RecordID + ".json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawRecord), `"name": "报名表.pdf"`) || !strings.Contains(string(rawRecord), `"size": 7`) {
		t.Fatalf("记录应保存服务端补全的附件引用: %s", rawRecord)
	}
	again := doPublic(mux, http.MethodPost, submitURL, submitBody(t, map[string]any{
		"name":  "李四",
		"proof": map[string]any{"attachmentId": uploaded.AttachmentID},
	}), "application/json")
	assertError(t, again, http.StatusConflict, "conflict", "")
	unknownAtt := doPublic(mux, http.MethodPost, submitURL, submitBody(t, map[string]any{
		"name":  "李四",
		"proof": map[string]any{"attachmentId": "att-missing"},
	}), "application/json")
	assertError(t, unknownAtt, http.StatusBadRequest, "invalid_request", "proof")
	malformed := doPublic(mux, http.MethodPost, submitURL, submitBody(t, map[string]any{
		"name":  "李四",
		"proof": "not-a-ref",
	}), "application/json")
	assertError(t, malformed, http.StatusBadRequest, "invalid_request", "proof")

	// 已关闭表单不可上传
	seedForm(t, st, "fm-closed", "tok-closed", form.StatusClosed, fields)
	closedBody, ct := multipartUpload(t, "proof", "a.pdf", "application/pdf", []byte("x"), true)
	assertError(t, doPublic(mux, http.MethodPost, "/public/forms/tok-closed/attachments", closedBody, ct), http.StatusConflict, "conflict", "已关闭")
	assertError(t, doPublic(mux, http.MethodPost, "/public/forms/tok-missing/attachments", closedBody, ct), http.StatusNotFound, "not_found", "")
	assertError(t, doPublic(mux, http.MethodPost, "/public/forms/tok-draft/attachments", closedBody, ct), http.StatusNotFound, "not_found", "")
}

func TestFormToPublicFillIntegration(t *testing.T) {
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	authn, err := auth.New(auth.Config{LegacyToken: testToken})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	formsMux := http.NewServeMux()
	formHandler := form.NewHandler(st, authn, "https://lite.example.test")
	tableHandler := table.NewHandler(st, authn)
	formHandler.SetMetaSyncer(func(formID string, fields []form.Field, now string) error {
		return tableHandler.SyncMeta(formID, fields, now)
	})
	formHandler.RegisterRoutes(formsMux)
	tableHandler.RegisterRoutes(formsMux)
	mux.Handle("/forms", authn.Require(formsMux))
	mux.Handle("/forms/", authn.Require(formsMux))
	NewHandler(st, tableHandler).Register(mux)

	manage := func(method, target, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, target, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(auth.LegacyHeader, testToken)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	// 管理接口须服务凭据；无凭据 401
	unauth := httptest.NewRequest(http.MethodGet, "/forms", nil)
	unauthRec := httptest.NewRecorder()
	mux.ServeHTTP(unauthRec, unauth)
	assertError(t, unauthRec, http.StatusUnauthorized, "unauthorized", "")

	created := manage(http.MethodPost, "/forms", `{
		"title":"活动报名",
		"description":"请如实填写",
		"fields":[
			{"id":"name","label":"姓名","type":"text","required":true},
			{"id":"role","label":"身份","type":"select","required":true,"options":["学生","教师"]},
			{"id":"proof","label":"证明材料","type":"file"}
		]
	}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("创建表单 = %d %s", created.Code, created.Body.String())
	}
	var createdForm form.Form
	if err := json.Unmarshal(created.Body.Bytes(), &createdForm); err != nil {
		t.Fatal(err)
	}
	published := manage(http.MethodPost, "/forms/"+createdForm.ID+"/publish", "")
	if published.Code != http.StatusOK {
		t.Fatalf("发布 = %d %s", published.Code, published.Body.String())
	}
	var pubForm form.Form
	if err := json.Unmarshal(published.Body.Bytes(), &pubForm); err != nil || pubForm.Link == nil {
		t.Fatalf("发布响应缺少填写链接: %v %s", err, published.Body.String())
	}
	link := *pubForm.Link
	if !strings.HasPrefix(link, "https://lite.example.test/form/") {
		t.Fatalf("填写链接 = %q", link)
	}
	token := strings.TrimPrefix(link, "https://lite.example.test/form/")

	// 公开读取与提交不需要服务凭据
	publicRead := doPublic(mux, http.MethodGet, "/public/forms/"+token, "", "")
	if publicRead.Code != http.StatusOK {
		t.Fatalf("公开读取 = %d %s", publicRead.Code, publicRead.Body.String())
	}
	uploadBody, uploadContentType := multipartUpload(t, "proof", "报名表.pdf", "application/pdf", []byte("PDFDATA"), true)
	upload := doPublic(mux, http.MethodPost, "/public/forms/"+token+"/attachments", uploadBody, uploadContentType)
	if upload.Code != http.StatusCreated {
		t.Fatalf("公开上传 = %d %s", upload.Code, upload.Body.String())
	}
	var attachment uploadResponse
	if err := json.Unmarshal(upload.Body.Bytes(), &attachment); err != nil {
		t.Fatal(err)
	}
	submitted := doPublic(mux, http.MethodPost, "/public/forms/"+token+"/submissions", submitBody(t, map[string]any{
		"name":  "张三",
		"role":  "学生",
		"proof": map[string]any{"attachmentId": attachment.AttachmentID},
	}), "application/json")
	if submitted.Code != http.StatusCreated {
		t.Fatalf("公开提交 = %d %s", submitted.Code, submitted.Body.String())
	}
	var createdRecord submitResponse
	if err := json.Unmarshal(submitted.Body.Bytes(), &createdRecord); err != nil {
		t.Fatal(err)
	}

	// 管理侧查看表格、记录、导出与附件
	tableRec := manage(http.MethodGet, "/forms/"+createdForm.ID+"/table", "")
	if tableRec.Code != http.StatusOK {
		t.Fatalf("读取表格 = %d %s", tableRec.Code, tableRec.Body.String())
	}
	var tableMeta table.Meta
	if err := json.Unmarshal(tableRec.Body.Bytes(), &tableMeta); err != nil || tableMeta.RecordCount != 1 {
		t.Fatalf("表格元信息 = %+v %v", tableMeta, err)
	}
	records := manage(http.MethodGet, "/forms/"+createdForm.ID+"/table/records", "")
	var listed struct {
		Records     []table.Record `json:"records"`
		RecordCount int            `json:"recordCount"`
	}
	if records.Code != http.StatusOK {
		t.Fatalf("列出记录 = %d %s", records.Code, records.Body.String())
	}
	if err := json.Unmarshal(records.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if listed.RecordCount != 1 || len(listed.Records) != 1 || listed.Records[0].ID != createdRecord.RecordID || listed.Records[0].Data["name"] != "张三" {
		t.Fatalf("记录列表不对: %+v", listed)
	}
	exported := manage(http.MethodGet, "/forms/"+createdForm.ID+"/table/export?format=jsonl", "")
	if exported.Code != http.StatusOK || !strings.Contains(exported.Body.String(), createdRecord.RecordID) || !strings.Contains(exported.Body.String(), `"name":"张三"`) {
		t.Fatalf("导出 JSONL = %d %s", exported.Code, exported.Body.String())
	}
	download := manage(http.MethodGet, "/forms/"+createdForm.ID+"/attachments/"+attachment.AttachmentID, "")
	if download.Code != http.StatusOK || download.Body.String() != "PDFDATA" {
		t.Fatalf("下载附件 = %d %q", download.Code, download.Body.String())
	}

	// 删除记录：幂等 204，附件级联删除
	deleted := manage(http.MethodDelete, "/forms/"+createdForm.ID+"/table/records/"+createdRecord.RecordID, "")
	if deleted.Code != http.StatusNoContent {
		t.Fatalf("删除记录 = %d %s", deleted.Code, deleted.Body.String())
	}
	if again := manage(http.MethodDelete, "/forms/"+createdForm.ID+"/table/records/"+createdRecord.RecordID, ""); again.Code != http.StatusNoContent {
		t.Fatalf("再次删除 = %d", again.Code)
	}
	if rec := manage(http.MethodGet, "/forms/"+createdForm.ID+"/table/records/"+createdRecord.RecordID, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("删除后读取记录 = %d", rec.Code)
	}
	if rec := manage(http.MethodGet, "/forms/"+createdForm.ID+"/attachments/"+attachment.AttachmentID, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("删除后下载附件 = %d", rec.Code)
	}

	// 关闭表单：公开可读 closed，但不可提交与上传
	closed := manage(http.MethodPost, "/forms/"+createdForm.ID+"/close", "")
	if closed.Code != http.StatusOK {
		t.Fatalf("关闭表单 = %d %s", closed.Code, closed.Body.String())
	}
	closedRead := doPublic(mux, http.MethodGet, "/public/forms/"+token, "", "")
	var closedForm publicForm
	if closedRead.Code != http.StatusOK || json.Unmarshal(closedRead.Body.Bytes(), &closedForm) != nil || closedForm.Status != form.StatusClosed {
		t.Fatalf("关闭后公开读取 = %d %s", closedRead.Code, closedRead.Body.String())
	}
	closedSubmit := doPublic(mux, http.MethodPost, "/public/forms/"+token+"/submissions",
		`{"data":{"name":"张三","role":"学生"}}`, "application/json")
	assertError(t, closedSubmit, http.StatusConflict, "conflict", "已关闭")
	closedUploadBody, closedUploadType := multipartUpload(t, "proof", "a.pdf", "application/pdf", []byte("x"), true)
	closedUpload := doPublic(mux, http.MethodPost, "/public/forms/"+token+"/attachments", closedUploadBody, closedUploadType)
	assertError(t, closedUpload, http.StatusConflict, "conflict", "已关闭")
}

func TestManagementScopeForbidden(t *testing.T) {
	priv, pemText := jwtTestKey(t)
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	authn, err := auth.New(auth.Config{PublicKeyPEM: pemText})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	formsMux := http.NewServeMux()
	formHandler := form.NewHandler(st, authn, "https://lite.example.test")
	tableHandler := table.NewHandler(st, authn)
	formHandler.RegisterRoutes(formsMux)
	tableHandler.RegisterRoutes(formsMux)
	mux.Handle("/forms", authn.Require(formsMux))
	mux.Handle("/forms/", authn.Require(formsMux))

	req := httptest.NewRequest(http.MethodGet, "/forms", nil)
	req.Header.Set("Authorization", "Bearer "+signJWT(t, priv, serviceClaims("work:read")))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	assertError(t, rec, http.StatusForbidden, "forbidden", "")

	req = httptest.NewRequest(http.MethodGet, "/forms", nil)
	req.Header.Set("Authorization", "Bearer "+signJWT(t, priv, serviceClaims(auth.ScopeProvider)))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("合法服务 JWT = %d %s", rec.Code, rec.Body.String())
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
