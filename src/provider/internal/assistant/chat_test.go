package assistant

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-work-provider/internal/store"
)

func newChatEnv(t *testing.T) (*http.ServeMux, *store.FileStore, *piState, *Handler) {
	t.Helper()
	mux, st, state, h := newAssistantEnvWithHandler(t)
	var mu sync.Mutex
	current := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	h.now = func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		current = current.Add(time.Second)
		return current
	}
	return mux, st, state, h
}

func assertChatError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, status, rec.Body.String())
	}
	var payload struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("error 响应不是合法 JSON: %v, body=%s", err, rec.Body.String())
	}
	if payload.Error.Code != code {
		t.Fatalf("error.code = %q, want %q, body=%s", payload.Error.Code, code, rec.Body.String())
	}
}

func createChatConversation(t *testing.T, mux *http.ServeMux, body string) Conversation {
	t.Helper()
	rec := do(mux, http.MethodPost, "/chat", body)
	assertStatus(t, rec, http.StatusCreated)
	var conv Conversation
	if err := json.Unmarshal(rec.Body.Bytes(), &conv); err != nil {
		t.Fatalf("解析对话对象失败: %v, body=%s", err, rec.Body.String())
	}
	if conv.ID == "" {
		t.Fatalf("对话缺少 id: %s", rec.Body.String())
	}
	return conv
}

func TestChatConversationLifecycle(t *testing.T) {
	mux, st, state, _ := newChatEnv(t)

	// 缺令牌与错令牌都回 401
	req := httptest.NewRequest(http.MethodPost, "/chat", strings.NewReader(`{"title":"x"}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	assertStatus(t, rec, http.StatusUnauthorized)
	req = httptest.NewRequest(http.MethodGet, "/chat", nil)
	req.Header.Set("X-Qtcloud-Work-Token", "wrong")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	assertStatus(t, rec, http.StatusUnauthorized)

	// 标题上限与非法请求体
	assertChatError(t, do(mux, http.MethodPost, "/chat", `{"title":"`+strings.Repeat("a", 201)+`"}`), http.StatusBadRequest, "invalid_request")
	assertChatError(t, do(mux, http.MethodPost, "/chat", `{`), http.StatusBadRequest, "invalid_request")

	first := createChatConversation(t, mux, `{"title":"整理资料"}`)
	if first.Title != "整理资料" || first.CreatedAt == "" || first.UpdatedAt == "" || !strings.HasPrefix(first.ID, "cv-") {
		t.Fatalf("created = %+v", first)
	}
	if strings.Contains(do(mux, http.MethodGet, "/chat/"+first.ID, "").Body.String(), "agentId") {
		t.Fatal("对话对象不应暴露 agentId")
	}
	var raw map[string]any
	_ = json.Unmarshal(do(mux, http.MethodGet, "/chat/"+first.ID, "").Body.Bytes(), &raw)
	if len(raw) != 4 {
		t.Fatalf("对话响应字段数 = %d, body=%v", len(raw), raw)
	}

	second := createChatConversation(t, mux, "")
	if second.Title != "" {
		t.Fatalf("空请求体创建的标题 = %q, want 空", second.Title)
	}

	// 列表按 updatedAt 倒序
	listRec := do(mux, http.MethodGet, "/chat", "")
	assertStatus(t, listRec, http.StatusOK)
	var listed struct {
		Conversations []Conversation `json:"conversations"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listed); err != nil {
		t.Fatalf("解析对话列表失败: %v", err)
	}
	if len(listed.Conversations) != 2 || listed.Conversations[0].ID != second.ID || listed.Conversations[1].ID != first.ID {
		t.Fatalf("对话列表 = %+v", listed.Conversations)
	}

	// 获取对话与不存在 / 非法标识
	getRec := do(mux, http.MethodGet, "/chat/"+first.ID, "")
	assertStatus(t, getRec, http.StatusOK)
	var got Conversation
	_ = json.Unmarshal(getRec.Body.Bytes(), &got)
	if got.ID != first.ID || got.Title != "整理资料" {
		t.Fatalf("get = %+v", got)
	}
	assertChatError(t, do(mux, http.MethodGet, "/chat/missing", ""), http.StatusNotFound, "not_found")
	assertChatError(t, do(mux, http.MethodGet, "/chat/bad.id", ""), http.StatusBadRequest, "invalid_request")
	assertChatError(t, do(mux, http.MethodPost, "/chat/missing/messages", `{"message":"x"}`), http.StatusNotFound, "not_found")
	assertChatError(t, do(mux, http.MethodGet, "/chat/missing/messages", ""), http.StatusNotFound, "not_found")

	// 发消息（不带 workspace）：SSE 透传并落用户与助手消息
	msgRec := do(mux, http.MethodPost, "/chat/"+first.ID+"/messages", `{"message":"你好"}`)
	assertStatus(t, msgRec, http.StatusOK)
	if !strings.Contains(msgRec.Body.String(), "event: token") || !strings.Contains(msgRec.Body.String(), `{"text":"ok"}`) {
		t.Fatalf("SSE 响应异常: %s", msgRec.Body.String())
	}
	state.mu.Lock()
	if len(state.messages) != 1 || state.messages[0] != "你好" {
		state.mu.Unlock()
		t.Fatalf("pi messages = %#v", state.messages)
	}
	state.mu.Unlock()

	histRec := do(mux, http.MethodGet, "/chat/"+first.ID+"/messages", "")
	assertStatus(t, histRec, http.StatusOK)
	var history struct {
		Messages []ChatMessage `json:"messages"`
	}
	_ = json.Unmarshal(histRec.Body.Bytes(), &history)
	if len(history.Messages) != 2 {
		t.Fatalf("history = %+v", history.Messages)
	}
	if history.Messages[0].Role != "user" || history.Messages[0].Content != "你好" || history.Messages[0].Workspace != "" {
		t.Fatalf("user message = %+v", history.Messages[0])
	}
	if history.Messages[1].Role != "assistant" || history.Messages[1].Content != "ok" || history.Messages[1].Workspace != "" {
		t.Fatalf("assistant message = %+v", history.Messages[1])
	}
	if !strings.HasPrefix(history.Messages[0].ID, "msg-") || !strings.HasPrefix(history.Messages[1].ID, "msg-") {
		t.Fatalf("message ids = %q, %q", history.Messages[0].ID, history.Messages[1].ID)
	}

	// 已指定的标题保持不变、更新 updatedAt，列表里该对话升到最前
	afterMsg := do(mux, http.MethodGet, "/chat/"+first.ID, "")
	var updated Conversation
	_ = json.Unmarshal(afterMsg.Body.Bytes(), &updated)
	if updated.Title != "整理资料" || updated.UpdatedAt == updated.CreatedAt {
		t.Fatalf("updated conversation = %+v", updated)
	}
	listRec = do(mux, http.MethodGet, "/chat", "")
	_ = json.Unmarshal(listRec.Body.Bytes(), &listed)
	if len(listed.Conversations) != 2 || listed.Conversations[0].ID != first.ID {
		t.Fatalf("updated list = %+v", listed.Conversations)
	}

	// 落桶：对话、消息与 assistant 会话状态
	msgsListing, err := st.ListObjects(chatConversationMessagesPrefix(first.ID), "")
	if err != nil {
		t.Fatalf("ListObjects messages: %v", err)
	}
	if len(msgsListing.Objects) != 2 {
		t.Fatalf("落桶消息对象数 = %d", len(msgsListing.Objects))
	}
	for _, obj := range msgsListing.Objects {
		if !strings.HasSuffix(obj.Key, ".json") || !strings.Contains(obj.Key, "/messages/msg-") {
			t.Fatalf("消息对象键异常: %s", obj.Key)
		}
	}
	rawSession, err := st.GetObject(sessionKey(first.ID))
	if err != nil {
		t.Fatalf("读取会话对象失败: %v", err)
	}
	var session sessionRecord
	_ = json.Unmarshal(rawSession, &session)
	if session.SessionID != first.ID || session.AgentID != "sbx-1" {
		t.Fatalf("session = %+v", session)
	}

	// 带 workspace：同步产物到沙箱、注入资料清单
	assertStatus(t, do(mux, http.MethodPost, "/workspaces", `{"name":"daily","title":"日常整理","description":"每天的工作区"}`), http.StatusCreated)
	assertStatus(t, do(mux, http.MethodPut, "/workspaces/daily/categories/journal/artifacts/report.md", "# 报告\n\n原文"), http.StatusOK)
	wsRec := do(mux, http.MethodPost, "/chat/"+first.ID+"/messages", `{"message":"总结一下","workspace":"daily"}`)
	assertStatus(t, wsRec, http.StatusOK)
	if !strings.Contains(wsRec.Body.String(), "event: token") {
		t.Fatalf("带 workspace 的 SSE 异常: %s", wsRec.Body.String())
	}
	state.mu.Lock()
	if len(state.messages) != 2 {
		state.mu.Unlock()
		t.Fatalf("pi messages = %#v", state.messages)
	}
	injected := state.messages[1]
	synced := state.agents["sbx-1"]["workspaces/daily/categories/journal/artifacts/report.md"]
	state.mu.Unlock()
	for _, want := range []string{"[工作区资料]", "日常整理", "daily", "workspaces/daily/categories/journal/artifacts/report.md", "总结一下"} {
		if !strings.Contains(injected, want) {
			t.Errorf("注入消息缺少 %q: %s", want, injected)
		}
	}
	if strings.Contains(injected, "# 报告") {
		t.Fatalf("注入消息不应包含产物正文: %s", injected)
	}
	if synced != "# 报告\n\n原文" {
		t.Fatalf("沙箱中的 report.md = %q", synced)
	}

	histRec = do(mux, http.MethodGet, "/chat/"+first.ID+"/messages", "")
	_ = json.Unmarshal(histRec.Body.Bytes(), &history)
	if len(history.Messages) != 4 {
		t.Fatalf("history after workspace = %+v", history.Messages)
	}
	if history.Messages[2].Role != "user" || history.Messages[2].Content != "总结一下" || history.Messages[2].Workspace != "daily" {
		t.Fatalf("workspace user message = %+v", history.Messages[2])
	}
	if history.Messages[3].Role != "assistant" || history.Messages[3].Content != "ok" || history.Messages[3].Workspace != "" {
		t.Fatalf("workspace assistant message = %+v", history.Messages[3])
	}

	// 删除对话：释放 Agent、删消息与会话、回 204；重复删除 404
	assertStatus(t, do(mux, http.MethodDelete, "/chat/"+first.ID, ""), http.StatusNoContent)
	state.mu.Lock()
	_, agentExists := state.agents["sbx-1"]
	state.mu.Unlock()
	if agentExists {
		t.Fatal("DELETE /chat 未释放上游 Agent")
	}
	if _, err := st.GetObject(chatConversationKey(first.ID)); err == nil {
		t.Fatal("DELETE /chat 未删除对话对象")
	}
	if _, err := st.GetObject(sessionKey(first.ID)); err == nil {
		t.Fatal("DELETE /chat 未删除 assistant 会话对象")
	}
	msgsListing, err = st.ListObjects(chatConversationMessagesPrefix(first.ID), "")
	if err != nil {
		t.Fatalf("ListObjects messages after delete: %v", err)
	}
	if len(msgsListing.Objects) != 0 {
		t.Fatalf("DELETE /chat 未清空消息: %+v", msgsListing.Objects)
	}
	assertChatError(t, do(mux, http.MethodGet, "/chat/"+first.ID, ""), http.StatusNotFound, "not_found")
	assertChatError(t, do(mux, http.MethodGet, "/chat/"+first.ID+"/messages", ""), http.StatusNotFound, "not_found")
	assertChatError(t, do(mux, http.MethodDelete, "/chat/"+first.ID, ""), http.StatusNotFound, "not_found")

	listRec = do(mux, http.MethodGet, "/chat", "")
	_ = json.Unmarshal(listRec.Body.Bytes(), &listed)
	if len(listed.Conversations) != 1 || listed.Conversations[0].ID != second.ID {
		t.Fatalf("删除后列表 = %+v", listed.Conversations)
	}
}

func TestChatDerivedTitle(t *testing.T) {
	mux, _, _, _ := newChatEnv(t)

	conv := createChatConversation(t, mux, "")
	assertStatus(t, do(mux, http.MethodPost, "/chat/"+conv.ID+"/messages", `{"message":"  你好\n  世界  "}`), http.StatusOK)
	getRec := do(mux, http.MethodGet, "/chat/"+conv.ID, "")
	var got Conversation
	_ = json.Unmarshal(getRec.Body.Bytes(), &got)
	if got.Title != "你好 世界" {
		t.Fatalf("derived title = %q, want %q", got.Title, "你好 世界")
	}

	long := createChatConversation(t, mux, "")
	longMessage := strings.Repeat("长", 45)
	assertStatus(t, do(mux, http.MethodPost, "/chat/"+long.ID+"/messages", `{"message":"`+longMessage+`"}`), http.StatusOK)
	getRec = do(mux, http.MethodGet, "/chat/"+long.ID, "")
	_ = json.Unmarshal(getRec.Body.Bytes(), &got)
	if got.Title != strings.Repeat("长", 40)+"…" {
		t.Fatalf("truncated title = %q", got.Title)
	}
}

func TestChatAgentExpiredRebuild(t *testing.T) {
	mux, st, state, _ := newChatEnv(t)
	conv := createChatConversation(t, mux, `{"title":"重试"}`)

	assertStatus(t, do(mux, http.MethodPost, "/chat/"+conv.ID+"/messages", `{"message":"第一句"}`), http.StatusOK)
	state.mu.Lock()
	delete(state.agents, "sbx-1")
	state.mu.Unlock()

	msgRec := do(mux, http.MethodPost, "/chat/"+conv.ID+"/messages", `{"message":"重试"}`)
	assertStatus(t, msgRec, http.StatusOK)
	if !strings.Contains(msgRec.Body.String(), "event: token") {
		t.Fatalf("重建后的 SSE 异常: %s", msgRec.Body.String())
	}
	state.mu.Lock()
	_, recreated := state.agents["sbx-2"]
	messages := append([]string(nil), state.messages...)
	state.mu.Unlock()
	if !recreated {
		t.Fatal("Agent 过期后未重建")
	}
	if len(messages) != 2 || messages[1] != "重试" {
		t.Fatalf("pi messages = %#v", messages)
	}

	rawSession, err := st.GetObject(sessionKey(conv.ID))
	if err != nil {
		t.Fatalf("读取会话对象失败: %v", err)
	}
	var session sessionRecord
	_ = json.Unmarshal(rawSession, &session)
	if session.AgentID != "sbx-2" {
		t.Fatalf("重建后的 agentId = %q, want sbx-2", session.AgentID)
	}

	histRec := do(mux, http.MethodGet, "/chat/"+conv.ID+"/messages", "")
	assertStatus(t, histRec, http.StatusOK)
	var history struct {
		Messages []ChatMessage `json:"messages"`
	}
	_ = json.Unmarshal(histRec.Body.Bytes(), &history)
	if len(history.Messages) != 4 {
		t.Fatalf("history = %+v", history.Messages)
	}
	if history.Messages[0].Content != "第一句" || history.Messages[1].Role != "assistant" || history.Messages[2].Content != "重试" || history.Messages[3].Content != "ok" {
		t.Fatalf("history content = %+v", history.Messages)
	}
}

func TestChatWorkspaceChangesAndApply(t *testing.T) {
	mux, st, state, _ := newChatEnv(t)
	conv := createChatConversation(t, mux, `{"title":"工作区"}`)
	assertStatus(t, do(mux, http.MethodPost, "/workspaces", `{"name":"daily","title":"日常整理"}`), http.StatusCreated)
	assertStatus(t, do(mux, http.MethodPut, "/workspaces/daily/categories/journal/artifacts/report.md", "# 报告"), http.StatusOK)
	assertStatus(t, do(mux, http.MethodPost, "/chat/"+conv.ID+"/messages", `{"message":"整理","workspace":"daily"}`), http.StatusOK)

	assertChatError(t, do(mux, http.MethodGet, "/chat/"+conv.ID+"/workspace/changes", ""), http.StatusBadRequest, "invalid_request")
	assertChatError(t, do(mux, http.MethodGet, "/chat/"+conv.ID+"/workspace/changes?workspace=missing", ""), http.StatusNotFound, "not_found")
	assertChatError(t, do(mux, http.MethodPost, "/chat/"+conv.ID+"/workspace/apply", `{"workspace":""}`), http.StatusBadRequest, "invalid_request")
	assertChatError(t, do(mux, http.MethodPost, "/chat/"+conv.ID+"/workspace/apply", `{`), http.StatusBadRequest, "invalid_request")
	assertChatError(t, do(mux, http.MethodGet, "/chat/missing/workspace/changes?workspace=daily", ""), http.StatusNotFound, "not_found")
	assertChatError(t, do(mux, http.MethodPost, "/chat/missing/workspace/apply", `{"workspace":"daily"}`), http.StatusNotFound, "not_found")

	state.mu.Lock()
	state.agents["sbx-1"]["workspaces/daily/categories/journal/artifacts/report.md"] = "改过的内容"
	state.agents["sbx-1"]["workspaces/daily/categories/journal/artifacts/new.md"] = "新增内容"
	state.mu.Unlock()

	changesRec := do(mux, http.MethodGet, "/chat/"+conv.ID+"/workspace/changes?workspace=daily", "")
	assertStatus(t, changesRec, http.StatusOK)
	var changesResp struct {
		Workspace string            `json:"workspace"`
		Changes   []WorkspaceChange `json:"changes"`
	}
	_ = json.Unmarshal(changesRec.Body.Bytes(), &changesResp)
	if changesResp.Workspace != "daily" || len(changesResp.Changes) != 2 {
		t.Fatalf("changes = %+v", changesResp)
	}
	actions := map[string]string{}
	for _, change := range changesResp.Changes {
		actions[change.Resource] = change.Action
	}
	if actions["report.md"] != "update" || actions["new.md"] != "create" {
		t.Fatalf("actions = %#v", actions)
	}

	applyRec := do(mux, http.MethodPost, "/chat/"+conv.ID+"/workspace/apply", `{"workspace":"daily"}`)
	assertStatus(t, applyRec, http.StatusOK)
	if !strings.Contains(applyRec.Body.String(), `"applied":2`) {
		t.Fatalf("apply 响应 = %s", applyRec.Body.String())
	}
	reportRec := do(mux, http.MethodGet, "/workspaces/daily/categories/journal/artifacts/report.md", "")
	if reportRec.Code != http.StatusOK || reportRec.Body.String() != "改过的内容" {
		t.Fatalf("report.md after apply = %d %q", reportRec.Code, reportRec.Body.String())
	}
	newRec := do(mux, http.MethodGet, "/workspaces/daily/categories/journal/artifacts/new.md", "")
	if newRec.Code != http.StatusOK || newRec.Body.String() != "新增内容" {
		t.Fatalf("new.md after apply = %d %q", newRec.Code, newRec.Body.String())
	}
	afterRec := do(mux, http.MethodGet, "/chat/"+conv.ID+"/workspace/changes?workspace=daily", "")
	_ = json.Unmarshal(afterRec.Body.Bytes(), &changesResp)
	if len(changesResp.Changes) != 0 {
		t.Fatalf("apply 后仍有变更 = %+v", changesResp.Changes)
	}

	// Agent 过期：workspace/changes 回 404 并清理会话里的 Agent 标识
	state.mu.Lock()
	delete(state.agents, "sbx-1")
	state.mu.Unlock()
	expiredRec := do(mux, http.MethodGet, "/chat/"+conv.ID+"/workspace/changes?workspace=daily", "")
	assertChatError(t, expiredRec, http.StatusNotFound, "not_found")
	rawSession, err := st.GetObject(sessionKey(conv.ID))
	if err != nil {
		t.Fatalf("读取会话对象失败: %v", err)
	}
	var session sessionRecord
	_ = json.Unmarshal(rawSession, &session)
	if session.AgentID != "" {
		t.Fatalf("Agent 过期后会话仍保留 agentId=%q", session.AgentID)
	}
}
