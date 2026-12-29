package table

import (
	"bytes"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-work-provider/internal/auth"
	"github.com/quanttide/qtcloud-work-provider/internal/form"
	"github.com/quanttide/qtcloud-work-provider/internal/store"
)

const testToken = "test-table-token"

func newTableMux(t *testing.T) (*http.ServeMux, *store.FileStore, *Handler) {
	t.Helper()
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	authn, err := auth.New(auth.Config{LegacyToken: testToken})
	if err != nil {
		t.Fatalf("auth: %v", err)
	}
	h := NewHandler(st, authn)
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

func seedForm(t *testing.T, st store.Store, id string, fields []form.Field) *form.StoredForm {
	t.Helper()
	sf := &form.StoredForm{
		ID:          id,
		Title:       "测试表单",
		Description: "",
		Status:      form.StatusPublished,
		Token:       "tok-" + id,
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

func testFields() []form.Field {
	return []form.Field{
		{ID: "name", Label: "姓名", Type: form.TypeText, Required: true},
		{ID: "role", Label: "身份", Type: form.TypeSelect, Options: []string{"学生", "教师"}},
		{ID: "tags", Label: "标签", Type: form.TypeMultiselect, Options: []string{"a", "b", "c"}},
		{ID: "age", Label: "年龄", Type: form.TypeNumber},
		{ID: "note", Label: "备注", Type: form.TypeTextarea},
		{ID: "proof", Label: "证明材料", Type: form.TypeFile},
	}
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
		t.Fatalf("错误体不合法: %v; %s", err, rec.Body.String())
	}
	if payload.Error.Code == "" || payload.Error.Message == "" {
		t.Fatalf("错误体缺少 code/message: %s", rec.Body.String())
	}
	return payload.Error.Code
}

func TestTableRoutesRequireAuthAndMissingForm(t *testing.T) {
	mux, _, _ := newTableMux(t)

	req := httptest.NewRequest(http.MethodGet, "/forms/fm-x/table", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("无凭据 = %d, want 401", rec.Code)
	}
	if code := decodeErrorCode(t, rec); code != "unauthorized" {
		t.Fatalf("无凭据 code = %s", code)
	}

	req = httptest.NewRequest(http.MethodGet, "/forms/fm-x/table", nil)
	req.Header.Set(auth.LegacyHeader, "wrong")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("错误凭据 = %d, want 401", rec.Code)
	}

	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/forms/fm-missing/table"},
		{http.MethodGet, "/forms/fm-missing/table/records"},
		{http.MethodGet, "/forms/fm-missing/table/records/rec-x"},
		{http.MethodDelete, "/forms/fm-missing/table/records/rec-x"},
		{http.MethodGet, "/forms/fm-missing/table/export"},
		{http.MethodGet, "/forms/fm-missing/attachments/att-x"},
	} {
		rec := do(mux, tc.method, tc.path, "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s %s = %d %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
		if code := decodeErrorCode(t, rec); code != "not_found" {
			t.Fatalf("%s code = %s", tc.method, code)
		}
	}
}

func TestTableMetaAndRecordPagination(t *testing.T) {
	mux, st, h := newTableMux(t)
	clock := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	h.now = func() time.Time { return clock }
	sf := seedForm(t, st, "fm-test", testFields())

	rec1, err := h.WriteSubmission(sf, map[string]any{
		"name": "张三",
		"role": "学生",
		"tags": []any{"a", "b"},
		"age":  float64(20),
		"note": "备注",
	})
	if err != nil {
		t.Fatalf("写第一条记录: %v", err)
	}
	if !strings.HasPrefix(rec1.ID, "rec-") || rec1.SubmittedAt != "2026-12-29T10:00:00Z" {
		t.Fatalf("记录字段不对: %+v", rec1)
	}
	clock = clock.Add(time.Minute)
	rec2, err := h.WriteSubmission(sf, map[string]any{"name": "李四"})
	if err != nil {
		t.Fatalf("写第二条记录: %v", err)
	}

	tableRec := do(mux, http.MethodGet, "/forms/fm-test/table", "")
	if tableRec.Code != http.StatusOK {
		t.Fatalf("读取表格 = %d %s", tableRec.Code, tableRec.Body.String())
	}
	var meta Meta
	if err := json.Unmarshal(tableRec.Body.Bytes(), &meta); err != nil {
		t.Fatal(err)
	}
	if meta.FormID != "fm-test" || len(meta.Fields) != 6 || meta.RecordCount != 2 {
		t.Fatalf("表格元信息不对: %+v", meta)
	}
	if meta.UpdatedAt != "2026-12-29T10:01:00Z" {
		t.Fatalf("表格 updatedAt = %q", meta.UpdatedAt)
	}

	rawMeta, err := st.GetObject(metaKey("fm-test"))
	if err != nil || !strings.Contains(string(rawMeta), `"recordCount": 2`) {
		t.Fatalf("meta.json 未落盘: %v %s", err, rawMeta)
	}
	rawIndex, err := st.GetObject(indexKey("fm-test"))
	if err != nil {
		t.Fatalf("index.json 未落盘: %v", err)
	}
	var index indexFile
	if err := json.Unmarshal(rawIndex, &index); err != nil {
		t.Fatalf("index.json 不合法: %v", err)
	}
	if len(index.Records) != 2 || index.Records[0].ID != rec1.ID || index.Records[1].ID != rec2.ID {
		t.Fatalf("索引应按提交时间正序: %+v", index.Records)
	}

	// 列表按提交时间倒序，分页游标不透明
	page1 := do(mux, http.MethodGet, "/forms/fm-test/table/records?limit=1", "")
	if page1.Code != http.StatusOK {
		t.Fatalf("列表第一页 = %d %s", page1.Code, page1.Body.String())
	}
	var listed listResponse
	if err := json.Unmarshal(page1.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Records) != 1 || listed.Records[0].ID != rec2.ID || listed.RecordCount != 2 || listed.NextCursor == "" {
		t.Fatalf("第一页不对: %+v", listed)
	}
	page2 := do(mux, http.MethodGet, "/forms/fm-test/table/records?limit=1&cursor="+listed.NextCursor, "")
	if page2.Code != http.StatusOK {
		t.Fatalf("列表第二页 = %d %s", page2.Code, page2.Body.String())
	}
	var listed2 listResponse
	if err := json.Unmarshal(page2.Body.Bytes(), &listed2); err != nil {
		t.Fatal(err)
	}
	if len(listed2.Records) != 1 || listed2.Records[0].ID != rec1.ID || listed2.NextCursor != "" {
		t.Fatalf("第二页不对: %+v", listed2)
	}

	// limit 与 cursor 校验
	for _, target := range []string{
		"/forms/fm-test/table/records?limit=0",
		"/forms/fm-test/table/records?limit=201",
		"/forms/fm-test/table/records?limit=abc",
		"/forms/fm-test/table/records?cursor=!!!",
		"/forms/fm-test/table/records?cursor=" + base64.RawURLEncoding.EncodeToString([]byte("abc")),
	} {
		rec := do(mux, http.MethodGet, target, "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s = %d %s", target, rec.Code, rec.Body.String())
		}
		if code := decodeErrorCode(t, rec); code != "invalid_request" {
			t.Fatalf("%s code = %s", target, code)
		}
	}

	// 单条记录读取与不存在
	single := do(mux, http.MethodGet, "/forms/fm-test/table/records/"+rec1.ID, "")
	if single.Code != http.StatusOK {
		t.Fatalf("读取记录 = %d %s", single.Code, single.Body.String())
	}
	var got Record
	if err := json.Unmarshal(single.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != rec1.ID || got.FormID != "fm-test" || got.Data["name"] != "张三" {
		t.Fatalf("记录内容不对: %+v", got)
	}
	missing := do(mux, http.MethodGet, "/forms/fm-test/table/records/rec-missing", "")
	if missing.Code != http.StatusNotFound {
		t.Fatalf("未知记录 = %d", missing.Code)
	}
}

func TestRecordOrderTieBreaksByID(t *testing.T) {
	mux, st, h := newTableMux(t)
	h.now = func() time.Time { return time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC) }
	sf := seedForm(t, st, "fm-tie", []form.Field{{ID: "name", Label: "姓名", Type: form.TypeText}})
	records := make([]Record, 0, 3)
	for i := 0; i < 3; i++ {
		rec, err := h.WriteSubmission(sf, map[string]any{"name": fmt.Sprintf("u%d", i)})
		if err != nil {
			t.Fatalf("写记录: %v", err)
		}
		records = append(records, *rec)
	}
	ids := []string{records[0].ID, records[1].ID, records[2].ID}
	sort.Sort(sort.Reverse(sort.StringSlice(ids)))

	listed := do(mux, http.MethodGet, "/forms/fm-tie/table/records", "")
	if listed.Code != http.StatusOK {
		t.Fatalf("列表 = %d", listed.Code)
	}
	var page listResponse
	if err := json.Unmarshal(listed.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Records) != 3 {
		t.Fatalf("记录数 = %d", len(page.Records))
	}
	for i, id := range ids {
		if page.Records[i].ID != id {
			t.Fatalf("同时间记录应按 id 倒序: %+v", page.Records)
		}
	}

	exported := do(mux, http.MethodGet, "/forms/fm-tie/table/export?format=jsonl", "")
	if exported.Code != http.StatusOK {
		t.Fatalf("导出 = %d", exported.Code)
	}
	lines := splitLines(exported.Body.String())
	if len(lines) != 3 {
		t.Fatalf("导出行数 = %d", len(lines))
	}
	ascIDs := append([]string{}, ids...)
	sort.Strings(ascIDs)
	for i, line := range lines {
		var rec Record
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatal(err)
		}
		if rec.ID != ascIDs[i] {
			t.Fatalf("导出应按 id 正序: %s", exported.Body.String())
		}
	}
}

func TestRecordDeleteAndAttachmentCascade(t *testing.T) {
	mux, st, h := newTableMux(t)
	clock := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	h.now = func() time.Time { return clock }
	fields := []form.Field{
		{ID: "name", Label: "姓名", Type: form.TypeText},
		{ID: "proof", Label: "证明材料", Type: form.TypeFile},
	}
	sf := seedForm(t, st, "fm-del", fields)
	seedForm(t, st, "fm-other", fields)

	meta, err := h.SaveAttachment("fm-del", "proof", "proof.pdf", "application/pdf", []byte("PDFDATA"))
	if err != nil {
		t.Fatalf("保存附件: %v", err)
	}
	if meta.RecordID != "" || meta.FieldID != "proof" || meta.Size != 7 {
		t.Fatalf("新附件元信息不对: %+v", meta)
	}

	rec, err := h.WriteSubmission(sf, map[string]any{
		"name":  "张三",
		"proof": map[string]any{"attachmentId": meta.AttachmentID},
	})
	if err != nil {
		t.Fatalf("写记录: %v", err)
	}
	storedMeta, err := h.loadAttachmentMeta("fm-del", meta.AttachmentID)
	if err != nil || storedMeta.RecordID != rec.ID {
		t.Fatalf("提交后附件应绑定记录: %+v %v", storedMeta, err)
	}

	// 记录里保存的是服务端补全的附件引用
	rawRecord, err := st.GetObject(recordKey("fm-del", rec.ID))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawRecord), `"name": "proof.pdf"`) || !strings.Contains(string(rawRecord), `"size": 7`) {
		t.Fatalf("记录缺少附件引用信息: %s", rawRecord)
	}

	// 附件下载
	download := do(mux, http.MethodGet, "/forms/fm-del/attachments/"+meta.AttachmentID, "")
	if download.Code != http.StatusOK {
		t.Fatalf("下载附件 = %d %s", download.Code, download.Body.String())
	}
	if download.Body.String() != "PDFDATA" {
		t.Fatalf("附件正文 = %q", download.Body.String())
	}
	if ct := download.Header().Get("Content-Type"); ct != "application/pdf" {
		t.Fatalf("附件 Content-Type = %q", ct)
	}
	if cd := download.Header().Get("Content-Disposition"); !strings.Contains(cd, "attachment") || !strings.Contains(cd, "proof.pdf") {
		t.Fatalf("附件 Content-Disposition = %q", cd)
	}
	if rec := do(mux, http.MethodGet, "/forms/fm-del/attachments/att-missing", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("未知附件 = %d", rec.Code)
	}
	if rec := do(mux, http.MethodGet, "/forms/fm-other/attachments/"+meta.AttachmentID, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("跨表单附件下载 = %d", rec.Code)
	}

	// 删除记录：幂等 204，同时清理附件与表格缓存
	del := do(mux, http.MethodDelete, "/forms/fm-del/table/records/"+rec.ID, "")
	if del.Code != http.StatusNoContent {
		t.Fatalf("删除记录 = %d %s", del.Code, del.Body.String())
	}
	if _, err := st.GetObject(recordKey("fm-del", rec.ID)); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("记录对象应已删除: %v", err)
	}
	if _, err := st.GetObject(attachmentMetaKey("fm-del", meta.AttachmentID)); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("附件元信息应已删除: %v", err)
	}
	if _, err := st.GetObject(attachmentContentKey("fm-del", meta.AttachmentID)); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("附件正文应已删除: %v", err)
	}
	delAgain := do(mux, http.MethodDelete, "/forms/fm-del/table/records/"+rec.ID, "")
	if delAgain.Code != http.StatusNoContent {
		t.Fatalf("再次删除应幂等 204，得到 %d", delAgain.Code)
	}
	tableRec := do(mux, http.MethodGet, "/forms/fm-del/table", "")
	if tableRec.Code != http.StatusOK {
		t.Fatalf("删除后表格 = %d", tableRec.Code)
	}
	var tableMeta Meta
	if err := json.Unmarshal(tableRec.Body.Bytes(), &tableMeta); err != nil {
		t.Fatal(err)
	}
	if tableMeta.RecordCount != 0 {
		t.Fatalf("删除后记录数 = %d", tableMeta.RecordCount)
	}
	listed := do(mux, http.MethodGet, "/forms/fm-del/table/records", "")
	var page listResponse
	if err := json.Unmarshal(listed.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Records) != 0 || page.RecordCount != 0 {
		t.Fatalf("删除后列表不对: %+v", page)
	}

	// 默认内容类型
	binMeta, err := h.SaveAttachment("fm-del", "proof", "x.bin", "", []byte{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	if binMeta.ContentType != "application/octet-stream" {
		t.Fatalf("默认内容类型 = %q", binMeta.ContentType)
	}
	binDownload := do(mux, http.MethodGet, "/forms/fm-del/attachments/"+binMeta.AttachmentID, "")
	if binDownload.Code != http.StatusOK || binDownload.Header().Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("默认类型下载 = %d %q", binDownload.Code, binDownload.Header().Get("Content-Type"))
	}
}

func TestSubmissionAttachmentConstraints(t *testing.T) {
	_, st, h := newTableMux(t)
	fields := []form.Field{{ID: "proof", Label: "证明材料", Type: form.TypeFile}}
	sf := seedForm(t, st, "fm-att", fields)
	seedForm(t, st, "fm-other", fields)

	// 附件不存在
	_, err := h.WriteSubmission(sf, map[string]any{
		"proof": map[string]any{"attachmentId": "att-missing"},
	})
	assertSubmissionError(t, err, http.StatusBadRequest, "invalid_request")

	// 引用格式不合法
	_, err = h.WriteSubmission(sf, map[string]any{"proof": "not-a-ref"})
	assertSubmissionError(t, err, http.StatusBadRequest, "invalid_request")
	_, err = h.WriteSubmission(sf, map[string]any{"proof": map[string]any{"attachmentId": 123}})
	assertSubmissionError(t, err, http.StatusBadRequest, "invalid_request")

	// 附件不属于该字段
	wrongField, err := h.SaveAttachment("fm-att", "another", "a.pdf", "application/pdf", []byte("a"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = h.WriteSubmission(sf, map[string]any{
		"proof": map[string]any{"attachmentId": wrongField.AttachmentID},
	})
	assertSubmissionError(t, err, http.StatusBadRequest, "invalid_request")

	// 附件不属于该表单
	otherForm, err := h.SaveAttachment("fm-other", "proof", "b.pdf", "application/pdf", []byte("b"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = h.WriteSubmission(sf, map[string]any{
		"proof": map[string]any{"attachmentId": otherForm.AttachmentID},
	})
	assertSubmissionError(t, err, http.StatusBadRequest, "invalid_request")

	// 首次引用绑定；再次引用回 409
	meta, err := h.SaveAttachment("fm-att", "proof", "a.pdf", "application/pdf", []byte("a"))
	if err != nil {
		t.Fatal(err)
	}
	rec, err := h.WriteSubmission(sf, map[string]any{
		"proof": map[string]any{"attachmentId": meta.AttachmentID},
	})
	if err != nil {
		t.Fatalf("提交绑定附件: %v", err)
	}
	stored, err := h.loadAttachmentMeta("fm-att", meta.AttachmentID)
	if err != nil || stored.RecordID != rec.ID {
		t.Fatalf("附件应绑定到记录: %+v %v", stored, err)
	}
}

func assertSubmissionError(t *testing.T, err error, status int, code string) {
	t.Helper()
	var subErr *SubmissionError
	if !errors.As(err, &subErr) {
		t.Fatalf("应回 SubmissionError，得到 %v", err)
	}
	if subErr.Status != status || subErr.Code != code {
		t.Fatalf("SubmissionError = %+v, want %d %s", subErr, status, code)
	}
}

func TestSubmissionAttachmentBoundConflict(t *testing.T) {
	_, st, h := newTableMux(t)
	sf := seedForm(t, st, "fm-bind", []form.Field{{ID: "proof", Label: "证明材料", Type: form.TypeFile}})
	meta, err := h.SaveAttachment("fm-bind", "proof", "a.pdf", "application/pdf", []byte("a"))
	if err != nil {
		t.Fatal(err)
	}
	first, err := h.WriteSubmission(sf, map[string]any{
		"proof": map[string]any{"attachmentId": meta.AttachmentID},
	})
	if err != nil {
		t.Fatalf("首次提交: %v", err)
	}
	_, err = h.WriteSubmission(sf, map[string]any{
		"proof": map[string]any{"attachmentId": meta.AttachmentID},
	})
	assertSubmissionError(t, err, http.StatusConflict, "conflict")
	stored, err := h.loadAttachmentMeta("fm-bind", meta.AttachmentID)
	if err != nil || stored.RecordID != first.ID {
		t.Fatalf("附件仍应绑定首条记录: %+v %v", stored, err)
	}
}

func TestExportCSVAndJSONL(t *testing.T) {
	mux, st, h := newTableMux(t)
	clock := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	h.now = func() time.Time { return clock }
	sf := seedForm(t, st, "fm-exp", testFields())

	meta, err := h.SaveAttachment("fm-exp", "proof", "报名表.pdf", "application/pdf", []byte("data"))
	if err != nil {
		t.Fatal(err)
	}
	rec1, err := h.WriteSubmission(sf, map[string]any{
		"name":  "张三",
		"role":  "学生",
		"tags":  []any{"a", "b"},
		"age":   float64(42),
		"note":  `你好, "世界"`,
		"proof": map[string]any{"attachmentId": meta.AttachmentID},
		"stale": "old",
	})
	if err != nil {
		t.Fatal(err)
	}
	clock = clock.Add(time.Minute)
	rec2, err := h.WriteSubmission(sf, map[string]any{
		"name": "李四",
		"role": "教师",
	})
	if err != nil {
		t.Fatal(err)
	}

	csvRec := do(mux, http.MethodGet, "/forms/fm-exp/table/export", "")
	if csvRec.Code != http.StatusOK {
		t.Fatalf("导出 CSV = %d %s", csvRec.Code, csvRec.Body.String())
	}
	if ct := csvRec.Header().Get("Content-Type"); ct != "text/csv; charset=utf-8" {
		t.Fatalf("CSV Content-Type = %q", ct)
	}
	if cd := csvRec.Header().Get("Content-Disposition"); cd != `attachment; filename="fm-exp.csv"` {
		t.Fatalf("CSV Content-Disposition = %q", cd)
	}
	body := csvRec.Body.Bytes()
	if !bytes.HasPrefix(body, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatalf("CSV 缺少 UTF-8 BOM")
	}
	rows, err := csv.NewReader(bytes.NewReader(body[3:])).ReadAll()
	if err != nil {
		t.Fatalf("解析 CSV: %v", err)
	}
	wantHeader := []string{"recordId", "submittedAt", "姓名", "身份", "标签", "年龄", "备注", "证明材料"}
	if len(rows) != 3 || strings.Join(rows[0], "|") != strings.Join(wantHeader, "|") {
		t.Fatalf("CSV 表头或行数不对: %+v", rows)
	}
	wantRow1 := []string{rec1.ID, "2026-12-29T10:00:00Z", "张三", "学生", "a;b", "42", `你好, "世界"`, "报名表.pdf"}
	if strings.Join(rows[1], "|") != strings.Join(wantRow1, "|") {
		t.Fatalf("CSV 第一行不对: %+v", rows[1])
	}
	wantRow2 := []string{rec2.ID, "2026-12-29T10:01:00Z", "李四", "教师", "", "", "", ""}
	if strings.Join(rows[2], "|") != strings.Join(wantRow2, "|") {
		t.Fatalf("CSV 第二行不对: %+v", rows[2])
	}

	jsonlRec := do(mux, http.MethodGet, "/forms/fm-exp/table/export?format=jsonl", "")
	if jsonlRec.Code != http.StatusOK {
		t.Fatalf("导出 JSONL = %d %s", jsonlRec.Code, jsonlRec.Body.String())
	}
	if ct := jsonlRec.Header().Get("Content-Type"); ct != "application/x-ndjson" {
		t.Fatalf("JSONL Content-Type = %q", ct)
	}
	if cd := jsonlRec.Header().Get("Content-Disposition"); cd != `attachment; filename="fm-exp.jsonl"` {
		t.Fatalf("JSONL Content-Disposition = %q", cd)
	}
	lines := splitLines(jsonlRec.Body.String())
	if len(lines) != 2 {
		t.Fatalf("JSONL 行数 = %d", len(lines))
	}
	var line1 Record
	if err := json.Unmarshal([]byte(lines[0]), &line1); err != nil {
		t.Fatal(err)
	}
	if line1.ID != rec1.ID || line1.Data["name"] != "张三" || line1.Data["role"] != "学生" {
		t.Fatalf("JSONL 第一行不对: %+v", line1)
	}
	if _, ok := line1.Data["stale"]; ok {
		t.Fatalf("JSONL 不应导出已删除字段: %+v", line1.Data)
	}
	proof, ok := line1.Data["proof"].(map[string]any)
	if !ok || proof["name"] != "报名表.pdf" {
		t.Fatalf("JSONL 附件引用不对: %+v", line1.Data["proof"])
	}

	// 非法格式与空表单
	if rec := do(mux, http.MethodGet, "/forms/fm-exp/table/export?format=xml", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("非法格式 = %d", rec.Code)
	} else if code := decodeErrorCode(t, rec); code != "invalid_request" {
		t.Fatalf("非法格式 code = %s", code)
	}
	seedForm(t, st, "fm-empty", testFields())
	emptyCSV := do(mux, http.MethodGet, "/forms/fm-empty/table/export", "")
	if emptyCSV.Code != http.StatusOK {
		t.Fatalf("空表导出 CSV = %d", emptyCSV.Code)
	}
	emptyRows, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(emptyCSV.Body.Bytes(), []byte{0xEF, 0xBB, 0xBF}))).ReadAll()
	if err != nil || len(emptyRows) != 1 {
		t.Fatalf("空表 CSV 应只有表头: %v %+v", err, emptyRows)
	}
	emptyJSONL := do(mux, http.MethodGet, "/forms/fm-empty/table/export?format=jsonl", "")
	if emptyJSONL.Code != http.StatusOK || emptyJSONL.Body.Len() != 0 {
		t.Fatalf("空表 JSONL 应为空正文: %d %q", emptyJSONL.Code, emptyJSONL.Body.String())
	}
}

func splitLines(body string) []string {
	trimmed := strings.TrimSuffix(body, "\n")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}

func TestRebuildIndexAndMeta(t *testing.T) {
	mux, st, h := newTableMux(t)
	sf := seedForm(t, st, "fm-rebuild", []form.Field{
		{ID: "name", Label: "姓名", Type: form.TypeText},
		{ID: "role", Label: "身份", Type: form.TypeText},
	})
	for i := 0; i < 2; i++ {
		if _, err := h.WriteSubmission(sf, map[string]any{"name": fmt.Sprintf("u%d", i)}); err != nil {
			t.Fatal(err)
		}
	}

	// 破坏元信息与索引：读取时从记录对象重建
	if err := st.PutObject(metaKey("fm-rebuild"), []byte("not json")); err != nil {
		t.Fatal(err)
	}
	if err := st.PutObject(indexKey("fm-rebuild"), []byte("{}")); err != nil {
		t.Fatal(err)
	}
	rec := do(mux, http.MethodGet, "/forms/fm-rebuild/table", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("重建表格 = %d %s", rec.Code, rec.Body.String())
	}
	var meta Meta
	if err := json.Unmarshal(rec.Body.Bytes(), &meta); err != nil {
		t.Fatal(err)
	}
	if meta.RecordCount != 2 || len(meta.Fields) != 2 || meta.Fields[0].ID != "name" {
		t.Fatalf("重建后的元信息不对: %+v", meta)
	}
	rawMeta, err := st.GetObject(metaKey("fm-rebuild"))
	if err != nil || !strings.Contains(string(rawMeta), `"recordCount": 2`) {
		t.Fatalf("meta.json 未重建: %v %s", err, rawMeta)
	}
	rawIndex, err := st.GetObject(indexKey("fm-rebuild"))
	if err != nil {
		t.Fatal(err)
	}
	var index indexFile
	if err := json.Unmarshal(rawIndex, &index); err != nil || len(index.Records) != 2 {
		t.Fatalf("index.json 未重建: %v %s", err, rawIndex)
	}

	// 索引缺失时同样可读
	if err := st.DeleteObject(indexKey("fm-rebuild")); err != nil {
		t.Fatal(err)
	}
	listed := do(mux, http.MethodGet, "/forms/fm-rebuild/table/records", "")
	if listed.Code != http.StatusOK {
		t.Fatalf("索引缺失时列表 = %d", listed.Code)
	}
	if _, err := st.GetObject(indexKey("fm-rebuild")); err != nil {
		t.Fatalf("索引应自动补建: %v", err)
	}
}

func TestConcurrentSubmissionsAndRebuild(t *testing.T) {
	mux, st, h := newTableMux(t)
	h.now = func() time.Time { return time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC) }
	sf := seedForm(t, st, "fm-concurrent", []form.Field{{ID: "name", Label: "姓名", Type: form.TypeText}})

	const total = 12
	var wg sync.WaitGroup
	errs := make(chan error, total)
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := h.WriteSubmission(sf, map[string]any{"name": fmt.Sprintf("u%d", i)}); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("并发提交失败: %v", err)
	}

	// 破坏缓存后按记录对象恢复
	if err := st.PutObject(metaKey("fm-concurrent"), []byte("stale")); err != nil {
		t.Fatal(err)
	}
	if err := st.PutObject(indexKey("fm-concurrent"), []byte("stale")); err != nil {
		t.Fatal(err)
	}
	tableRec := do(mux, http.MethodGet, "/forms/fm-concurrent/table", "")
	if tableRec.Code != http.StatusOK {
		t.Fatalf("并发后读取表格 = %d", tableRec.Code)
	}
	var meta Meta
	if err := json.Unmarshal(tableRec.Body.Bytes(), &meta); err != nil {
		t.Fatal(err)
	}
	if meta.RecordCount != total {
		t.Fatalf("并发后记录数 = %d, want %d", meta.RecordCount, total)
	}
	listed := do(mux, http.MethodGet, "/forms/fm-concurrent/table/records?limit=200", "")
	if listed.Code != http.StatusOK {
		t.Fatalf("并发后列表 = %d", listed.Code)
	}
	var page listResponse
	if err := json.Unmarshal(listed.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if page.RecordCount != total || len(page.Records) != total {
		t.Fatalf("并发后列表不对: count=%d len=%d", page.RecordCount, len(page.Records))
	}
}

func TestFormAndTableRoutesShareFormsPrefix(t *testing.T) {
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
	tableHandler := NewHandler(st, authn)
	formHandler.SetMetaSyncer(func(formID string, fields []form.Field, now string) error {
		return tableHandler.SyncMeta(formID, fields, now)
	})
	formHandler.RegisterRoutes(formsMux)
	tableHandler.RegisterRoutes(formsMux)
	mux.Handle("/forms", authn.Require(formsMux))
	mux.Handle("/forms/", authn.Require(formsMux))

	created := do(mux, http.MethodPost, "/forms",
		`{"title":"活动报名","fields":[{"id":"name","label":"姓名","type":"text","required":true}]}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("创建表单 = %d %s", created.Code, created.Body.String())
	}
	var createdForm form.Form
	if err := json.Unmarshal(created.Body.Bytes(), &createdForm); err != nil {
		t.Fatal(err)
	}

	// 表单创建后立即落盘表格元信息（自动生成对应表格）
	rawMeta, err := st.GetObject(metaKey(createdForm.ID))
	if err != nil || !strings.Contains(string(rawMeta), `"recordCount": 0`) {
		t.Fatalf("创建表单后应自动生成表格元信息: %v %s", err, rawMeta)
	}

	tableRec := do(mux, http.MethodGet, "/forms/"+createdForm.ID+"/table", "")
	if tableRec.Code != http.StatusOK {
		t.Fatalf("新表单应有表格 = %d %s", tableRec.Code, tableRec.Body.String())
	}
	var meta Meta
	if err := json.Unmarshal(tableRec.Body.Bytes(), &meta); err != nil {
		t.Fatal(err)
	}
	if meta.FormID != createdForm.ID || len(meta.Fields) != 1 || meta.Fields[0].ID != "name" || meta.RecordCount != 0 {
		t.Fatalf("新表单表格元信息不对: %+v", meta)
	}

	patched := do(mux, http.MethodPatch, "/forms/"+createdForm.ID,
		`{"fields":[{"id":"name","label":"姓名","type":"text","required":true},{"id":"role","label":"身份","type":"select","options":["学生","教师"]}]}`)
	if patched.Code != http.StatusOK {
		t.Fatalf("修改表单 = %d %s", patched.Code, patched.Body.String())
	}
	tableRec = do(mux, http.MethodGet, "/forms/"+createdForm.ID+"/table", "")
	var meta2 Meta
	if err := json.Unmarshal(tableRec.Body.Bytes(), &meta2); err != nil {
		t.Fatal(err)
	}
	if len(meta2.Fields) != 2 || meta2.Fields[1].ID != "role" {
		t.Fatalf("字段修改后表格元信息未同步: %+v", meta2)
	}
	rawMeta2, err := st.GetObject(metaKey(createdForm.ID))
	if err != nil || !strings.Contains(string(rawMeta2), `"label": "身份"`) {
		t.Fatalf("字段修改后应同步更新 meta.json: %v %s", err, rawMeta2)
	}
	if rec := do(mux, http.MethodPost, "/forms/"+createdForm.ID+"/publish", ""); rec.Code != http.StatusOK {
		t.Fatalf("合并挂载后表单发布 = %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(mux, http.MethodGet, "/forms/"+createdForm.ID+"/attachments/att-none", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("合并挂载后附件下载 = %d", rec.Code)
	}
}
