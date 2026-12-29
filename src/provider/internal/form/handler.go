// Package form 的 HTTP 处理：表单管理接口与状态流。
//
// 状态流：draft --publish--> published --close--> closed；
// 已发布再次发布幂等，已关闭重新发布沿用原填写链接；草稿不能关闭（409）。
package form

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-work-provider/internal/auth"
	"github.com/quanttide/qtcloud-work-provider/internal/store"
)

// DefaultPublicBaseURL 是填写链接的默认公开地址（部署配置可覆盖）。
const DefaultPublicBaseURL = "https://lite.work.cloud.quanttide.com"

// MetaSyncer 在表单创建或字段修改后同步表格元信息。
type MetaSyncer func(formID string, fields []Field, now string) error

// Handler 是表单端点的 HTTP 处理器。
type Handler struct {
	st            store.Store
	authn         *auth.Authenticator
	now           func() time.Time
	publicBaseURL string
	syncMeta      MetaSyncer
}

// NewHandler 构造处理器。publicBaseURL 为空时使用 DefaultPublicBaseURL。
func NewHandler(st store.Store, authn *auth.Authenticator, publicBaseURL string) *Handler {
	base := strings.TrimRight(strings.TrimSpace(publicBaseURL), "/")
	if base == "" {
		base = DefaultPublicBaseURL
	}
	return &Handler{st: st, authn: authn, now: time.Now, publicBaseURL: base}
}

// SetMetaSyncer 注入表格元信息同步；未注入时不同步（表格读取时仍会重建缓存）。
func (h *Handler) SetMetaSyncer(fn MetaSyncer) {
	h.syncMeta = fn
}

// Register 挂载表单管理路由，全部经服务 JWT 中间件。
func (h *Handler) Register(mux *http.ServeMux) {
	sub := http.NewServeMux()
	h.RegisterRoutes(sub)
	mux.Handle("/forms", h.authn.Require(sub))
	mux.Handle("/forms/", h.authn.Require(sub))
}

// RegisterRoutes 只注册表单路由，由调用方统一包鉴权中间件（供与表格路由合并挂载）。
func (h *Handler) RegisterRoutes(sub *http.ServeMux) {
	sub.HandleFunc("POST /forms", h.create)
	sub.HandleFunc("GET /forms", h.list)
	sub.HandleFunc("GET /forms/{formId}", h.get)
	sub.HandleFunc("PATCH /forms/{formId}", h.patch)
	sub.HandleFunc("POST /forms/{formId}/publish", h.publish)
	sub.HandleFunc("POST /forms/{formId}/close", h.close)
}

func formKey(id string) string {
	return "forms/" + id + ".json"
}

func newID(prefix string) string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%s%d", prefix, time.Now().UnixNano())
	}
	return prefix + hex.EncodeToString(b[:])
}

// newToken 生成不可猜测的填写令牌（24 字节随机，base64url 编码）。
func newToken() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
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

// decodeJSON 读取并解析请求体；超过 1 MiB 回 413，非法 JSON 回 400。
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) (int, string, string) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return http.StatusRequestEntityTooLarge, "payload_too_large", "请求体超过 1 MiB"
		}
		return http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON"
	}
	return 0, "", ""
}

func (h *Handler) timestamp() string {
	return h.now().UTC().Format(time.RFC3339)
}

func (h *Handler) syncTableMeta(sf *StoredForm) {
	if h.syncMeta == nil {
		return
	}
	if err := h.syncMeta(sf.ID, sf.Fields, sf.UpdatedAt); err != nil {
		log.Printf("form: 同步表格元信息失败: %v", err)
	}
}

// LoadForm 读取对象存储里的表单定义；不存在回 store.ErrNotFound。
func LoadForm(st store.Store, id string) (*StoredForm, error) {
	raw, err := st.GetObject(formKey(id))
	if err != nil {
		return nil, err
	}
	var sf StoredForm
	if err := json.Unmarshal(raw, &sf); err != nil {
		return nil, fmt.Errorf("解析表单: %w", err)
	}
	if sf.Fields == nil {
		sf.Fields = []Field{}
	}
	return &sf, nil
}

func (h *Handler) apiForm(sf *StoredForm) Form {
	fields := sf.Fields
	if fields == nil {
		fields = []Field{}
	}
	f := Form{
		ID:          sf.ID,
		Title:       sf.Title,
		Description: sf.Description,
		Status:      sf.Status,
		Fields:      fields,
		CreatedAt:   sf.CreatedAt,
		UpdatedAt:   sf.UpdatedAt,
		PublishedAt: sf.PublishedAt,
		ClosedAt:    sf.ClosedAt,
	}
	if sf.Token != "" {
		link := h.publicBaseURL + "/form/" + sf.Token
		f.Link = &link
	}
	return f
}

func (h *Handler) load(id string) (*StoredForm, error) {
	return LoadForm(h.st, id)
}

func (h *Handler) save(sf *StoredForm) error {
	raw, err := json.MarshalIndent(sf, "", "  ")
	if err != nil {
		return err
	}
	return h.st.PutObject(formKey(sf.ID), raw)
}

// allForms 读取 forms/ 下全部表单定义。
func (h *Handler) allForms() ([]*StoredForm, error) {
	return loadStoredForms(h.st)
}

func loadStoredForms(st store.Store) ([]*StoredForm, error) {
	keys, err := st.List("forms/")
	if err != nil {
		return nil, err
	}
	out := make([]*StoredForm, 0, len(keys))
	for _, key := range keys {
		rest := strings.TrimPrefix(key, "forms/")
		if rest == key || strings.Contains(rest, "/") || !strings.HasSuffix(rest, ".json") {
			continue
		}
		raw, err := st.GetObject(key)
		if err != nil {
			return nil, err
		}
		var sf StoredForm
		if err := json.Unmarshal(raw, &sf); err != nil {
			return nil, fmt.Errorf("解析表单 %s: %w", key, err)
		}
		if sf.Fields == nil {
			sf.Fields = []Field{}
		}
		out = append(out, &sf)
	}
	return out, nil
}

// FindByToken 按填写令牌查找已发布或已关闭的表单；令牌不存在、为空或对应
// 草稿表单时回 store.ErrNotFound。
func FindByToken(st store.Store, token string) (*StoredForm, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, store.ErrNotFound
	}
	forms, err := loadStoredForms(st)
	if err != nil {
		return nil, err
	}
	for _, sf := range forms {
		if sf.Status == StatusDraft || sf.Token == "" {
			continue
		}
		if subtle.ConstantTimeCompare([]byte(sf.Token), []byte(token)) == 1 {
			return sf, nil
		}
	}
	return nil, store.ErrNotFound
}

type createRequest struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Fields      []Field `json:"fields"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if status, code, msg := decodeJSON(w, r, &req); status != 0 {
		writeError(w, status, code, msg)
		return
	}
	if err := validateTitle(req.Title); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if err := validateDescription(req.Description); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if err := validateFields(req.Fields); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	fields := req.Fields
	if fields == nil {
		fields = []Field{}
	}
	now := h.timestamp()
	sf := &StoredForm{
		ID:          newID("fm-"),
		Title:       req.Title,
		Description: req.Description,
		Status:      StatusDraft,
		Fields:      fields,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := h.save(sf); err != nil {
		log.Printf("form: 保存表单失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "保存表单失败")
		return
	}
	h.syncTableMeta(sf)
	writeJSON(w, http.StatusCreated, h.apiForm(sf))
}

func (h *Handler) list(w http.ResponseWriter, _ *http.Request) {
	forms, err := h.allForms()
	if err != nil {
		log.Printf("form: 列出表单失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "列出表单失败")
		return
	}
	sort.SliceStable(forms, func(i, j int) bool {
		if forms[i].UpdatedAt != forms[j].UpdatedAt {
			return forms[i].UpdatedAt > forms[j].UpdatedAt
		}
		return forms[i].ID > forms[j].ID
	})
	out := make([]Form, 0, len(forms))
	for _, sf := range forms {
		out = append(out, h.apiForm(sf))
	}
	writeJSON(w, http.StatusOK, map[string]any{"forms": out})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	sf, status, code, msg := h.loadOrError(w, r.PathValue("formId"))
	if status != 0 {
		writeError(w, status, code, msg)
		return
	}
	writeJSON(w, http.StatusOK, h.apiForm(sf))
}

// loadOrError 读取路径上的表单；不存在回 404，存储异常回 500。
func (h *Handler) loadOrError(w http.ResponseWriter, id string) (*StoredForm, int, string, string) {
	sf, err := h.load(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, http.StatusNotFound, "not_found", "表单不存在"
		}
		log.Printf("form: 读取表单失败: %v", err)
		return nil, http.StatusInternalServerError, "internal_error", "读取表单失败"
	}
	return sf, 0, "", ""
}

type patchRequest struct {
	Title       *string  `json:"title"`
	Description *string  `json:"description"`
	Fields      *[]Field `json:"fields"`
}

func (h *Handler) patch(w http.ResponseWriter, r *http.Request) {
	var req patchRequest
	if status, code, msg := decodeJSON(w, r, &req); status != 0 {
		writeError(w, status, code, msg)
		return
	}
	if req.Title == nil && req.Description == nil && req.Fields == nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "至少提供 title、description 或 fields 之一")
		return
	}
	if req.Title != nil {
		if err := validateTitle(*req.Title); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
			return
		}
	}
	if req.Description != nil {
		if err := validateDescription(*req.Description); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
			return
		}
	}
	if req.Fields != nil {
		if err := validateFields(*req.Fields); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
			return
		}
	}
	sf, status, code, msg := h.loadOrError(w, r.PathValue("formId"))
	if status != 0 {
		writeError(w, status, code, msg)
		return
	}
	if req.Title != nil {
		sf.Title = *req.Title
	}
	if req.Description != nil {
		sf.Description = *req.Description
	}
	if req.Fields != nil {
		fields := *req.Fields
		if fields == nil {
			fields = []Field{}
		}
		sf.Fields = fields
	}
	sf.UpdatedAt = h.timestamp()
	if err := h.save(sf); err != nil {
		log.Printf("form: 保存表单失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "保存表单失败")
		return
	}
	h.syncTableMeta(sf)
	writeJSON(w, http.StatusOK, h.apiForm(sf))
}

func (h *Handler) publish(w http.ResponseWriter, r *http.Request) {
	sf, status, code, msg := h.loadOrError(w, r.PathValue("formId"))
	if status != 0 {
		writeError(w, status, code, msg)
		return
	}
	if len(sf.Fields) == 0 {
		writeError(w, http.StatusBadRequest, "invalid_request", "发布表单至少需要一个字段")
		return
	}
	if sf.Status == StatusPublished {
		writeJSON(w, http.StatusOK, h.apiForm(sf))
		return
	}
	if sf.Status != StatusDraft && sf.Status != StatusClosed {
		log.Printf("form: 表单状态非法: %q", sf.Status)
		writeError(w, http.StatusInternalServerError, "internal_error", "表单状态非法")
		return
	}
	if sf.Token == "" {
		token, err := newToken()
		if err != nil {
			log.Printf("form: 生成填写令牌失败: %v", err)
			writeError(w, http.StatusInternalServerError, "internal_error", "生成填写令牌失败")
			return
		}
		sf.Token = token
	}
	now := h.timestamp()
	sf.Status = StatusPublished
	sf.PublishedAt = &now
	sf.ClosedAt = nil
	sf.UpdatedAt = now
	if err := h.save(sf); err != nil {
		log.Printf("form: 保存表单失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "保存表单失败")
		return
	}
	writeJSON(w, http.StatusOK, h.apiForm(sf))
}

func (h *Handler) close(w http.ResponseWriter, r *http.Request) {
	sf, status, code, msg := h.loadOrError(w, r.PathValue("formId"))
	if status != 0 {
		writeError(w, status, code, msg)
		return
	}
	switch sf.Status {
	case StatusDraft:
		writeError(w, http.StatusConflict, "conflict", "草稿表单不能关闭")
		return
	case StatusClosed:
		writeJSON(w, http.StatusOK, h.apiForm(sf))
		return
	case StatusPublished:
		now := h.timestamp()
		sf.Status = StatusClosed
		sf.ClosedAt = &now
		sf.UpdatedAt = now
	default:
		log.Printf("form: 表单状态非法: %q", sf.Status)
		writeError(w, http.StatusInternalServerError, "internal_error", "表单状态非法")
		return
	}
	if err := h.save(sf); err != nil {
		log.Printf("form: 保存表单失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "保存表单失败")
		return
	}
	writeJSON(w, http.StatusOK, h.apiForm(sf))
}
