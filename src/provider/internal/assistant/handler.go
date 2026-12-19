// Package assistant 提供工作区对话（Assistant）的 HTTP 处理器。
//
// 端点按「会话 → 消息 / 工作区变更」挂载：
//
//	POST   /assistant/sessions/{sessionId}/messages               发送消息（SSE），可带 workspace
//	DELETE /assistant/sessions/{sessionId}                        释放会话对应的 Agent
//	GET    /assistant/sessions/{sessionId}/workspace/changes      列出沙箱与工作区产物的差异
//	POST   /assistant/sessions/{sessionId}/workspace/apply        把沙箱变更写回工作区产物
//
// 会话由调用方（qtcloud provider）的对话标识标识；本服务只保存会话对应的
// qtcloud-pi Agent 标识与工作区同步状态（对象键 assistant/sessions/<sessionId>.json），
// 不保存对话消息历史。所有 /assistant 请求须带 X-Qtcloud-Work-Token 头。
package assistant

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/quanttide/qtcloud-work-provider/internal/pi"
	"github.com/quanttide/qtcloud-work-provider/internal/store"
	"github.com/quanttide/qtcloud-work-provider/internal/workcontext"
)

const (
	maxMessageBytes  = 1 << 20
	maxArtifactBytes = 16 << 20
	tokenHeader      = "X-Qtcloud-Work-Token"
	sessionPrefix    = "assistant/sessions/"
)

var (
	sessionIDPattern   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)
	slugPattern        = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	errSessionNotFound = errors.New("assistant: 会话不存在")
)

// sessionRecord 是落桶的会话状态：qtcloud-pi Agent 与工作区上下文/同步摘要。
type sessionRecord struct {
	SessionID     string   `json:"sessionId"`
	AgentID       string   `json:"agentId,omitempty"`
	ContextKey    string   `json:"contextKey,omitempty"`
	ContextDigest string   `json:"contextDigest,omitempty"`
	SyncKey       string   `json:"syncKey,omitempty"`
	SyncDigest    string   `json:"syncDigest,omitempty"`
	SyncFiles     []string `json:"syncFiles,omitempty"`
	CreatedAt     string   `json:"createdAt,omitempty"`
	UpdatedAt     string   `json:"updatedAt,omitempty"`
}

// WorkspaceChange 是一个工作区文件相对产物的待确认变更。
type WorkspaceChange struct {
	Action   string `json:"action"`
	Category string `json:"category"`
	Resource string `json:"resource"`
	Path     string `json:"path"`
	Size     int    `json:"size,omitempty"`
}

type workspaceRecord struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Handler 是 assistant 端点的 HTTP 处理器。
type Handler struct {
	st    store.Store
	pi    *pi.Client
	token string
	now   func() time.Time

	idMu   sync.Mutex
	lastID int64
}

// NewHandler 构造处理器。
func NewHandler(st store.Store, piClient *pi.Client, token string) *Handler {
	return &Handler{st: st, pi: piClient, token: token, now: time.Now}
}

// Register 挂载会话消息、会话删除与工作区变更/写回路由。
func (h *Handler) Register(mux *http.ServeMux) {
	sub := http.NewServeMux()
	sub.HandleFunc("POST /assistant/sessions/{sessionId}/messages", h.sendMessage)
	sub.HandleFunc("DELETE /assistant/sessions/{sessionId}", h.deleteSession)
	sub.HandleFunc("GET /assistant/sessions/{sessionId}/workspace/changes", h.getWorkspaceChanges)
	sub.HandleFunc("POST /assistant/sessions/{sessionId}/workspace/apply", h.applyWorkspaceChanges)

	mux.Handle("/assistant/", h.requireToken(sub))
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

func validSlug(s string) bool {
	return slugPattern.MatchString(s)
}

// validSegment 校验类别与产物名：非空、不含 /、不是 . 或 ..。
func validSegment(s string) bool {
	return s != "" && s != "." && s != ".." && !strings.Contains(s, "/") && !strings.Contains(s, "\\")
}

func sessionKey(sessionID string) string {
	return sessionPrefix + sessionID + ".json"
}

func workspaceKey(name string) string {
	return "workspaces/" + name + ".json"
}

func artifactsBase(workspace, category string) string {
	return fmt.Sprintf("workspaces/%s/categories/%s/artifacts/", workspace, category)
}

func artifactKey(workspace, category, artifact string) string {
	return fmt.Sprintf("workspaces/%s/categories/%s/artifacts/%s", workspace, category, artifact)
}

func (h *Handler) loadSession(sessionID string) (*sessionRecord, error) {
	raw, err := h.st.GetObject(sessionKey(sessionID))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	var rec sessionRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return nil, fmt.Errorf("解析会话失败: %w", err)
	}
	if rec.SessionID == "" {
		rec.SessionID = sessionID
	}
	return &rec, nil
}

func (h *Handler) saveSession(rec *sessionRecord) error {
	now := h.now().UTC().Format(time.RFC3339)
	if rec.CreatedAt == "" {
		rec.CreatedAt = now
	}
	rec.UpdatedAt = now
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return h.st.PutObject(sessionKey(rec.SessionID), raw)
}

func (h *Handler) loadWorkspace(name string) (*workspaceRecord, error) {
	raw, err := h.st.GetObject(workspaceKey(name))
	if err != nil {
		return nil, err
	}
	var ws workspaceRecord
	if err := json.Unmarshal(raw, &ws); err != nil {
		return nil, fmt.Errorf("解析工作区失败: %w", err)
	}
	return &ws, nil
}

// snapshot 读取工作区、类别与产物正文，组装工作区快照。
func (h *Handler) snapshot(workspace string) (*workcontext.Snapshot, error) {
	ws, err := h.loadWorkspace(workspace)
	if err != nil {
		return nil, err
	}
	snap := &workcontext.Snapshot{
		Workspace:   workspace,
		Title:       ws.Title,
		Description: ws.Description,
	}
	categoriesBase := "workspaces/" + workspace + "/categories/"
	listing, err := h.st.ListObjects(categoriesBase, "/")
	if err != nil {
		return nil, err
	}
	categories := make([]string, 0, len(listing.Prefixes))
	for _, p := range listing.Prefixes {
		rest := strings.TrimSuffix(strings.TrimPrefix(p, categoriesBase), "/")
		if rest == "" || strings.Contains(rest, "/") {
			continue
		}
		categories = append(categories, rest)
	}
	sort.Strings(categories)
	for _, category := range categories {
		prefix := artifactsBase(workspace, category)
		arts, err := h.st.ListObjects(prefix, "/")
		if err != nil {
			return nil, err
		}
		sorted := make([]store.Object, 0, len(arts.Objects))
		for _, obj := range arts.Objects {
			if strings.HasSuffix(obj.Key, "/") {
				continue
			}
			name := strings.TrimPrefix(obj.Key, prefix)
			if name == "" || strings.Contains(name, "/") {
				continue
			}
			sorted = append(sorted, obj)
		}
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].Key < sorted[j].Key })
		for _, obj := range sorted {
			name := strings.TrimPrefix(obj.Key, prefix)
			raw, err := h.st.GetObject(obj.Key)
			if err != nil {
				if errors.Is(err, store.ErrNotFound) {
					continue
				}
				return nil, err
			}
			if !utf8.Valid(raw) {
				snap.Omitted = append(snap.Omitted, fmt.Sprintf("%s/%s", category, name))
				continue
			}
			updatedAt := ""
			if !obj.UpdatedAt.IsZero() {
				updatedAt = obj.UpdatedAt.UTC().Format(time.RFC3339)
			}
			snap.Resources = append(snap.Resources, workcontext.Resource{
				Category:  category,
				Name:      name,
				UpdatedAt: updatedAt,
				Content:   string(raw),
			})
		}
	}
	return snap, nil
}

// createAgent 为会话创建新的 qtcloud-pi Agent，并清空上下文与同步状态。
func (h *Handler) createAgent(ctx context.Context, rec *sessionRecord) error {
	agentID, err := h.pi.CreateAgent(ctx)
	if err != nil {
		return err
	}
	rec.AgentID = agentID
	rec.ContextKey = ""
	rec.ContextDigest = ""
	rec.SyncKey = ""
	rec.SyncDigest = ""
	rec.SyncFiles = nil
	return nil
}

// prepareWorkspaceMessage 把工作区产物同步到 Agent 沙箱，并在快照变化时注入资料清单。
func (h *Handler) prepareWorkspaceMessage(ctx context.Context, rec *sessionRecord, workspace, message string) (string, error) {
	snap, err := h.snapshot(workspace)
	if err != nil {
		return "", err
	}
	key := "workspace:" + workspace
	if len(snap.Resources) > 0 {
		if err := h.syncWorkspace(ctx, rec, key, snap); err != nil {
			return "", err
		}
	}
	digest := snap.Digest()
	if rec.ContextKey != key || rec.ContextDigest != digest {
		rec.ContextKey = key
		rec.ContextDigest = digest
		return workcontext.Compose(snap, message), nil
	}
	return message, nil
}

func (h *Handler) syncWorkspace(ctx context.Context, rec *sessionRecord, key string, snap *workcontext.Snapshot) error {
	desired := make(map[string]string, len(snap.Resources))
	files := make([]string, 0, len(snap.Resources))
	for _, resource := range snap.Resources {
		path := snap.FilePath(resource.Category, resource.Name)
		desired[path] = resource.Content
		files = append(files, path)
	}
	sort.Strings(files)
	digest := snap.WorkspaceDigest()
	if rec.SyncKey == key && rec.SyncDigest == digest {
		return nil
	}
	if rec.SyncKey == key {
		for _, old := range rec.SyncFiles {
			if _, ok := desired[old]; ok {
				continue
			}
			if err := h.pi.DeleteFile(ctx, rec.AgentID, old); err != nil && !pi.IsNotFound(err) {
				return err
			}
		}
	}
	for _, path := range files {
		if err := h.pi.PutFile(ctx, rec.AgentID, path, desired[path]); err != nil {
			return err
		}
	}
	rec.SyncKey = key
	rec.SyncDigest = digest
	rec.SyncFiles = files
	return nil
}

func resetSessionAgent(rec *sessionRecord) {
	rec.AgentID = ""
	rec.ContextKey = ""
	rec.ContextDigest = ""
	rec.SyncKey = ""
	rec.SyncDigest = ""
	rec.SyncFiles = nil
}

func writePiFailure(w http.ResponseWriter, err error) {
	if pi.IsNotFound(err) {
		writeError(w, http.StatusNotFound, "not_found", "会话对应的 Agent 不存在或已过期")
		return
	}
	var piErr *pi.Error
	if errors.As(err, &piErr) {
		writeError(w, http.StatusBadGateway, "upstream_unavailable", "qtcloud-pi 调用失败: "+err.Error())
		return
	}
	writeError(w, http.StatusInternalServerError, "internal_error", "工作区操作失败: "+err.Error())
}

func (h *Handler) writeWorkspaceFailure(w http.ResponseWriter, rec *sessionRecord, err error) {
	switch {
	case errors.Is(err, errSessionNotFound):
		writeError(w, http.StatusNotFound, "not_found", "会话不存在")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "工作区不存在")
	case pi.IsNotFound(err):
		if rec != nil && rec.AgentID != "" {
			resetSessionAgent(rec)
			if saveErr := h.saveSession(rec); saveErr != nil {
				writeError(w, http.StatusInternalServerError, "internal_error", "保存会话失败: "+saveErr.Error())
				return
			}
		}
		writeError(w, http.StatusNotFound, "not_found", "会话对应的 Agent 不存在或已过期")
	default:
		writePiFailure(w, err)
	}
}

func (h *Handler) sendMessage(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionId")
	if !sessionIDPattern.MatchString(sessionID) {
		writeError(w, http.StatusBadRequest, "invalid_request", "sessionId 不合法")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxMessageBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	if len(body) > maxMessageBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "请求体超过 1 MiB")
		return
	}
	var req struct {
		Message   string `json:"message"`
		Workspace string `json:"workspace"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	if strings.TrimSpace(req.Message) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "message 不能为空")
		return
	}
	workspace := strings.TrimSpace(req.Workspace)
	if workspace != "" && !validSlug(workspace) {
		writeError(w, http.StatusBadRequest, "invalid_request", "workspace 须为工作区名称")
		return
	}
	upstream, ok := h.beginSessionMessage(w, r, sessionID, req.Message, workspace)
	if !ok {
		return
	}
	defer upstream.Body.Close()
	streamUpstream(w, upstream, nil)
}

// beginSessionMessage 解析会话、创建工作区上下文并通过 qtcloud-pi 发起对话，
// 返回尚未读取的上游 SSE 响应；错误响应直接写回 w。Agent 过期时重建并重试一次。
func (h *Handler) beginSessionMessage(w http.ResponseWriter, r *http.Request, sessionID, message, workspace string) (*http.Response, bool) {
	if workspace != "" {
		if _, err := h.loadWorkspace(workspace); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, http.StatusNotFound, "not_found", "工作区不存在")
				return nil, false
			}
			writeError(w, http.StatusInternalServerError, "internal_error", "读取工作区失败: "+err.Error())
			return nil, false
		}
	}

	rec, err := h.loadSession(sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "读取会话失败: "+err.Error())
		return nil, false
	}
	if rec == nil {
		rec = &sessionRecord{SessionID: sessionID}
	}
	createdAt := rec.CreatedAt

	var upstream *http.Response
	for attempt := 0; ; attempt++ {
		if rec.AgentID == "" {
			if err := h.createAgent(r.Context(), rec); err != nil {
				if pi.IsNotFound(err) && attempt == 0 {
					continue
				}
				writePiFailure(w, err)
				return nil, false
			}
		}
		payload := message
		if workspace != "" {
			composed, prepErr := h.prepareWorkspaceMessage(r.Context(), rec, workspace, message)
			if prepErr != nil {
				if pi.IsNotFound(prepErr) && attempt == 0 {
					rec = &sessionRecord{SessionID: sessionID, CreatedAt: createdAt}
					continue
				}
				if errors.Is(prepErr, store.ErrNotFound) {
					writeError(w, http.StatusNotFound, "not_found", "工作区不存在")
					return nil, false
				}
				writePiFailure(w, prepErr)
				return nil, false
			}
			payload = composed
		}
		resp, chatErr := h.pi.Chat(r.Context(), rec.AgentID, payload)
		if chatErr != nil {
			if pi.IsNotFound(chatErr) && attempt == 0 {
				rec = &sessionRecord{SessionID: sessionID, CreatedAt: createdAt}
				continue
			}
			writePiFailure(w, chatErr)
			return nil, false
		}
		upstream = resp
		break
	}

	if err := h.saveSession(rec); err != nil {
		upstream.Body.Close()
		writeError(w, http.StatusInternalServerError, "internal_error", "保存会话失败: "+err.Error())
		return nil, false
	}
	return upstream, true
}

// streamUpstream 把上游 SSE 响应逐块透传给客户端；onChunk 非空时同步喂给收集器。
func streamUpstream(w http.ResponseWriter, upstream *http.Response, onChunk func([]byte)) {
	contentType := upstream.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "text/event-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	buf := make([]byte, 32*1024)
	for {
		n, readErr := upstream.Body.Read(buf)
		if n > 0 {
			if onChunk != nil {
				onChunk(buf[:n])
			}
			if _, writeErr := w.Write(buf[:n]); writeErr != nil {
				break
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
		if readErr != nil {
			break
		}
	}
}

func (h *Handler) deleteSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionId")
	if !sessionIDPattern.MatchString(sessionID) {
		writeError(w, http.StatusBadRequest, "invalid_request", "sessionId 不合法")
		return
	}
	rec, err := h.loadSession(sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "读取会话失败: "+err.Error())
		return
	}
	if rec == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if rec.AgentID != "" {
		if err := h.pi.DeleteAgent(r.Context(), rec.AgentID); err != nil {
			writePiFailure(w, err)
			return
		}
	}
	if err := h.st.DeleteObject(sessionKey(sessionID)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除会话失败: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseArtifactPath(workspace, path string) (category, artifact string, ok bool) {
	prefix := "workspaces/" + workspace + "/categories/"
	if !strings.HasPrefix(path, prefix) {
		return "", "", false
	}
	parts := strings.Split(strings.TrimPrefix(path, prefix), "/")
	if len(parts) != 3 || parts[1] != "artifacts" {
		return "", "", false
	}
	if !validSegment(parts[0]) || !validSegment(parts[2]) {
		return "", "", false
	}
	return parts[0], parts[2], true
}

// computeChanges 对比 Agent 沙箱内的工作区文件与工作区产物，列出待确认变更。
func (h *Handler) computeChanges(ctx context.Context, rec *sessionRecord, workspace string) ([]WorkspaceChange, error) {
	if _, err := h.loadWorkspace(workspace); err != nil {
		return nil, err
	}
	if rec == nil || rec.AgentID == "" {
		return nil, errSessionNotFound
	}
	files, err := h.pi.ListFiles(ctx, rec.AgentID, workcontext.WorkspaceRoot(workspace)+"/")
	if err != nil {
		return nil, err
	}
	present := make(map[string]bool, len(files))
	changes := make([]WorkspaceChange, 0)
	for _, path := range files {
		category, artifact, ok := parseArtifactPath(workspace, path)
		if !ok {
			continue
		}
		present[path] = true
		content, err := h.pi.GetFile(ctx, rec.AgentID, path)
		if err != nil {
			return nil, err
		}
		existing, err := h.st.GetObject(artifactKey(workspace, category, artifact))
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				changes = append(changes, WorkspaceChange{Action: "create", Category: category, Resource: artifact, Path: path, Size: len(content)})
				continue
			}
			return nil, err
		}
		if string(existing) != content {
			changes = append(changes, WorkspaceChange{Action: "update", Category: category, Resource: artifact, Path: path, Size: len(content)})
		}
	}
	if rec.SyncKey == "workspace:"+workspace {
		for _, old := range rec.SyncFiles {
			if present[old] {
				continue
			}
			category, artifact, ok := parseArtifactPath(workspace, old)
			if !ok {
				continue
			}
			if _, err := h.st.StatObject(artifactKey(workspace, category, artifact)); err != nil {
				if errors.Is(err, store.ErrNotFound) {
					continue
				}
				return nil, err
			}
			changes = append(changes, WorkspaceChange{Action: "delete", Category: category, Resource: artifact, Path: old})
		}
	}
	sort.Slice(changes, func(i, j int) bool {
		if changes[i].Path == changes[j].Path {
			return changes[i].Action < changes[j].Action
		}
		return changes[i].Path < changes[j].Path
	})
	return changes, nil
}

func (h *Handler) getWorkspaceChanges(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionId")
	if !sessionIDPattern.MatchString(sessionID) {
		writeError(w, http.StatusBadRequest, "invalid_request", "sessionId 不合法")
		return
	}
	workspace := strings.TrimSpace(r.URL.Query().Get("workspace"))
	if !validSlug(workspace) {
		writeError(w, http.StatusBadRequest, "invalid_request", "workspace 须为工作区名称")
		return
	}
	h.workspaceChangesFor(w, r, sessionID, workspace)
}

// workspaceChangesFor 列出指定会话沙箱相对工作区产物的待确认变更。
func (h *Handler) workspaceChangesFor(w http.ResponseWriter, r *http.Request, sessionID, workspace string) {
	rec, err := h.loadSession(sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "读取会话失败: "+err.Error())
		return
	}
	changes, err := h.computeChanges(r.Context(), rec, workspace)
	if err != nil {
		h.writeWorkspaceFailure(w, rec, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"workspace": workspace,
		"changes":   changes,
	})
}

type preparedChange struct {
	change  WorkspaceChange
	content []byte
}

func (h *Handler) applyWorkspaceChanges(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionId")
	if !sessionIDPattern.MatchString(sessionID) {
		writeError(w, http.StatusBadRequest, "invalid_request", "sessionId 不合法")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxMessageBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	var req struct {
		Workspace string `json:"workspace"`
	}
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
			return
		}
	}
	workspace := strings.TrimSpace(req.Workspace)
	if !validSlug(workspace) {
		writeError(w, http.StatusBadRequest, "invalid_request", "workspace 须为工作区名称")
		return
	}
	h.applyWorkspaceChangesFor(w, r, sessionID, workspace)
}

// applyWorkspaceChangesFor 把指定会话沙箱内的工作区变更写回工作区产物。
func (h *Handler) applyWorkspaceChangesFor(w http.ResponseWriter, r *http.Request, sessionID, workspace string) {
	rec, err := h.loadSession(sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "读取会话失败: "+err.Error())
		return
	}
	changes, err := h.computeChanges(r.Context(), rec, workspace)
	if err != nil {
		h.writeWorkspaceFailure(w, rec, err)
		return
	}
	items := make([]preparedChange, 0, len(changes))
	for _, change := range changes {
		if change.Action == "delete" {
			items = append(items, preparedChange{change: change})
			continue
		}
		content, err := h.pi.GetFile(r.Context(), rec.AgentID, change.Path)
		if err != nil {
			h.writeWorkspaceFailure(w, rec, err)
			return
		}
		if len(content) > maxArtifactBytes {
			writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "产物正文超过 16 MiB 上限: "+change.Path)
			return
		}
		items = append(items, preparedChange{change: change, content: []byte(content)})
	}
	for _, item := range items {
		change := item.change
		if change.Action == "delete" {
			if err := h.st.DeleteObject(artifactKey(workspace, change.Category, change.Resource)); err != nil {
				writeError(w, http.StatusInternalServerError, "internal_error", "删除产物失败: "+err.Error())
				return
			}
			continue
		}
		if err := h.st.PutObject(artifactKey(workspace, change.Category, change.Resource), item.content); err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "写入产物失败: "+err.Error())
			return
		}
	}
	rec.ContextKey = ""
	rec.ContextDigest = ""
	rec.SyncKey = ""
	rec.SyncDigest = ""
	rec.SyncFiles = nil
	if err := h.saveSession(rec); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "保存会话失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"workspace": workspace,
		"applied":   len(items),
		"changes":   changes,
	})
}
