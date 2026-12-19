package workspace

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-work-provider/internal/auth"
	"github.com/quanttide/qtcloud-work-provider/internal/store"
)

const testToken = "test-work-token"

func newMux(t *testing.T) (*http.ServeMux, *store.FileStore) {
	t.Helper()
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	NewHandler(st, testAuth(t)).Register(mux)
	return mux, st
}

func do(mux *http.ServeMux, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Qtcloud-Work-Token", testToken)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func doRaw(mux *http.ServeMux, method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("X-Qtcloud-Work-Token", testToken)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestTokenRequired(t *testing.T) {
	mux, _ := newMux(t)
	req := httptest.NewRequest(http.MethodGet, "/workspaces", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("无令牌 = %d, want 401", rec.Code)
	}
	req = httptest.NewRequest(http.MethodGet, "/workspaces", nil)
	req.Header.Set("X-Qtcloud-Work-Token", "wrong")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("错误令牌 = %d, want 401", rec.Code)
	}
	req = httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("healthz = %d, want 200", rec.Code)
	}
}

func TestWorkspaceLifecycle(t *testing.T) {
	mux, st := newMux(t)

	rec := do(mux, http.MethodPost, "/workspaces",
		`{"name":"hermes","title":"hermes","description":"工作区说明"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("创建工作区 = %d %s", rec.Code, rec.Body.String())
	}
	var created Workspace
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("响应不是 Workspace: %v", err)
	}
	if created.ID == "" || created.CreatedAt == "" || created.UpdatedAt == "" {
		t.Fatalf("服务端字段缺失: %+v", created)
	}

	list := do(mux, http.MethodGet, "/workspaces", "")
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), `"hermes"`) {
		t.Fatalf("列表 = %d %s", list.Code, list.Body.String())
	}

	got := do(mux, http.MethodGet, "/workspaces/hermes", "")
	if got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `"title":"hermes"`) {
		t.Fatalf("读取 = %d %s", got.Code, got.Body.String())
	}

	patched := do(mux, http.MethodPatch, "/workspaces/hermes",
		`{"title":"精读","description":"每日精读"}`)
	if patched.Code != http.StatusOK || !strings.Contains(patched.Body.String(), `"title":"精读"`) {
		t.Fatalf("更新 = %d %s", patched.Code, patched.Body.String())
	}

	changedName := do(mux, http.MethodPatch, "/workspaces/hermes", `{"name":"other"}`)
	if changedName.Code != http.StatusBadRequest {
		t.Fatalf("改名 = %d", changedName.Code)
	}

	// metadata.json 只登记自己的工作区
	raw, err := st.GetObject("metadata.json")
	if err != nil {
		t.Fatalf("metadata: %v", err)
	}
	if !strings.Contains(string(raw), `"schema": "qtcloud.work/1"`) || !strings.Contains(string(raw), `"hermes"`) {
		t.Fatalf("metadata = %s", raw)
	}

	del := do(mux, http.MethodDelete, "/workspaces/hermes", "")
	if del.Code != http.StatusNoContent {
		t.Fatalf("删除 = %d %s", del.Code, del.Body.String())
	}
	if got := do(mux, http.MethodGet, "/workspaces/hermes", ""); got.Code != http.StatusNotFound {
		t.Fatalf("删除后读取 = %d", got.Code)
	}
}

func TestWorkspaceValidationAndConflict(t *testing.T) {
	mux, _ := newMux(t)

	if rec := do(mux, http.MethodPost, "/workspaces", `{"name":"Bad Name","title":"x"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("非法 name = %d", rec.Code)
	}
	if rec := do(mux, http.MethodPost, "/workspaces", `{"name":"ok","title":""}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("空 title = %d", rec.Code)
	}
	if rec := do(mux, http.MethodPost, "/workspaces", `{"name":"ok","title":"x"}`); rec.Code != http.StatusCreated {
		t.Fatalf("创建 = %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(mux, http.MethodPost, "/workspaces", `{"name":"ok","title":"y"}`); rec.Code != http.StatusConflict {
		t.Fatalf("重名 = %d", rec.Code)
	}
	if rec := do(mux, http.MethodGet, "/workspaces/none", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("不存在 = %d", rec.Code)
	}
}

func TestCategoriesAndArtifacts(t *testing.T) {
	mux, _ := newMux(t)
	if rec := do(mux, http.MethodPost, "/workspaces", `{"name":"hermes","title":"hermes"}`); rec.Code != http.StatusCreated {
		t.Fatalf("创建 = %d", rec.Code)
	}

	empty := do(mux, http.MethodGet, "/workspaces/hermes/categories/journal/artifacts", "")
	if empty.Code != http.StatusOK || strings.TrimSpace(empty.Body.String()) != `{"artifacts":[]}` {
		t.Fatalf("空产物 = %d %s", empty.Code, empty.Body.String())
	}

	put := doRaw(mux, http.MethodPut, "/workspaces/hermes/categories/journal/artifacts/a.md", "# Day 1\n", nil)
	if put.Code != http.StatusOK {
		t.Fatalf("写产物 = %d %s", put.Code, put.Body.String())
	}
	var art Artifact
	_ = json.Unmarshal(put.Body.Bytes(), &art)
	if art.Name != "a.md" || art.Size != 8 || art.ETag == "" {
		t.Fatalf("产物 = %+v", art)
	}

	// If-Match 错误回 409
	mismatch := doRaw(mux, http.MethodPut, "/workspaces/hermes/categories/journal/artifacts/a.md", "x",
		map[string]string{"If-Match": "00000000000000000000000000000000"})
	if mismatch.Code != http.StatusConflict {
		t.Fatalf("ETag 冲突 = %d %s", mismatch.Code, mismatch.Body.String())
	}
	// If-Match 正确可写
	updated := doRaw(mux, http.MethodPut, "/workspaces/hermes/categories/journal/artifacts/a.md", "# Day 2\n",
		map[string]string{"If-Match": art.ETag})
	if updated.Code != http.StatusOK {
		t.Fatalf("If-Match 写 = %d %s", updated.Code, updated.Body.String())
	}

	if rec := doRaw(mux, http.MethodPut, "/workspaces/hermes/categories/journal/artifacts/b.md", "B", nil); rec.Code != http.StatusOK {
		t.Fatalf("写第二个 = %d", rec.Code)
	}

	categories := do(mux, http.MethodGet, "/workspaces/hermes/categories", "")
	if categories.Code != http.StatusOK || !strings.Contains(categories.Body.String(), `"name":"journal"`) {
		t.Fatalf("类别 = %d %s", categories.Code, categories.Body.String())
	}

	listed := do(mux, http.MethodGet, "/workspaces/hermes/categories/journal/artifacts", "")
	if listed.Code != http.StatusOK || !strings.Contains(listed.Body.String(), `"a.md"`) || !strings.Contains(listed.Body.String(), `"b.md"`) {
		t.Fatalf("产物列表 = %d %s", listed.Code, listed.Body.String())
	}

	got := do(mux, http.MethodGet, "/workspaces/hermes/categories/journal/artifacts/a.md", "")
	if got.Code != http.StatusOK || got.Body.String() != "# Day 2\n" {
		t.Fatalf("读产物 = %d %q", got.Code, got.Body.String())
	}
	if got.Header().Get("ETag") == "" {
		t.Errorf("读产物缺少 ETag 头")
	}

	if del := do(mux, http.MethodDelete, "/workspaces/hermes/categories/journal/artifacts/a.md", ""); del.Code != http.StatusNoContent {
		t.Fatalf("删产物 = %d", del.Code)
	}
	if missing := do(mux, http.MethodGet, "/workspaces/hermes/categories/journal/artifacts/a.md", ""); missing.Code != http.StatusNotFound {
		t.Fatalf("删后读 = %d", missing.Code)
	}

	// 删除工作区会清掉产物
	if rec := do(mux, http.MethodDelete, "/workspaces/hermes", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("删工作区 = %d", rec.Code)
	}
	if rec := do(mux, http.MethodGet, "/workspaces/hermes/categories/journal/artifacts", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("删后列产物 = %d", rec.Code)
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
