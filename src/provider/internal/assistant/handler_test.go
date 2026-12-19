package assistant

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/quanttide/qtcloud-work-provider/internal/auth"
	"github.com/quanttide/qtcloud-work-provider/internal/pi"
	"github.com/quanttide/qtcloud-work-provider/internal/store"
	"github.com/quanttide/qtcloud-work-provider/internal/workspace"
)

const testToken = "test-work-token"

type piState struct {
	mu       sync.Mutex
	agents   map[string]map[string]string
	messages []string
	nextID   int
}

func newAssistantEnv(t *testing.T) (*http.ServeMux, *store.FileStore, *piState) {
	t.Helper()
	mux, st, state, _ := newAssistantEnvWithHandler(t)
	return mux, st, state
}

func newAssistantEnvWithHandler(t *testing.T) (*http.ServeMux, *store.FileStore, *piState, *Handler) {
	t.Helper()
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	state := &piState{agents: map[string]map[string]string{}, nextID: 1}
	piServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		state.mu.Lock()
		defer state.mu.Unlock()
		path := r.URL.Path
		switch {
		case path == "/agents" && r.Method == http.MethodPost:
			id := fmt.Sprintf("sbx-%d", state.nextID)
			state.nextID++
			state.agents[id] = map[string]string{}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": id})
		case strings.HasSuffix(path, "/messages") && r.Method == http.MethodPost:
			id := strings.TrimSuffix(strings.TrimPrefix(path, "/agents/"), "/messages")
			if _, ok := state.agents[id]; !ok {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			var body struct {
				Message string `json:"message"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			state.messages = append(state.messages, body.Message)
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("event: token\ndata: {\"text\":\"ok\"}\n\nevent: done\ndata: {}\n\n"))
		case strings.HasSuffix(path, "/files/list") && r.Method == http.MethodGet:
			id := strings.TrimSuffix(strings.TrimPrefix(path, "/agents/"), "/files/list")
			files, ok := state.agents[id]
			if !ok {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			prefix := r.URL.Query().Get("prefix")
			names := make([]string, 0, len(files))
			for name := range files {
				if prefix == "" || strings.HasPrefix(name, prefix) {
					names = append(names, name)
				}
			}
			sort.Strings(names)
			_ = json.NewEncoder(w).Encode(map[string]any{"files": names})
		case strings.HasSuffix(path, "/files"):
			id := strings.TrimSuffix(strings.TrimPrefix(path, "/agents/"), "/files")
			files, ok := state.agents[id]
			if !ok {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			filePath := r.URL.Query().Get("path")
			switch r.Method {
			case http.MethodPut:
				var body struct {
					Path    string `json:"path"`
					Content string `json:"content"`
				}
				_ = json.NewDecoder(r.Body).Decode(&body)
				files[body.Path] = body.Content
				w.WriteHeader(http.StatusNoContent)
			case http.MethodGet:
				content, ok := files[filePath]
				if !ok {
					http.Error(w, "not found", http.StatusNotFound)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]string{"path": filePath, "content": content})
			case http.MethodDelete:
				delete(files, filePath)
				w.WriteHeader(http.StatusNoContent)
			}
		case strings.HasPrefix(path, "/agents/") && r.Method == http.MethodDelete:
			id := strings.TrimPrefix(path, "/agents/")
			if _, ok := state.agents[id]; !ok {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			delete(state.agents, id)
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(piServer.Close)

	mux := http.NewServeMux()
	workspace.NewHandler(st, testAuth(t)).Register(mux)
	h := NewHandler(st, pi.NewClient(pi.Config{BaseURL: piServer.URL}), testAuth(t))
	h.Register(mux)
	h.RegisterChat(mux)
	return mux, st, state, h
}

func do(mux *http.ServeMux, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Qtcloud-Work-Token", testToken)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func assertStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, want, rec.Body.String())
	}
}

func TestAssistantTokenRequired(t *testing.T) {
	mux, _, _ := newAssistantEnv(t)
	req := httptest.NewRequest(http.MethodPost, "/assistant/sessions/s1/messages", strings.NewReader(`{"message":"hi"}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	assertStatus(t, rec, http.StatusUnauthorized)

	req = httptest.NewRequest(http.MethodPost, "/assistant/sessions/s1/messages", strings.NewReader(`{"message":"hi"}`))
	req.Header.Set("X-Qtcloud-Work-Token", "wrong")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	assertStatus(t, rec, http.StatusUnauthorized)
}

func TestAssistantWorkspaceFlow(t *testing.T) {
	mux, st, state := newAssistantEnv(t)

	assertStatus(t, do(mux, http.MethodPost, "/workspaces", `{"name":"daily","title":"日常整理","description":"每天的工作区"}`), http.StatusCreated)
	assertStatus(t, do(mux, http.MethodPut, "/workspaces/daily/categories/journal/artifacts/report.md", "# 报告\n\n原文"), http.StatusOK)

	msgRec := do(mux, http.MethodPost, "/assistant/sessions/sess-1/messages", `{"message":"总结一下","workspace":"daily"}`)
	assertStatus(t, msgRec, http.StatusOK)
	if !strings.Contains(msgRec.Body.String(), "event: token") {
		t.Fatalf("SSE 响应异常: %s", msgRec.Body.String())
	}
	state.mu.Lock()
	if len(state.messages) != 1 {
		state.mu.Unlock()
		t.Fatalf("messages = %#v", state.messages)
	}
	got := state.messages[0]
	state.mu.Unlock()
	for _, want := range []string{"[工作区资料]", "日常整理", "daily", "workspaces/daily/categories/journal/artifacts/report.md", "总结一下"} {
		if !strings.Contains(got, want) {
			t.Errorf("注入消息缺少 %q: %s", want, got)
		}
	}
	if strings.Contains(got, "# 报告") {
		t.Fatalf("注入消息不应包含产物正文: %s", got)
	}

	// 产物已同步到 Agent 沙箱
	state.mu.Lock()
	if v := state.agents["sbx-1"]["workspaces/daily/categories/journal/artifacts/report.md"]; v != "# 报告\n\n原文" {
		state.mu.Unlock()
		t.Fatalf("同步到沙箱的 report.md = %q", v)
	}
	state.agents["sbx-1"]["workspaces/daily/categories/journal/artifacts/report.md"] = "改过的内容"
	state.agents["sbx-1"]["workspaces/daily/categories/journal/artifacts/new.md"] = "新增内容"
	state.mu.Unlock()

	changesRec := do(mux, http.MethodGet, "/assistant/sessions/sess-1/workspace/changes?workspace=daily", "")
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

	applyRec := do(mux, http.MethodPost, "/assistant/sessions/sess-1/workspace/apply", `{"workspace":"daily"}`)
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

	// 写回后无剩余变更
	afterRec := do(mux, http.MethodGet, "/assistant/sessions/sess-1/workspace/changes?workspace=daily", "")
	var afterResp struct {
		Changes []WorkspaceChange `json:"changes"`
	}
	_ = json.Unmarshal(afterRec.Body.Bytes(), &afterResp)
	if len(afterResp.Changes) != 0 {
		t.Fatalf("apply 后仍有变更 = %+v", afterResp.Changes)
	}

	// 删除会话：释放 Agent 并清理会话状态；重复删除幂等
	assertStatus(t, do(mux, http.MethodDelete, "/assistant/sessions/sess-1", ""), http.StatusNoContent)
	state.mu.Lock()
	_, agentExists := state.agents["sbx-1"]
	state.mu.Unlock()
	if agentExists {
		t.Fatal("DELETE session 未释放上游 Agent")
	}
	if _, err := st.GetObject(sessionKey("sess-1")); err == nil {
		t.Fatal("DELETE session 未清理会话对象")
	}
	assertStatus(t, do(mux, http.MethodDelete, "/assistant/sessions/sess-1", ""), http.StatusNoContent)
}

func TestAssistantPlainMessageAndRecreateAgent(t *testing.T) {
	mux, _, state := newAssistantEnv(t)

	msgRec := do(mux, http.MethodPost, "/assistant/sessions/sess-plain/messages", `{"message":"你好"}`)
	assertStatus(t, msgRec, http.StatusOK)
	state.mu.Lock()
	if len(state.messages) != 1 || state.messages[0] != "你好" {
		state.mu.Unlock()
		t.Fatalf("messages = %#v", state.messages)
	}
	delete(state.agents, "sbx-1")
	state.mu.Unlock()

	// Agent 过期后重建并重试一次
	msgRec = do(mux, http.MethodPost, "/assistant/sessions/sess-plain/messages", `{"message":"重试"}`)
	assertStatus(t, msgRec, http.StatusOK)
	state.mu.Lock()
	_, ok := state.agents["sbx-2"]
	messages := append([]string(nil), state.messages...)
	state.mu.Unlock()
	if !ok {
		t.Fatal("Agent 过期后未重建")
	}
	if len(messages) != 2 || messages[1] != "重试" {
		t.Fatalf("messages after recreate = %#v", messages)
	}

	// 同会话再次带 workspace 时继续使用现有 Agent 并注入清单
	assertStatus(t, do(mux, http.MethodPost, "/workspaces", `{"name":"daily","title":"日常整理"}`), http.StatusCreated)
	msgRec = do(mux, http.MethodPost, "/assistant/sessions/sess-plain/messages", `{"message":"再看工作区","workspace":"daily"}`)
	assertStatus(t, msgRec, http.StatusOK)
	state.mu.Lock()
	last := state.messages[len(state.messages)-1]
	state.mu.Unlock()
	if !strings.Contains(last, "[工作区资料]") || !strings.Contains(last, "再看工作区") {
		t.Fatalf("后续消息未注入工作区资料: %q", last)
	}
}

func TestAssistantValidation(t *testing.T) {
	mux, _, _ := newAssistantEnv(t)
	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/bad/session/messages", `{}`), http.StatusNotFound)
	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/s1/messages", `{"message":""}`), http.StatusBadRequest)
	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/s1/messages", `{"message":"x","workspace":"bad/name"}`), http.StatusBadRequest)
	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/s1/messages", `{"message":"x","workspace":"missing"}`), http.StatusNotFound)
	assertStatus(t, do(mux, http.MethodGet, "/assistant/sessions/s1/workspace/changes", ""), http.StatusBadRequest)
	assertStatus(t, do(mux, http.MethodGet, "/assistant/sessions/s1/workspace/changes?workspace=daily", ""), http.StatusNotFound)
	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/s1/workspace/apply", `{"workspace":""}`), http.StatusBadRequest)
}

func TestAssistantWorkspaceAgentExpired(t *testing.T) {
	mux, st, state := newAssistantEnv(t)

	assertStatus(t, do(mux, http.MethodPost, "/workspaces", `{"name":"daily","title":"日常整理"}`), http.StatusCreated)
	assertStatus(t, do(mux, http.MethodPut, "/workspaces/daily/categories/journal/artifacts/report.md", "# 报告"), http.StatusOK)
	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/sess-expired/messages", `{"message":"整理","workspace":"daily"}`), http.StatusOK)

	readAgentID := func() string {
		t.Helper()
		raw, err := st.GetObject(sessionKey("sess-expired"))
		if err != nil {
			t.Fatalf("读取会话对象失败: %v", err)
		}
		var rec sessionRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			t.Fatalf("解析会话对象失败: %v", err)
		}
		return rec.AgentID
	}

	state.mu.Lock()
	delete(state.agents, "sbx-1")
	state.mu.Unlock()

	changesRec := do(mux, http.MethodGet, "/assistant/sessions/sess-expired/workspace/changes?workspace=daily", "")
	assertStatus(t, changesRec, http.StatusNotFound)
	if !strings.Contains(changesRec.Body.String(), `"not_found"`) {
		t.Fatalf("changes 404 响应异常: %s", changesRec.Body.String())
	}
	if got := readAgentID(); got != "" {
		t.Fatalf("Agent 过期后会话仍保留 agentId=%q", got)
	}

	// 重新发消息会创建新的 Agent
	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/sess-expired/messages", `{"message":"重新开始","workspace":"daily"}`), http.StatusOK)
	if got := readAgentID(); got != "sbx-2" {
		t.Fatalf("重建后的 agentId = %q, want sbx-2", got)
	}

	state.mu.Lock()
	delete(state.agents, "sbx-2")
	state.mu.Unlock()

	applyRec := do(mux, http.MethodPost, "/assistant/sessions/sess-expired/workspace/apply", `{"workspace":"daily"}`)
	assertStatus(t, applyRec, http.StatusNotFound)
	if !strings.Contains(applyRec.Body.String(), `"not_found"`) {
		t.Fatalf("apply 404 响应异常: %s", applyRec.Body.String())
	}
	if got := readAgentID(); got != "" {
		t.Fatalf("apply 遇到 Agent 过期后仍保留 agentId=%q", got)
	}
}

func testAuth(t *testing.T) *auth.Authenticator {
	t.Helper()
	a, err := auth.New(auth.Config{LegacyToken: testToken})
	if err != nil {
		t.Fatal(err)
	}
	return a
}
