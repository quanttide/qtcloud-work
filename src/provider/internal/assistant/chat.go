package assistant

// /chat 对话端点：与 qtcloud provider 云 API 参考第 8 节同款，对话与消息历史由本服务落桶，
// 工作区上下文、qtcloud-pi 调用与 assistant 会话实现共用同一层：
//
//	POST   /chat                                                      创建对话
//	GET    /chat                                                      列出对话
//	GET    /chat/{conversationId}                                     获取对话
//	DELETE /chat/{conversationId}                                     删除对话与消息历史
//	GET    /chat/{conversationId}/messages                            列出消息历史
//	POST   /chat/{conversationId}/messages                            发送消息（SSE）
//	GET    /chat/{conversationId}/workspace/changes?workspace=        列出工作区变更
//	POST   /chat/{conversationId}/workspace/apply                     写回工作区产物
//
// 对象键：chat/<conversationId>.json 与
// chat/<conversationId>/messages/<messageId>.json；conversationId 同时就是
// assistant 会话标识（assistant/sessions/<conversationId>.json 仍只存 Agent 与同步状态）。

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/quanttide/qtcloud-work-provider/internal/store"
)

const (
	maxConversationTitleRunes = 200
	maxDerivedTitleRunes      = 40
)

// conversationRecord 是落桶的对话记录。
type conversationRecord struct {
	ID        string `json:"id"`
	Title     string `json:"title,omitempty"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// Conversation 是接口返回的对话对象。
type Conversation struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// ChatMessage 是对话中的一条消息。
type ChatMessage struct {
	ID        string `json:"id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	Workspace string `json:"workspace,omitempty"`
	CreatedAt string `json:"createdAt"`
}

func chatConversationKey(conversationID string) string {
	return "chat/" + conversationID + ".json"
}

func chatConversationMessagesPrefix(conversationID string) string {
	return "chat/" + conversationID + "/messages/"
}

func chatMessageKey(conversationID, messageID string) string {
	return "chat/" + conversationID + "/messages/" + messageID + ".json"
}

func conversationView(rec conversationRecord) Conversation {
	return Conversation{
		ID:        rec.ID,
		Title:     rec.Title,
		CreatedAt: rec.CreatedAt,
		UpdatedAt: rec.UpdatedAt,
	}
}

// nextID 生成 cv-<unixnano> / msg-<unixnano> 形式的标识，并保证同进程内单调递增。
func (h *Handler) nextID(prefix string, now time.Time) string {
	h.idMu.Lock()
	defer h.idMu.Unlock()
	n := now.UnixNano()
	if n <= h.lastID {
		n = h.lastID + 1
	}
	h.lastID = n
	return fmt.Sprintf("%s-%d", prefix, n)
}

// RegisterChat 挂载 /chat 对话、消息与工作区路由（与 assistant 共用令牌校验）。
func (h *Handler) RegisterChat(mux *http.ServeMux) {
	sub := http.NewServeMux()
	sub.HandleFunc("GET /chat", h.listConversations)
	sub.HandleFunc("POST /chat", h.createConversation)
	sub.HandleFunc("GET /chat/{conversationId}", h.getConversation)
	sub.HandleFunc("DELETE /chat/{conversationId}", h.deleteConversation)
	sub.HandleFunc("GET /chat/{conversationId}/messages", h.listMessages)
	sub.HandleFunc("POST /chat/{conversationId}/messages", h.chatSendMessage)
	sub.HandleFunc("GET /chat/{conversationId}/workspace/changes", h.chatGetWorkspaceChanges)
	sub.HandleFunc("POST /chat/{conversationId}/workspace/apply", h.chatApplyWorkspaceChanges)

	mux.Handle("/chat", h.authn.Require(sub))
	mux.Handle("/chat/", h.authn.Require(sub))
}

func (h *Handler) loadConversation(conversationID string) (*conversationRecord, int, string, string) {
	if !sessionIDPattern.MatchString(conversationID) {
		return nil, http.StatusBadRequest, "invalid_request", "conversationId 不合法"
	}
	raw, err := h.st.GetObject(chatConversationKey(conversationID))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, http.StatusNotFound, "not_found", "对话不存在"
		}
		return nil, http.StatusInternalServerError, "internal_error", "读取对话失败: " + err.Error()
	}
	var rec conversationRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return nil, http.StatusInternalServerError, "internal_error", "解析对话失败"
	}
	if rec.ID != conversationID {
		return nil, http.StatusNotFound, "not_found", "对话不存在"
	}
	return &rec, 0, "", ""
}

func (h *Handler) saveConversation(rec conversationRecord) error {
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return h.st.PutObject(chatConversationKey(rec.ID), raw)
}

func (h *Handler) saveChatMessage(conversationID string, msg ChatMessage) error {
	raw, err := json.MarshalIndent(msg, "", "  ")
	if err != nil {
		return err
	}
	return h.st.PutObject(chatMessageKey(conversationID, msg.ID), raw)
}

func truncateRunes(s string, limit int) string {
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	return string(runes[:limit]) + "…"
}

func deriveConversationTitle(message string) string {
	text := strings.Join(strings.Fields(message), " ")
	if text == "" {
		return ""
	}
	return truncateRunes(text, maxDerivedTitleRunes)
}

func (h *Handler) createConversation(w http.ResponseWriter, r *http.Request) {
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
		Title string `json:"title"`
	}
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
			return
		}
	}
	title := strings.TrimSpace(req.Title)
	if utf8.RuneCountInString(title) > maxConversationTitleRunes {
		writeError(w, http.StatusBadRequest, "invalid_request", "title 超过 200 个字符")
		return
	}
	now := h.now()
	ts := now.UTC().Format(time.RFC3339)
	rec := conversationRecord{
		ID:        h.nextID("cv", now),
		Title:     title,
		CreatedAt: ts,
		UpdatedAt: ts,
	}
	if err := h.saveConversation(rec); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "保存对话失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, conversationView(rec))
}

func (h *Handler) listConversations(w http.ResponseWriter, _ *http.Request) {
	const prefix = "chat/"
	listing, err := h.st.ListObjects(prefix, "/")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "读取对话列表失败: "+err.Error())
		return
	}
	conversations := make([]Conversation, 0, len(listing.Objects))
	for _, obj := range listing.Objects {
		rest := strings.TrimPrefix(obj.Key, prefix)
		if rest == "" || strings.Contains(rest, "/") || !strings.HasSuffix(rest, ".json") {
			continue
		}
		raw, err := h.st.GetObject(obj.Key)
		if err != nil {
			continue
		}
		var rec conversationRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			continue
		}
		if rec.ID == "" {
			continue
		}
		conversations = append(conversations, conversationView(rec))
	}
	sort.Slice(conversations, func(i, j int) bool {
		if conversations[i].UpdatedAt == conversations[j].UpdatedAt {
			return conversations[i].ID > conversations[j].ID
		}
		return conversations[i].UpdatedAt > conversations[j].UpdatedAt
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"conversations": conversations,
	})
}

func (h *Handler) getConversation(w http.ResponseWriter, r *http.Request) {
	rec, status, code, msg := h.loadConversation(r.PathValue("conversationId"))
	if status != 0 {
		writeError(w, status, code, msg)
		return
	}
	writeJSON(w, http.StatusOK, conversationView(*rec))
}

func (h *Handler) deleteConversation(w http.ResponseWriter, r *http.Request) {
	conversationID := r.PathValue("conversationId")
	if _, status, code, msg := h.loadConversation(conversationID); status != 0 {
		writeError(w, status, code, msg)
		return
	}
	session, err := h.loadSession(conversationID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "读取会话失败: "+err.Error())
		return
	}
	if session != nil && session.AgentID != "" {
		if err := h.pi.DeleteAgent(r.Context(), session.AgentID); err != nil {
			writePiFailure(w, err)
			return
		}
	}
	if err := h.st.DeleteObject(sessionKey(conversationID)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除会话失败: "+err.Error())
		return
	}
	if err := h.st.DeletePrefix(chatConversationMessagesPrefix(conversationID)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除对话消息失败: "+err.Error())
		return
	}
	if err := h.st.DeleteObject(chatConversationKey(conversationID)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除对话失败: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listMessages(w http.ResponseWriter, r *http.Request) {
	conversationID := r.PathValue("conversationId")
	if _, status, code, msg := h.loadConversation(conversationID); status != 0 {
		writeError(w, status, code, msg)
		return
	}
	listing, err := h.st.ListObjects(chatConversationMessagesPrefix(conversationID), "")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "读取对话消息失败: "+err.Error())
		return
	}
	keys := make([]string, 0, len(listing.Objects))
	for _, obj := range listing.Objects {
		if strings.HasSuffix(obj.Key, ".json") {
			keys = append(keys, obj.Key)
		}
	}
	sort.Strings(keys)
	messages := make([]ChatMessage, 0, len(keys))
	for _, key := range keys {
		raw, err := h.st.GetObject(key)
		if err != nil {
			continue
		}
		var msg ChatMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}
		messages = append(messages, msg)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"messages": messages,
	})
}

type sseCollector struct {
	buf     string
	content strings.Builder
}

func (c *sseCollector) feed(chunk []byte) {
	c.buf += string(chunk)
	for {
		idx := strings.Index(c.buf, "\n\n")
		if idx < 0 {
			return
		}
		block := c.buf[:idx]
		c.buf = c.buf[idx+2:]
		c.handle(block)
	}
}

func (c *sseCollector) flush() {
	if strings.TrimSpace(c.buf) != "" {
		c.handle(c.buf)
	}
	c.buf = ""
}

func (c *sseCollector) handle(block string) {
	event := "message"
	dataLines := make([]string, 0, 1)
	for _, line := range strings.Split(block, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if strings.HasPrefix(line, "event:") {
			event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		} else if strings.HasPrefix(line, "data:") {
			dataLines = append(dataLines, strings.TrimLeft(strings.TrimPrefix(line, "data:"), " "))
		}
	}
	if len(dataLines) == 0 || event != "token" {
		return
	}
	raw := strings.Join(dataLines, "\n")
	var parsed any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		c.content.WriteString(raw)
		return
	}
	c.content.WriteString(sseText(parsed))
}

func (c *sseCollector) text() string {
	return c.content.String()
}

func sseText(v any) string {
	switch value := v.(type) {
	case string:
		return value
	case map[string]any:
		for _, key := range []string{"text", "delta", "content"} {
			if s, ok := value[key].(string); ok {
				return s
			}
		}
	}
	return ""
}

func (h *Handler) chatSendMessage(w http.ResponseWriter, r *http.Request) {
	conversationID := r.PathValue("conversationId")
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
	rec, status, code, msg := h.loadConversation(conversationID)
	if status != 0 {
		writeError(w, status, code, msg)
		return
	}

	upstream, ok := h.beginSessionMessage(w, r, conversationID, req.Message, workspace)
	if !ok {
		return
	}
	now := h.now()
	userMessage := ChatMessage{
		ID:        h.nextID("msg", now),
		Role:      "user",
		Content:   req.Message,
		Workspace: workspace,
		CreatedAt: now.UTC().Format(time.RFC3339),
	}
	if err := h.saveChatMessage(conversationID, userMessage); err != nil {
		upstream.Body.Close()
		writeError(w, http.StatusInternalServerError, "internal_error", "保存消息失败: "+err.Error())
		return
	}
	if rec.Title == "" {
		rec.Title = deriveConversationTitle(req.Message)
	}
	rec.UpdatedAt = now.UTC().Format(time.RFC3339)
	if err := h.saveConversation(*rec); err != nil {
		upstream.Body.Close()
		writeError(w, http.StatusInternalServerError, "internal_error", "保存对话失败: "+err.Error())
		return
	}
	defer upstream.Body.Close()

	collector := &sseCollector{}
	streamUpstream(w, upstream, collector.feed)
	collector.flush()
	if content := collector.text(); content != "" {
		now = h.now()
		assistantMessage := ChatMessage{
			ID:        h.nextID("msg", now),
			Role:      "assistant",
			Content:   content,
			CreatedAt: now.UTC().Format(time.RFC3339),
		}
		if err := h.saveChatMessage(conversationID, assistantMessage); err != nil {
			log.Printf("qtcloud-work-provider: 保存助手消息失败: %v", err)
		}
		rec.UpdatedAt = now.UTC().Format(time.RFC3339)
		if err := h.saveConversation(*rec); err != nil {
			log.Printf("qtcloud-work-provider: 保存对话失败: %v", err)
		}
	}
}

func (h *Handler) chatGetWorkspaceChanges(w http.ResponseWriter, r *http.Request) {
	conversationID := r.PathValue("conversationId")
	workspace := strings.TrimSpace(r.URL.Query().Get("workspace"))
	if !validSlug(workspace) {
		writeError(w, http.StatusBadRequest, "invalid_request", "workspace 须为工作区名称")
		return
	}
	if _, status, code, msg := h.loadConversation(conversationID); status != 0 {
		writeError(w, status, code, msg)
		return
	}
	h.workspaceChangesFor(w, r, conversationID, workspace)
}

func (h *Handler) chatApplyWorkspaceChanges(w http.ResponseWriter, r *http.Request) {
	conversationID := r.PathValue("conversationId")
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
	if _, status, code, msg := h.loadConversation(conversationID); status != 0 {
		writeError(w, status, code, msg)
		return
	}
	h.applyWorkspaceChangesFor(w, r, conversationID, workspace)
}
