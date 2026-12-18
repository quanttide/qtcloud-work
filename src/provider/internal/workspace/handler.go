// Package workspace 提供工作区（Workspace）的 HTTP 处理器。
//
// 端点按量潮知识工作规范的「工作台 → 工作区」名链挂载：
//
//	POST   /workbenches/{workbench}/workspaces                    创建工作区
//	GET    /workbenches/{workbench}/workspaces                    列出工作区
//	GET    /workbenches/{workbench}/workspaces/{workspace}        读取工作区
//	PATCH  /workbenches/{workbench}/workspaces/{workspace}        更新工作区信息
//	GET    /workbenches/{workbench}/workspaces/{workspace}/materials|workflows|worktasks|artifacts
//
// 工作区是逻辑单元：名称在其所属工作台内唯一，键按名称落盘。
package workspace

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-work-provider/internal/store"
)

const (
	defaultListLimit = 100
	maxListLimit     = 1000
)

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Workspace 是接口返回的工作区对象。
type Workspace struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// Handler 是工作区端点的 HTTP 处理器。
type Handler struct {
	st  *store.FileStore
	now func() time.Time
}

// NewHandler 构造处理器。
func NewHandler(st *store.FileStore) *Handler {
	return &Handler{st: st, now: time.Now}
}

// Register 挂载工作区与子资源列表路由。
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /workbenches/{workbench}/workspaces", h.list)
	mux.HandleFunc("POST /workbenches/{workbench}/workspaces", h.create)

	mux.HandleFunc("GET /workbenches/{workbench}/workspaces/{workspace}", h.get)
	mux.HandleFunc("PATCH /workbenches/{workbench}/workspaces/{workspace}", h.patch)

	for _, kind := range []string{"materials", "workflows", "worktasks", "artifacts"} {
		mux.HandleFunc("GET /workbenches/{workbench}/workspaces/{workspace}/"+kind, h.listSubresource(kind))
	}
}

func workspacePrefix(workbench string) string {
	return "workbenches/" + workbench + "/workspaces/"
}

func workspaceKey(workbench, name string) string {
	return workspacePrefix(workbench) + name + ".json"
}

func validSlug(s string) bool {
	return slugPattern.MatchString(s)
}

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("ws-%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": msg,
		},
	})
}

type createRequest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	workbench := r.PathValue("workbench")
	if !validSlug(workbench) {
		writeError(w, http.StatusBadRequest, "invalid_request", "workbench 名称不合法")
		return
	}
	keys, err := h.st.List(workspacePrefix(workbench))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "列出工作区失败: "+err.Error())
		return
	}
	workspaces := make([]Workspace, 0, len(keys))
	for _, key := range keys {
		if !strings.HasSuffix(key, ".json") {
			continue
		}
		raw, err := h.st.Get(key)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "读取工作区失败: "+err.Error())
			return
		}
		var ws Workspace
		if err := json.Unmarshal(raw, &ws); err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "解析工作区失败: "+err.Error())
			return
		}
		workspaces = append(workspaces, ws)
	}
	sort.Slice(workspaces, func(i, j int) bool { return workspaces[i].Name < workspaces[j].Name })
	writeJSON(w, http.StatusOK, map[string]any{"workspaces": workspaces})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	workbench := r.PathValue("workbench")
	if !validSlug(workbench) {
		writeError(w, http.StatusBadRequest, "invalid_request", "workbench 名称不合法")
		return
	}
	var req createRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	if req.ID != "" || req.CreatedAt != "" || req.UpdatedAt != "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "id、created_at、updated_at 由服务端生成，请求里不能带")
		return
	}
	if !validSlug(req.Name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "name 须匹配 ^[a-z0-9][a-z0-9-]*$")
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "title 必填")
		return
	}

	key := workspaceKey(workbench, req.Name)
	if _, err := h.st.Get(key); err == nil {
		writeError(w, http.StatusConflict, "conflict", "工作区已存在")
		return
	} else if !errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusInternalServerError, "internal_error", "检查工作区失败: "+err.Error())
		return
	}

	now := h.now().UTC().Format(time.RFC3339)
	ws := Workspace{
		ID:          newUUID(),
		Name:        req.Name,
		Title:       req.Title,
		Description: req.Description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	raw, err := json.MarshalIndent(ws, "", "  ")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "序列化工作区失败")
		return
	}
	if err := h.st.Put(key, raw); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "保存工作区失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, ws)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	workbench := r.PathValue("workbench")
	name := r.PathValue("workspace")
	if !validSlug(workbench) || !validSlug(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "名称不合法")
		return
	}
	ws, err := h.load(workbench, name)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "工作区不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取工作区失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ws)
}

type patchRequest struct {
	Name        *string `json:"name"`
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

func (h *Handler) patch(w http.ResponseWriter, r *http.Request) {
	workbench := r.PathValue("workbench")
	name := r.PathValue("workspace")
	if !validSlug(workbench) || !validSlug(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "名称不合法")
		return
	}
	ws, err := h.load(workbench, name)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "工作区不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取工作区失败: "+err.Error())
		return
	}
	var req patchRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	if req.Name != nil && *req.Name != ws.Name {
		writeError(w, http.StatusBadRequest, "invalid_request", "工作区 name 不可改")
		return
	}
	if req.Title == nil && req.Description == nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "至少提供 title 或 description")
		return
	}
	if req.Title != nil {
		if strings.TrimSpace(*req.Title) == "" {
			writeError(w, http.StatusBadRequest, "invalid_request", "title 不能为空")
			return
		}
		ws.Title = *req.Title
	}
	if req.Description != nil {
		ws.Description = *req.Description
	}
	ws.UpdatedAt = h.now().UTC().Format(time.RFC3339)
	raw, err := json.MarshalIndent(ws, "", "  ")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "序列化工作区失败")
		return
	}
	if err := h.st.Put(workspaceKey(workbench, name), raw); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "保存工作区失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ws)
}

func (h *Handler) load(workbench, name string) (*Workspace, error) {
	raw, err := h.st.Get(workspaceKey(workbench, name))
	if err != nil {
		return nil, err
	}
	var ws Workspace
	if err := json.Unmarshal(raw, &ws); err != nil {
		return nil, fmt.Errorf("解析工作区: %w", err)
	}
	return &ws, nil
}

// listSubresource 列出工作区下的某类对象（materials / workflows / worktasks / artifacts）。
// 对象按 <工作区>/<类>/ 前缀存放；支持 limit 与 cursor（十进制偏移）分页。
func (h *Handler) listSubresource(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		workbench := r.PathValue("workbench")
		name := r.PathValue("workspace")
		if !validSlug(workbench) || !validSlug(name) {
			writeError(w, http.StatusBadRequest, "invalid_request", "名称不合法")
			return
		}
		if _, err := h.load(workbench, name); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, http.StatusNotFound, "not_found", "工作区不存在")
				return
			}
			writeError(w, http.StatusInternalServerError, "internal_error", "读取工作区失败: "+err.Error())
			return
		}
		limit := defaultListLimit
		if raw := r.URL.Query().Get("limit"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil || parsed <= 0 {
				writeError(w, http.StatusBadRequest, "invalid_request", "limit 须为正整数")
				return
			}
			if parsed > maxListLimit {
				parsed = maxListLimit
			}
			limit = parsed
		}
		offset := 0
		if raw := r.URL.Query().Get("cursor"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil || parsed < 0 {
				writeError(w, http.StatusBadRequest, "invalid_request", "cursor 不合法")
				return
			}
			offset = parsed
		}

		prefix := workspacePrefix(workbench) + name + "/" + kind + "/"
		keys, err := h.st.List(prefix)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "列出对象失败: "+err.Error())
			return
		}
		jsonKeys := make([]string, 0, len(keys))
		for _, key := range keys {
			if strings.HasSuffix(key, ".json") {
				jsonKeys = append(jsonKeys, key)
			}
		}
		if offset > len(jsonKeys) {
			offset = len(jsonKeys)
		}
		end := offset + limit
		next := ""
		if end < len(jsonKeys) {
			next = strconv.Itoa(end)
		} else {
			end = len(jsonKeys)
		}
		items := make([]json.RawMessage, 0, end-offset)
		for _, key := range jsonKeys[offset:end] {
			raw, err := h.st.Get(key)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "internal_error", "读取对象失败: "+err.Error())
				return
			}
			items = append(items, json.RawMessage(raw))
		}
		body := map[string]any{kind: items}
		if next != "" {
			body["next_cursor"] = next
		}
		writeJSON(w, http.StatusOK, body)
	}
}
