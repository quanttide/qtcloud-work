// Package workspace 提供工作区（Workspace）的 HTTP 处理器。
//
// 端点按「工作区 → 类别 → 产物」名链挂载：
//
//	GET    /workspaces                                              列出工作区
//	POST   /workspaces                                              创建工作区
//	GET    /workspaces/{workspace}                                  读取工作区
//	PATCH  /workspaces/{workspace}                                  更新工作区信息
//	DELETE /workspaces/{workspace}                                  删除工作区及其内容
//	GET    /workspaces/{workspace}/categories                       列出工作区内的类别
//	GET    /workspaces/{workspace}/categories/{category}/artifacts                       列出产物
//	GET    /workspaces/{workspace}/categories/{category}/artifacts/{artifact}            读取产物正文
//	PUT    /workspaces/{workspace}/categories/{category}/artifacts/{artifact}            写入产物（支持 If-Match）
//	DELETE /workspaces/{workspace}/categories/{category}/artifacts/{artifact}            删除产物
//
// 对象键：workspaces/<工作区>.json 与
// workspaces/<工作区>/categories/<类别>/artifacts/<产物>。
// 所有 /workspaces 请求须带 X-Qtcloud-Work-Token 头；令牌拼在 QTCLOUD_WORK_TOKEN。
package workspace

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-work-provider/internal/store"
)

const (
	maxArtifactBytes = 16 << 20
	metadataKey      = "metadata.json"
	metadataSchema   = "qtcloud.work/1"
	metadataPathRule = "workspaces/<工作区>/categories/<类别>/artifacts/<产物>"
	tokenHeader      = "X-Qtcloud-Work-Token"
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

// Category 是工作区下的产物类别。
type Category struct {
	Name string `json:"name"`
}

// Artifact 是产物的元信息；正文通过 GET 单个产物读取。
type Artifact struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	ETag      string `json:"etag"`
	UpdatedAt string `json:"updated_at"`
}

// workspaceSummary 是 metadata.json 里登记的单个工作区。
type workspaceSummary struct {
	Name      string `json:"name"`
	Title     string `json:"title"`
	UpdatedAt string `json:"updated_at"`
}

// workMetadata 是桶根 metadata.json：只登记 qtcloud-work 自己的工作区。
type workMetadata struct {
	Schema     string             `json:"schema"`
	PathRule   string             `json:"path_rule"`
	Workspaces []workspaceSummary `json:"workspaces"`
}

// Handler 是工作区端点的 HTTP 处理器。
type Handler struct {
	st    store.Store
	token string
	now   func() time.Time
}

// NewHandler 构造处理器。
func NewHandler(st store.Store, token string) *Handler {
	return &Handler{st: st, token: token, now: time.Now}
}

// Register 挂载工作区、类别与产物路由。
func (h *Handler) Register(mux *http.ServeMux) {
	sub := http.NewServeMux()
	sub.HandleFunc("GET /workspaces", h.list)
	sub.HandleFunc("POST /workspaces", h.create)
	sub.HandleFunc("GET /workspaces/{workspace}", h.get)
	sub.HandleFunc("PATCH /workspaces/{workspace}", h.patch)
	sub.HandleFunc("DELETE /workspaces/{workspace}", h.delete)
	sub.HandleFunc("GET /workspaces/{workspace}/categories", h.listCategories)
	sub.HandleFunc("GET /workspaces/{workspace}/categories/{category}/artifacts", h.listArtifacts)
	sub.HandleFunc("GET /workspaces/{workspace}/categories/{category}/artifacts/{artifact}", h.getArtifact)
	sub.HandleFunc("PUT /workspaces/{workspace}/categories/{category}/artifacts/{artifact}", h.putArtifact)
	sub.HandleFunc("DELETE /workspaces/{workspace}/categories/{category}/artifacts/{artifact}", h.deleteArtifact)

	mux.Handle("/workspaces", h.requireToken(sub))
	mux.Handle("/workspaces/", h.requireToken(sub))
}

func (h *Handler) requireToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get(tokenHeader)
		want := h.token
		if want == "" || subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			writeError(w, http.StatusForbidden, "forbidden", "工作区接口令牌无效")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func workspaceKey(name string) string {
	return "workspaces/" + name + ".json"
}

func workspaceContentPrefix(name string) string {
	return "workspaces/" + name + "/"
}

func categoriesPrefix(name string) string {
	return workspaceContentPrefix(name) + "categories/"
}

func artifactsPrefix(workspace, category string) string {
	return categoriesPrefix(workspace) + category + "/artifacts/"
}

func artifactKey(workspace, category, artifact string) string {
	return artifactsPrefix(workspace, category) + artifact
}

func validSlug(s string) bool {
	return slugPattern.MatchString(s)
}

// validSegment 校验类别与产物名：非空、不含 /、不是 . 或 ..。
func validSegment(s string) bool {
	return s != "" && s != "." && s != ".." && !strings.Contains(s, "/") && !strings.Contains(s, "\\")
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
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (h *Handler) load(name string) (*Workspace, error) {
	raw, err := h.st.GetObject(workspaceKey(name))
	if err != nil {
		return nil, err
	}
	var ws Workspace
	if err := json.Unmarshal(raw, &ws); err != nil {
		return nil, fmt.Errorf("解析工作区: %w", err)
	}
	return &ws, nil
}

func (h *Handler) allWorkspaces() ([]Workspace, error) {
	listing, err := h.st.ListObjects("workspaces/", "/")
	if err != nil {
		return nil, err
	}
	out := make([]Workspace, 0)
	for _, obj := range listing.Objects {
		if !strings.HasSuffix(obj.Key, ".json") {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(obj.Key, "workspaces/"), ".json")
		if name == "" || strings.Contains(name, "/") {
			continue
		}
		ws, err := h.load(name)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				continue
			}
			return nil, err
		}
		out = append(out, *ws)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// syncMetadata 重写桶根 metadata.json：只登记 qtcloud-work 自己的工作区。
func (h *Handler) syncMetadata() error {
	list, err := h.allWorkspaces()
	if err != nil {
		return err
	}
	md := workMetadata{
		Schema:     metadataSchema,
		PathRule:   metadataPathRule,
		Workspaces: make([]workspaceSummary, 0, len(list)),
	}
	for _, ws := range list {
		md.Workspaces = append(md.Workspaces, workspaceSummary{
			Name:      ws.Name,
			Title:     ws.Title,
			UpdatedAt: ws.UpdatedAt,
		})
	}
	raw, err := json.MarshalIndent(md, "", "  ")
	if err != nil {
		return err
	}
	return h.st.PutObject(metadataKey, raw)
}

func (h *Handler) list(w http.ResponseWriter, _ *http.Request) {
	list, err := h.allWorkspaces()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "列出工作区失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"workspaces": list})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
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
	if _, err := h.load(req.Name); err == nil {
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
	if err := h.st.PutObject(workspaceKey(req.Name), raw); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "保存工作区失败: "+err.Error())
		return
	}
	_ = h.syncMetadata()
	writeJSON(w, http.StatusCreated, ws)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("workspace")
	if !validSlug(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "工作区名称不合法")
		return
	}
	ws, err := h.load(name)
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
	name := r.PathValue("workspace")
	if !validSlug(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "工作区名称不合法")
		return
	}
	ws, err := h.load(name)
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
	if err := h.st.PutObject(workspaceKey(name), raw); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "保存工作区失败: "+err.Error())
		return
	}
	_ = h.syncMetadata()
	writeJSON(w, http.StatusOK, ws)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("workspace")
	if !validSlug(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "工作区名称不合法")
		return
	}
	if _, err := h.load(name); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "工作区不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取工作区失败: "+err.Error())
		return
	}
	if err := h.st.DeletePrefix(workspaceContentPrefix(name)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除工作区内容失败: "+err.Error())
		return
	}
	if err := h.st.DeleteObject(workspaceKey(name)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除工作区失败: "+err.Error())
		return
	}
	_ = h.syncMetadata()
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listCategories(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("workspace")
	if !validSlug(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "工作区名称不合法")
		return
	}
	if _, err := h.load(name); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "工作区不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取工作区失败: "+err.Error())
		return
	}
	prefix := categoriesPrefix(name)
	listing, err := h.st.ListObjects(prefix, "/")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "列出类别失败: "+err.Error())
		return
	}
	categories := make([]Category, 0, len(listing.Prefixes))
	for _, p := range listing.Prefixes {
		rest := strings.TrimSuffix(strings.TrimPrefix(p, prefix), "/")
		if rest == "" || strings.Contains(rest, "/") {
			continue
		}
		categories = append(categories, Category{Name: rest})
	}
	sort.Slice(categories, func(i, j int) bool { return categories[i].Name < categories[j].Name })
	writeJSON(w, http.StatusOK, map[string]any{"categories": categories})
}

func (h *Handler) listArtifacts(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("workspace")
	category := r.PathValue("category")
	if !validSlug(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "工作区名称不合法")
		return
	}
	if !validSegment(category) {
		writeError(w, http.StatusBadRequest, "invalid_request", "类别名称不合法")
		return
	}
	if _, err := h.load(name); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "工作区不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取工作区失败: "+err.Error())
		return
	}
	prefix := artifactsPrefix(name, category)
	listing, err := h.st.ListObjects(prefix, "/")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "列出产物失败: "+err.Error())
		return
	}
	artifacts := make([]Artifact, 0, len(listing.Objects))
	for _, obj := range listing.Objects {
		if strings.HasSuffix(obj.Key, "/") {
			continue
		}
		artifactName := strings.TrimPrefix(obj.Key, prefix)
		if artifactName == "" || strings.Contains(artifactName, "/") {
			continue
		}
		artifacts = append(artifacts, Artifact{
			Name:      artifactName,
			Size:      obj.Size,
			ETag:      obj.ETag,
			UpdatedAt: obj.UpdatedAt.UTC().Format(time.RFC3339),
		})
	}
	sort.Slice(artifacts, func(i, j int) bool { return artifacts[i].Name < artifacts[j].Name })
	writeJSON(w, http.StatusOK, map[string]any{"artifacts": artifacts})
}

func (h *Handler) getArtifact(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("workspace")
	category := r.PathValue("category")
	artifact := r.PathValue("artifact")
	if !validSlug(name) || !validSegment(category) || !validSegment(artifact) {
		writeError(w, http.StatusBadRequest, "invalid_request", "名称不合法")
		return
	}
	key := artifactKey(name, category, artifact)
	obj, err := h.st.StatObject(key)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "产物不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取产物元信息失败: "+err.Error())
		return
	}
	data, err := h.st.GetObject(key)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "产物不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取产物失败: "+err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	if obj.ETag != "" {
		w.Header().Set("ETag", `"`+obj.ETag+`"`)
	}
	if !obj.UpdatedAt.IsZero() {
		w.Header().Set("Last-Modified", obj.UpdatedAt.UTC().Format(http.TimeFormat))
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (h *Handler) putArtifact(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("workspace")
	category := r.PathValue("category")
	artifact := r.PathValue("artifact")
	if !validSlug(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "工作区名称不合法")
		return
	}
	if !validSegment(category) || !validSegment(artifact) {
		writeError(w, http.StatusBadRequest, "invalid_request", "类别或产物名称不合法")
		return
	}
	if _, err := h.load(name); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "工作区不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取工作区失败: "+err.Error())
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxArtifactBytes))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "产物正文超过 16 MiB 上限")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	ifMatch := strings.TrimSpace(r.Header.Get("If-Match"))
	obj, err := h.st.PutObjectIfMatch(artifactKey(name, category, artifact), body, ifMatch)
	if err != nil {
		if errors.Is(err, store.ErrETagMismatch) {
			writeError(w, http.StatusConflict, "etag_mismatch", "If-Match 与当前产物 ETag 不符")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "写入产物失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, Artifact{
		Name:      artifact,
		Size:      obj.Size,
		ETag:      obj.ETag,
		UpdatedAt: obj.UpdatedAt.UTC().Format(time.RFC3339),
	})
}

func (h *Handler) deleteArtifact(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("workspace")
	category := r.PathValue("category")
	artifact := r.PathValue("artifact")
	if !validSlug(name) || !validSegment(category) || !validSegment(artifact) {
		writeError(w, http.StatusBadRequest, "invalid_request", "名称不合法")
		return
	}
	if err := h.st.DeleteObject(artifactKey(name, category, artifact)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除产物失败: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
