package table

import (
	"bytes"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"errors"
	"log"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/quanttide/qtcloud-work-provider/internal/auth"
	"github.com/quanttide/qtcloud-work-provider/internal/form"
	"github.com/quanttide/qtcloud-work-provider/internal/store"
)

// Handler 是表格、记录与附件下载端点的 HTTP 处理器。
type Handler struct {
	st    store.Store
	authn *auth.Authenticator
	now   func() time.Time
}

// NewHandler 构造处理器。
func NewHandler(st store.Store, authn *auth.Authenticator) *Handler {
	return &Handler{st: st, authn: authn, now: time.Now}
}

// Register 挂载表格相关路由，全部经服务 JWT 中间件（独立挂载时使用）。
func (h *Handler) Register(mux *http.ServeMux) {
	sub := http.NewServeMux()
	h.RegisterRoutes(sub)
	mux.Handle("/forms", h.authn.Require(sub))
	mux.Handle("/forms/", h.authn.Require(sub))
}

// RegisterRoutes 只注册表格路由，由调用方统一包鉴权中间件（供与表单路由合并挂载）。
func (h *Handler) RegisterRoutes(sub *http.ServeMux) {
	sub.HandleFunc("GET /forms/{formId}/table", h.getTable)
	sub.HandleFunc("GET /forms/{formId}/table/records", h.listRecords)
	sub.HandleFunc("GET /forms/{formId}/table/records/{recordId}", h.getRecord)
	sub.HandleFunc("DELETE /forms/{formId}/table/records/{recordId}", h.deleteRecord)
	sub.HandleFunc("GET /forms/{formId}/table/export", h.export)
	sub.HandleFunc("GET /forms/{formId}/attachments/{attachmentId}", h.getAttachment)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}

func (h *Handler) loadFormOrError(w http.ResponseWriter, id string) (*form.StoredForm, int, string, string) {
	sf, err := form.LoadForm(h.st, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, http.StatusNotFound, "not_found", "表单不存在"
		}
		log.Printf("table: 读取表单失败: %v", err)
		return nil, http.StatusInternalServerError, "internal_error", "读取表单失败"
	}
	return sf, 0, "", ""
}

type listResponse struct {
	Records     []Record `json:"records"`
	RecordCount int      `json:"recordCount"`
	NextCursor  string   `json:"nextCursor,omitempty"`
}

func encodeCursor(offset int) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(offset)))
}

func decodeCursor(raw string) (int, bool) {
	if raw == "" {
		return 0, true
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return 0, false
	}
	n, err := strconv.Atoi(string(decoded))
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

func (h *Handler) getTable(w http.ResponseWriter, r *http.Request) {
	sf, status, code, msg := h.loadFormOrError(w, r.PathValue("formId"))
	if status != 0 {
		writeError(w, status, code, msg)
		return
	}
	_, meta, err := h.reconcile(sf, "")
	if err != nil {
		log.Printf("table: 读取表格失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "读取表格失败")
		return
	}
	writeJSON(w, http.StatusOK, meta)
}

func (h *Handler) listRecords(w http.ResponseWriter, r *http.Request) {
	sf, status, code, msg := h.loadFormOrError(w, r.PathValue("formId"))
	if status != 0 {
		writeError(w, status, code, msg)
		return
	}
	q := r.URL.Query()
	limit, ok := parseLimit(q.Get("limit"))
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_request", "limit 须为 1–200 的整数")
		return
	}
	offset, ok := decodeCursor(q.Get("cursor"))
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_request", "cursor 不合法")
		return
	}
	records, _, err := h.reconcile(sf, "")
	if err != nil {
		log.Printf("table: 列出记录失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "列出记录失败")
		return
	}
	sortRecordsDesc(records)
	if offset > len(records) {
		offset = len(records)
	}
	end := offset + limit
	if end > len(records) {
		end = len(records)
	}
	page := records[offset:end]
	nextCursor := ""
	if end < len(records) {
		nextCursor = encodeCursor(end)
	}
	writeJSON(w, http.StatusOK, listResponse{
		Records:     page,
		RecordCount: len(records),
		NextCursor:  nextCursor,
	})
}

func (h *Handler) getRecord(w http.ResponseWriter, r *http.Request) {
	formID := r.PathValue("formId")
	recordID := r.PathValue("recordId")
	if _, status, code, msg := h.loadFormOrError(w, formID); status != 0 {
		writeError(w, status, code, msg)
		return
	}
	rec, err := h.loadRecord(formID, recordID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "记录不存在")
			return
		}
		log.Printf("table: 读取记录失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "读取记录失败")
		return
	}
	if rec.FormID != formID {
		writeError(w, http.StatusNotFound, "not_found", "记录不存在")
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (h *Handler) deleteRecord(w http.ResponseWriter, r *http.Request) {
	formID := r.PathValue("formId")
	recordID := r.PathValue("recordId")
	sf, status, code, msg := h.loadFormOrError(w, formID)
	if status != 0 {
		writeError(w, status, code, msg)
		return
	}
	rec, err := h.loadRecord(formID, recordID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		log.Printf("table: 读取记录失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "读取记录失败")
		return
	}
	for _, attachmentID := range attachmentIDsInData(rec.Data) {
		if err := h.st.DeletePrefix(attachmentPrefix(formID, attachmentID)); err != nil {
			log.Printf("table: 删除附件失败: %v", err)
			writeError(w, http.StatusInternalServerError, "internal_error", "删除记录失败")
			return
		}
	}
	if err := h.st.DeleteObject(recordKey(formID, recordID)); err != nil {
		log.Printf("table: 删除记录失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "删除记录失败")
		return
	}
	if _, _, err := h.reconcile(sf, h.timestamp()); err != nil {
		log.Printf("table: 删除后重建索引失败（记录已删除）: %v", err)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) export(w http.ResponseWriter, r *http.Request) {
	sf, status, code, msg := h.loadFormOrError(w, r.PathValue("formId"))
	if status != 0 {
		writeError(w, status, code, msg)
		return
	}
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "csv"
	}
	if format != "csv" && format != "jsonl" {
		writeError(w, http.StatusBadRequest, "invalid_request", "format 须为 csv 或 jsonl")
		return
	}
	records, _, err := h.reconcile(sf, "")
	if err != nil {
		log.Printf("table: 导出失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "导出失败")
		return
	}

	var body []byte
	contentType := "text/csv; charset=utf-8"
	if format == "csv" {
		body, err = buildCSV(sf.Fields, records)
	} else {
		contentType = "application/x-ndjson"
		body, err = buildJSONL(sf.Fields, records)
	}
	if err != nil {
		log.Printf("table: 导出序列化失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "导出失败")
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+sf.ID+"."+format+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func buildCSV(fields []form.Field, records []Record) ([]byte, error) {
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF})
	writer := csv.NewWriter(&buf)
	header := make([]string, 0, 2+len(fields))
	header = append(header, "recordId", "submittedAt")
	for _, field := range fields {
		header = append(header, field.Label)
	}
	if err := writer.Write(header); err != nil {
		return nil, err
	}
	for _, rec := range records {
		row := make([]string, 0, 2+len(fields))
		row = append(row, rec.ID, rec.SubmittedAt)
		for _, field := range fields {
			row = append(row, csvValue(field, rec.Data[field.ID]))
		}
		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func buildJSONL(fields []form.Field, records []Record) ([]byte, error) {
	var buf bytes.Buffer
	for _, rec := range records {
		out := Record{
			ID:          rec.ID,
			FormID:      rec.FormID,
			SubmittedAt: rec.SubmittedAt,
			Data:        filterData(fields, rec.Data),
		}
		line, err := json.Marshal(out)
		if err != nil {
			return nil, err
		}
		buf.Write(line)
		buf.WriteByte('\n')
	}
	return buf.Bytes(), nil
}

func (h *Handler) getAttachment(w http.ResponseWriter, r *http.Request) {
	formID := r.PathValue("formId")
	attachmentID := r.PathValue("attachmentId")
	if _, status, code, msg := h.loadFormOrError(w, formID); status != 0 {
		writeError(w, status, code, msg)
		return
	}
	meta, err := h.loadAttachmentMeta(formID, attachmentID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "附件不存在")
			return
		}
		log.Printf("table: 读取附件失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "读取附件失败")
		return
	}
	content, err := h.st.GetObject(attachmentContentKey(formID, attachmentID))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "附件不存在")
			return
		}
		log.Printf("table: 读取附件正文失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "读取附件失败")
		return
	}
	contentType := meta.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": meta.Name})
	if disposition == "" {
		disposition = "attachment"
	}
	w.Header().Set("Content-Disposition", disposition)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content)
}
