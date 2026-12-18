package workspace

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-work-provider/internal/store"
)

func newMux(t *testing.T) (*http.ServeMux, *store.FileStore) {
	t.Helper()
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	mux := http.NewServeMux()
	NewHandler(st).Register(mux)
	return mux, st
}

func do(mux *http.ServeMux, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestWorkspaceLifecycle(t *testing.T) {
	mux, _ := newMux(t)

	rec := do(mux, http.MethodPost, "/workbenches/demo/workspaces",
		`{"name":"read","title":"阅读","description":"每日阅读"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("创建 = %d %s", rec.Code, rec.Body.String())
	}
	var created Workspace
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("响应不是 Workspace: %v", err)
	}
	if created.ID == "" || created.CreatedAt == "" || created.UpdatedAt == "" {
		t.Fatalf("服务端字段缺失: %+v", created)
	}

	list := do(mux, http.MethodGet, "/workbenches/demo/workspaces", "")
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), `"read"`) {
		t.Fatalf("列表 = %d %s", list.Code, list.Body.String())
	}

	got := do(mux, http.MethodGet, "/workbenches/demo/workspaces/read", "")
	if got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `"title":"阅读"`) {
		t.Fatalf("读取 = %d %s", got.Code, got.Body.String())
	}

	patched := do(mux, http.MethodPatch, "/workbenches/demo/workspaces/read",
		`{"title":"精读","description":"每日精读"}`)
	if patched.Code != http.StatusOK || !strings.Contains(patched.Body.String(), `"title":"精读"`) {
		t.Fatalf("更新 = %d %s", patched.Code, patched.Body.String())
	}

	changedName := do(mux, http.MethodPatch, "/workbenches/demo/workspaces/read", `{"name":"other"}`)
	if changedName.Code != http.StatusBadRequest {
		t.Fatalf("改名 = %d", changedName.Code)
	}
}

func TestWorkspaceValidationAndConflict(t *testing.T) {
	mux, _ := newMux(t)

	if rec := do(mux, http.MethodPost, "/workbenches/demo/workspaces", `{"name":"Bad Name","title":"x"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("非法 name = %d", rec.Code)
	}
	if rec := do(mux, http.MethodPost, "/workbenches/demo/workspaces", `{"name":"ok","title":""}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("空 title = %d", rec.Code)
	}
	if rec := do(mux, http.MethodPost, "/workbenches/demo/workspaces", `{"id":"self","name":"ok","title":"x"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("自带 id = %d", rec.Code)
	}
	if rec := do(mux, http.MethodPost, "/workbenches/demo/workspaces", `{"name":"ok","title":"x"}`); rec.Code != http.StatusCreated {
		t.Fatalf("创建 = %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(mux, http.MethodPost, "/workbenches/demo/workspaces", `{"name":"ok","title":"y"}`); rec.Code != http.StatusConflict {
		t.Fatalf("重名 = %d", rec.Code)
	}
	if rec := do(mux, http.MethodGet, "/workbenches/demo/workspaces/none", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("不存在 = %d", rec.Code)
	}
}

func TestListSubresources(t *testing.T) {
	mux, st := newMux(t)

	if rec := do(mux, http.MethodPost, "/workbenches/demo/workspaces", `{"name":"read","title":"阅读"}`); rec.Code != http.StatusCreated {
		t.Fatalf("创建 = %d %s", rec.Code, rec.Body.String())
	}

	empty := do(mux, http.MethodGet, "/workbenches/demo/workspaces/read/artifacts", "")
	if empty.Code != http.StatusOK || strings.TrimSpace(empty.Body.String()) != `{"artifacts":[]}` {
		t.Fatalf("空列表 = %d %s", empty.Code, empty.Body.String())
	}

	key := "workbenches/demo/workspaces/read/artifacts/report.json"
	if err := st.Put(key, []byte(`{"name":"report"}`)); err != nil {
		t.Fatalf("Put: %v", err)
	}
	listed := do(mux, http.MethodGet, "/workbenches/demo/workspaces/read/artifacts", "")
	if listed.Code != http.StatusOK || !strings.Contains(listed.Body.String(), `"name":"report"`) {
		t.Fatalf("列表 = %d %s", listed.Code, listed.Body.String())
	}

	paged := do(mux, http.MethodGet, "/workbenches/demo/workspaces/read/artifacts?limit=1", "")
	if paged.Code != http.StatusOK {
		t.Fatalf("分页 = %d %s", paged.Code, paged.Body.String())
	}
	missing := do(mux, http.MethodGet, "/workbenches/demo/workspaces/none/artifacts", "")
	if missing.Code != http.StatusNotFound {
		t.Fatalf("工作区不存在 = %d", missing.Code)
	}
}
