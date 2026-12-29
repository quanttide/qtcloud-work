// Package public 提供公开填写接口：按填写令牌读取已发布表单、上传附件与提交表单。
//
// 公开接口不挂服务 JWT 中间件，以填写令牌作为访问凭据；草稿令牌不可访问，
// 已关闭表单可读取状态为 closed 但不可上传附件或提交。
//
// 端点：
//
//	GET  /public/forms/{token}                  读取已发布或已关闭表单
//	POST /public/forms/{token}/attachments      上传附件（仅 published）
//	POST /public/forms/{token}/submissions      提交表单（仅 published）
package public

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/quanttide/qtcloud-work-provider/internal/form"
	"github.com/quanttide/qtcloud-work-provider/internal/store"
	"github.com/quanttide/qtcloud-work-provider/internal/table"
)

// Handler 是公开填写端点的 HTTP 处理器。
type Handler struct {
	st    store.Store
	table *table.Handler
}

// NewHandler 构造处理器；tableHandler 用于写入记录与保存附件。
func NewHandler(st store.Store, tableHandler *table.Handler) *Handler {
	return &Handler{st: st, table: tableHandler}
}

// Register 挂载公开填写路由（不包鉴权中间件）。
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /public/forms/{token}", h.getForm)
	mux.HandleFunc("POST /public/forms/{token}/attachments", h.uploadAttachment)
	mux.HandleFunc("POST /public/forms/{token}/submissions", h.submit)
}

type publicForm struct {
	Status      string       `json:"status"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Fields      []form.Field `json:"fields"`
}

func (h *Handler) getForm(w http.ResponseWriter, r *http.Request) {
	sf, ok := h.lookupForm(w, r.PathValue("token"))
	if !ok {
		return
	}
	fields := sf.Fields
	if fields == nil {
		fields = []form.Field{}
	}
	writeJSON(w, http.StatusOK, publicForm{
		Status:      sf.Status,
		Title:       sf.Title,
		Description: sf.Description,
		Fields:      fields,
	})
}

// lookupForm 按路径令牌解析表单；无效令牌回 404，内部错误回 500。
func (h *Handler) lookupForm(w http.ResponseWriter, token string) (*form.StoredForm, bool) {
	sf, err := form.FindByToken(h.st, token)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "填写链接无效")
			return nil, false
		}
		log.Printf("public: 查找表单失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "读取表单失败")
		return nil, false
	}
	return sf, true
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
