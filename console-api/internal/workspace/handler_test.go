package workspace_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/workspace"
)

func init() { gin.SetMode(gin.TestMode) }

// callCounterAdapter 记录 adapter 各方法调用次数（AC5 / D1 唯一边界证据）
type callCounterAdapter struct {
	*coreadapter.MockAdapter
	listCalls         int64
	createCalls       int64
	getCalls          int64
	updateConfigCalls int64
}

func (c *callCounterAdapter) ListWorkspaces(ctx context.Context) ([]contractv1.Workspace, error) {
	atomic.AddInt64(&c.listCalls, 1)
	return c.MockAdapter.ListWorkspaces(ctx)
}

func (c *callCounterAdapter) CreateWorkspace(ctx context.Context, req contractv1.WorkspaceCreate) (contractv1.Workspace, error) {
	atomic.AddInt64(&c.createCalls, 1)
	return c.MockAdapter.CreateWorkspace(ctx, req)
}

func (c *callCounterAdapter) GetWorkspace(ctx context.Context, id string) (contractv1.Workspace, error) {
	atomic.AddInt64(&c.getCalls, 1)
	return c.MockAdapter.GetWorkspace(ctx, id)
}

func (c *callCounterAdapter) UpdateConfigWorkspace(ctx context.Context, id string, allow, deny []string) (contractv1.Workspace, error) {
	atomic.AddInt64(&c.updateConfigCalls, 1)
	return c.MockAdapter.UpdateConfigWorkspace(ctx, id, allow, deny)
}

var _ coreadapter.CoreAdapter = (*callCounterAdapter)(nil)

// ────────── TEST-3.2-be-1: CreateHandler 服务端白名单 enforce — root_path
//              不在白名单 → 403（D5 task-2.1 服务端 root_path 白名单 enforce）

func TestCreateHandlerWorkspaceAllowedRejected(t *testing.T) {
	adapter := &callCounterAdapter{MockAdapter: coreadapter.NewMockAdapter()}
	secCfg := &security.Config{
		WorkspaceAllowlist: []string{"/safe/area"},
	}

	r := gin.New()
	r.POST("/api/v1/workspaces", workspace.CreateHandler(adapter, secCfg))

	body, _ := json.Marshal(map[string]any{
		"name":      "test-ws",
		"root_path": "/forbidden/area",
		"allowlist": []string{},
		"denylist":  []string{},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/workspaces", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("期望 403，实际 %d，body=%s", rec.Code, rec.Body.String())
	}
	// adapter.CreateWorkspace 不应被调（白名单 enforce 在前）
	if got := atomic.LoadInt64(&adapter.createCalls); got != 0 {
		t.Fatalf("白名单 reject 不应调 adapter.CreateWorkspace，实际调用 %d 次", got)
	}
}

// ────────── TEST-3.2-be-2: CreateHandler root_path 在白名单内 → 200 + 调 adapter ──────────

func TestCreateHandlerWorkspaceAllowedPasses(t *testing.T) {
	adapter := &callCounterAdapter{MockAdapter: coreadapter.NewMockAdapter()}
	secCfg := &security.Config{
		WorkspaceAllowlist: []string{"/safe/area"},
	}

	r := gin.New()
	r.POST("/api/v1/workspaces", workspace.CreateHandler(adapter, secCfg))

	body, _ := json.Marshal(map[string]any{
		"name":      "test-ws",
		"root_path": "/safe/area/sub",
		"allowlist": []string{"**/*.go"},
		"denylist":  []string{},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/workspaces", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK && rec.Code != http.StatusCreated {
		t.Fatalf("期望 200/201，实际 %d，body=%s", rec.Code, rec.Body.String())
	}
	if got := atomic.LoadInt64(&adapter.createCalls); got != 1 {
		t.Fatalf("期望 adapter.CreateWorkspace 调用 1 次，实际 %d", got)
	}
	var resp contractv1.Workspace
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response 非合规 Workspace JSON: %v (%s)", err, rec.Body.String())
	}
	if resp.WorkspaceID == "" {
		t.Fatalf("response 缺 workspace_id: %v", resp)
	}
}

// ────────── TEST-3.2-be-3: UpdateConfigHandler 经 ConfirmMiddleware 链 —
//              不带 X-Confirm header → 412；带 → 200 + 调 adapter

func TestUpdateConfigHandlerConfirmMiddleware(t *testing.T) {
	adapter := &callCounterAdapter{MockAdapter: coreadapter.NewMockAdapter()}
	secCfg := &security.Config{}

	r := gin.New()
	api := r.Group("/api/v1")
	patchGroup := api.Group("", security.ConfirmMiddleware(secCfg))
	patchGroup.PATCH("/workspaces/:id/config", workspace.UpdateConfigHandler(adapter))

	// 先创一个 workspace 让 UpdateConfig 拿得到（mock 内部 map）
	_, _ = adapter.MockAdapter.CreateWorkspace(context.Background(), contractv1.WorkspaceCreate{
		Name: "test", RootPath: "/safe",
	})
	// mock CreateWorkspace 用 m.nextID 生成 ID — 取最新 ID 用作 update target
	// 简化：直接用一个固定 mock 行为，PATCH 不存在的 ws 也走 confirm 中间件

	body, _ := json.Marshal(map[string]any{
		"allowlist": []string{"**/*.go"},
		"denylist":  []string{},
	})

	// Step 1: 不带 X-Confirm → 412
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/workspaces/ws-mock-1/config", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusPreconditionFailed {
		t.Fatalf("无 X-Confirm 期望 412，实际 %d，body=%s", rec.Code, rec.Body.String())
	}
	if got := atomic.LoadInt64(&adapter.updateConfigCalls); got != 0 {
		t.Fatalf("ConfirmMiddleware reject 不应调 adapter.UpdateConfigWorkspace，实际调用 %d 次", got)
	}

	// Step 2: 带 X-Confirm + ?confirm=true → 200
	req2 := httptest.NewRequest(http.MethodPatch, "/api/v1/workspaces/ws-mock-1/config?confirm=true", bytes.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("X-Confirm", "yes")
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("含双因子期望 200，实际 %d，body=%s", rec2.Code, rec2.Body.String())
	}
	if got := atomic.LoadInt64(&adapter.updateConfigCalls); got != 1 {
		t.Fatalf("期望 adapter.UpdateConfigWorkspace 调用 1 次，实际 %d", got)
	}
}

// ────────── TEST-3.2-be-4: ListHandler / GetHandler 经 adapter 不绕过 ──────────

func TestListAndGetHandlersUseAdapter(t *testing.T) {
	adapter := &callCounterAdapter{MockAdapter: coreadapter.NewMockAdapter()}

	r := gin.New()
	r.GET("/api/v1/workspaces", workspace.ListHandler(adapter))
	r.GET("/api/v1/workspaces/:id", workspace.GetHandler(adapter))

	// List
	req := httptest.NewRequest(http.MethodGet, "/api/v1/workspaces", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("List 期望 200，实际 %d，body=%s", rec.Code, rec.Body.String())
	}
	if got := atomic.LoadInt64(&adapter.listCalls); got != 1 {
		t.Fatalf("期望 adapter.ListWorkspaces 1 次，实际 %d", got)
	}

	// Get
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/workspaces/ws-1", nil)
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("Get 期望 200，实际 %d，body=%s", rec2.Code, rec2.Body.String())
	}
	if got := atomic.LoadInt64(&adapter.getCalls); got != 1 {
		t.Fatalf("期望 adapter.GetWorkspace 1 次，实际 %d", got)
	}
}
