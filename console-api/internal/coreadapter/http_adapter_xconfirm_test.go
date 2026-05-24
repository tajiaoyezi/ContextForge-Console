// Package coreadapter_test — X-Confirm header 注入校验
//
// ContextForge v0.7 起 W4 PATCH workspace config / M4 deprecate / M5 soft-delete
// 必须带 X-Confirm: yes header，否则返 412 PRECONDITION_FAILED。
// 详见 docs/integration/contextforge-http-checklist.md §1.8。
package coreadapter_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// recorder 记录每个 path 收到的 X-Confirm header
type recorder struct {
	mu    sync.Mutex
	xconf map[string]string // path → X-Confirm value (空字符串 = 未带)
}

func (r *recorder) record(path, value string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.xconf[path] = value
}

func (r *recorder) get(path string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.xconf[path]
	return v, ok
}

// newRecordingServer 起一个 httptest server 记录每个请求的 X-Confirm header
// 并返 200 + 空 JSON 让 HTTPAdapter 不报错
func newRecordingServer(rec *recorder) *httptest.Server {
	mux := http.NewServeMux()
	emptyOK := func(w http.ResponseWriter, r *http.Request) {
		rec.record(r.URL.Path, r.Header.Get("X-Confirm"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		// 对 GET/PATCH 返一个最小合法对象给 decode
		if r.Method == http.MethodGet || r.Method == http.MethodPatch || r.Method == http.MethodPost {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"workspace_id": "ws-1", "id": "ws-1", "name": "n", "root_path": "/r", "status": "active",
			})
		}
	}
	mux.HandleFunc("/v1/", emptyOK)
	return httptest.NewServer(mux)
}

func newAdapterFor(t *testing.T, srv *httptest.Server) coreadapter.CoreAdapter {
	t.Helper()
	cfg := &coreadapter.Config{
		Mode:        coreadapter.ModeHTTP,
		HTTPBaseURL: srv.URL,
		HTTPTimeout: 2 * time.Second,
	}
	a, err := coreadapter.NewHTTPAdapter(cfg)
	if err != nil {
		t.Fatalf("NewHTTPAdapter: %v", err)
	}
	return a
}

func TestXConfirm_W4_UpdateConfigWorkspace(t *testing.T) {
	rec := &recorder{xconf: map[string]string{}}
	srv := newRecordingServer(rec)
	defer srv.Close()
	a := newAdapterFor(t, srv)

	_, _ = a.UpdateConfigWorkspace(context.Background(), "ws-1", []string{"src/**"}, []string{"node_modules/**"})

	v, ok := rec.get("/v1/workspaces/ws-1/config")
	if !ok {
		t.Fatalf("W4 path not hit; recorded: %+v", rec.xconf)
	}
	if v != "yes" {
		t.Errorf("W4 X-Confirm = %q, 期望 'yes'", v)
	}
}

func TestXConfirm_M4_DeprecateMemory(t *testing.T) {
	rec := &recorder{xconf: map[string]string{}}
	srv := newRecordingServer(rec)
	defer srv.Close()
	a := newAdapterFor(t, srv)

	_ = a.DeprecateMemory(context.Background(), "mem-1")

	v, ok := rec.get("/v1/memory/mem-1/deprecate")
	if !ok {
		t.Fatalf("M4 path not hit; recorded: %+v", rec.xconf)
	}
	if v != "yes" {
		t.Errorf("M4 X-Confirm = %q, 期望 'yes'", v)
	}
}

func TestXConfirm_M5_SoftDeleteMemory(t *testing.T) {
	rec := &recorder{xconf: map[string]string{}}
	srv := newRecordingServer(rec)
	defer srv.Close()
	a := newAdapterFor(t, srv)

	_ = a.SoftDeleteMemory(context.Background(), "mem-1")

	v, ok := rec.get("/v1/memory/mem-1/soft-delete")
	if !ok {
		t.Fatalf("M5 path not hit; recorded: %+v", rec.xconf)
	}
	if v != "yes" {
		t.Errorf("M5 X-Confirm = %q, 期望 'yes'", v)
	}
}

// 守门：非 W4/M4/M5 的 endpoint 不应注入 X-Confirm（避免误射）
func TestXConfirm_OtherEndpoints_NoHeader(t *testing.T) {
	rec := &recorder{xconf: map[string]string{}}
	srv := newRecordingServer(rec)
	defer srv.Close()
	a := newAdapterFor(t, srv)
	ctx := context.Background()

	// W3 CreateWorkspace (POST workspace, non-destructive)
	_, _ = a.CreateWorkspace(ctx, contractv1.WorkspaceCreate{Name: "n", RootPath: "/r"})
	// W2 GetWorkspace
	_, _ = a.GetWorkspace(ctx, "ws-1")
	// M3 PinMemory (non-destructive)
	_ = a.PinMemory(ctx, "mem-1")
	// J3 CancelIndex (cooperative, 不需 X-Confirm per ContextForge)
	_ = a.CancelIndex(ctx, "job-1")

	for _, p := range []string{
		"/v1/workspaces",
		"/v1/workspaces/ws-1",
		"/v1/memory/mem-1/pin",
		"/v1/index-jobs/job-1/cancel",
	} {
		v, ok := rec.get(p)
		if !ok {
			t.Errorf("path %s not hit", p)
			continue
		}
		if v != "" {
			t.Errorf("path %s 不应注入 X-Confirm, 实际 = %q", p, v)
		}
	}

	// 反向守门：确保 recorder 里没有任何 path 误带 X-Confirm
	rec.mu.Lock()
	for path, v := range rec.xconf {
		if v != "" && !strings.HasSuffix(path, "/config") && !strings.HasSuffix(path, "/deprecate") && !strings.HasSuffix(path, "/soft-delete") {
			t.Errorf("意外 X-Confirm 注入: %s = %q", path, v)
		}
	}
	rec.mu.Unlock()
}
