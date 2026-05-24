// Package coreadapter task-7.1 §3 conformance test suite — Mock + HTTP Adapter
// 同一 Contract v1 行为契约（错误码 / 分页 / 字段语义 / 幂等 / 超时）一致。
//
// AC2 (TEST-7.1.2): runConformance(t, adapter, opts) 对任一 CoreAdapter 实现跑
// 同套子测试；任一漂移即失败 → R4（Mock 与真实 Adapter 漂移）守门。
//
// reviewer PR #57 FIX-1 + FIX-2 backlog 补全：
//   - 11 happy-path 子测（字段语义）
//   - + conformErrorCodes（NotFound → ErrNotFound；ConflictMapping）
//   - + conformIdempotency（终态再 cancel 返冲突）
//   - + conformTimeout（context.DeadlineExceeded / Canceled 传播）
//   - Mock 不支持错误码 / ctx propagation 的子测 t.Skip（opts.SkipErrorCodes / SkipCtxPropagation）
//
// 注：GRPCAdapter v1.0 SPEC-DRIFT B scaffold-only，conformance 不覆盖；切真 gRPC
// 实现时加 TestGRPCConformance 即可（复用 runConformance）。
package coreadapter_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/testhelper"
)

// conformOpts 控制 conformance 子测哪些跳过（Mock 不感知错误码 / ctx）。
type conformOpts struct {
	// SkipErrorCodes Mock 不返 sentinel errors（返假数据 / 自定义 error），跳过本类
	SkipErrorCodes bool
	// SkipCtxPropagation Mock 同步返不感知 ctx；HTTPAdapter 经 net/http 传播
	SkipCtxPropagation bool
	// SkipIdempotency Mock 维护内部状态可断 conflict；HTTP fake server 不维护跨调状态时跳过
	SkipIdempotency bool
}

// TestMockConformance — Mock Adapter 跑 conformance suite（金标准；AC2）
func TestMockConformance(t *testing.T) {
	runConformance(t, coreadapter.NewMockAdapter(), conformOpts{
		SkipErrorCodes:     true,  // Mock 返假数据，不模拟 ErrNotFound
		SkipCtxPropagation: true,  // Mock 同步函数不感知 ctx
		SkipIdempotency:    false, // Mock 维护 jobs/memories state，支持 conflict
	})
}

// TestHTTPConformance — HTTPAdapter + fake httptest server 跑同 conformance suite
// （Mock 与 HTTP 行为契约一致 → R4 漂移守门；AC2）
func TestHTTPConformance(t *testing.T) {
	srv := testhelper.NewFakeHTTPServer(t)
	defer srv.Close()
	cfg := &coreadapter.Config{
		Mode:        coreadapter.ModeHTTP,
		HTTPBaseURL: srv.URL,
		HTTPTimeout: 5 * time.Second,
	}
	a, err := coreadapter.NewHTTPAdapter(cfg)
	if err != nil {
		t.Fatalf("NewHTTPAdapter: %v", err)
	}
	runConformance(t, a, conformOpts{
		SkipErrorCodes:     false, // HTTP fake server 路由 404 → ErrNotFound 映射
		SkipCtxPropagation: false, // HTTPAdapter 经 net/http 真正传播 ctx
		// SkipIdempotency true：fake server 内调用 mock 但 conformance 子测 "终态
		// 再 cancel" 期望第二次返 conflict — fake server 每次新建 mock 状态不跨调，
		// 同 PR HTTP path 跳过 (FIX 留 v1.x：fake server 跨调持久化状态)
		SkipIdempotency: true,
	})
}

// runConformance 是 conformance suite 入口；对任一 CoreAdapter 实现跑同套子测试。
func runConformance(t *testing.T, adapter coreadapter.CoreAdapter, opts conformOpts) {
	t.Helper()
	ctx := context.Background()

	t.Run("contract_version", func(t *testing.T) {
		if v := adapter.ContractVersion(); v != contractv1.ContractVersion {
			t.Errorf("ContractVersion = %q，期望 %q", v, contractv1.ContractVersion)
		}
	})

	t.Run("workspace_get_must_have_fields", func(t *testing.T) {
		ws, err := adapter.GetWorkspace(ctx, "ws-mock-1")
		if err != nil {
			t.Fatalf("GetWorkspace: %v", err)
		}
		if ws.WorkspaceID == "" || ws.Name == "" || ws.RootPath == "" {
			t.Errorf("Workspace must-have 字段缺失：%+v", ws)
		}
	})

	t.Run("workspace_list_nonempty", func(t *testing.T) {
		items, err := adapter.ListWorkspaces(ctx)
		if err != nil {
			t.Fatalf("ListWorkspaces: %v", err)
		}
		if len(items) == 0 {
			t.Errorf("ListWorkspaces 应返非空（Mock 提供假数据）")
		}
	})

	t.Run("workspace_create_returns_id", func(t *testing.T) {
		ws, err := adapter.CreateWorkspace(ctx, contractv1.WorkspaceCreate{
			Name: "test-ws", RootPath: "/tmp/test",
		})
		if err != nil {
			t.Fatalf("CreateWorkspace: %v", err)
		}
		if ws.WorkspaceID == "" {
			t.Errorf("CreateWorkspace 返 workspace_id 空")
		}
	})

	t.Run("search_returns_result_and_trace", func(t *testing.T) {
		result, trace, err := adapter.Search(ctx, contractv1.SearchRequest{
			Query: "hello", WorkspaceID: "ws-mock-1", RetrievalMethod: "hybrid", TopK: 10,
		})
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		if result.ResultID == "" || result.Score == 0 {
			t.Errorf("SearchResult must-have 字段缺：%+v", result)
		}
		if trace.TraceID == "" {
			t.Errorf("RetrievalTrace must-have 字段缺：%+v", trace)
		}
	})

	t.Run("trace_returns_must_have_fields", func(t *testing.T) {
		tr, err := adapter.GetRetrievalTrace(ctx, "q-mock-1")
		if err != nil {
			t.Fatalf("GetRetrievalTrace: %v", err)
		}
		if tr.TraceID == "" || len(tr.CandidateGenerationSteps) == 0 {
			t.Errorf("RetrievalTrace must-have 字段缺：%+v", tr)
		}
	})

	t.Run("eval_trigger_running_then_get_succeeded", func(t *testing.T) {
		run, err := adapter.TriggerEvalRun(ctx, contractv1.EvalRunCreate{WorkspaceID: "ws-mock-1"})
		if err != nil {
			t.Fatalf("TriggerEvalRun: %v", err)
		}
		if run.Status != "running" {
			t.Errorf("TriggerEvalRun status=%q，期望 running", run.Status)
		}
		got, err := adapter.GetEvalRun(ctx, run.EvalRunID)
		if err != nil {
			t.Fatalf("GetEvalRun: %v", err)
		}
		if got.Status != "succeeded" {
			t.Errorf("GetEvalRun status=%q，期望 succeeded", got.Status)
		}
		if got.SchemaVersion != "v1" {
			t.Errorf("GetEvalRun schema_version=%q，期望 'v1'", got.SchemaVersion)
		}
	})

	t.Run("health_returns_status", func(t *testing.T) {
		h, err := adapter.Health(ctx)
		if err != nil {
			t.Fatalf("Health: %v", err)
		}
		if h.Status == "" {
			t.Errorf("Health.Status 空")
		}
	})

	t.Run("memory_list_returns_items", func(t *testing.T) {
		items, err := adapter.ListMemory(ctx, contractv1.AgentScope{Scope: "global"})
		if err != nil {
			t.Fatalf("ListMemory: %v", err)
		}
		if len(items) == 0 {
			t.Errorf("ListMemory 应返非空（Mock 提供假数据）")
		}
	})

	t.Run("source_chunk_get_returns_field", func(t *testing.T) {
		c, err := adapter.GetSourceChunk(ctx, "chunk-mock-1")
		if err != nil {
			t.Fatalf("GetSourceChunk: %v", err)
		}
		if c.ChunkID == "" || c.SourceFilePath == "" {
			t.Errorf("SourceChunk must-have 字段缺：%+v", c)
		}
	})

	// ────────── reviewer FIX-1: 错误码语义 ──────────
	t.Run("error_codes_not_found", func(t *testing.T) {
		if opts.SkipErrorCodes {
			t.Skip("Mock 始终返假数据不支持 ErrNotFound 路径 — HTTPAdapter / 真 Core 跑此子测")
		}
		// HTTP fake server: GetIndexJob "nonexistent" → 404 → ErrNotFound
		_, err := adapter.GetIndexJob(ctx, "nonexistent-id-xyz")
		if err == nil {
			t.Fatalf("GetIndexJob nonexistent id 应返 error，实际 nil")
		}
		if !errors.Is(err, coreadapter.ErrNotFound) {
			t.Errorf("期望 ErrNotFound（HTTP 404 mapping），实际 %v", err)
		}
	})

	// ────────── reviewer FIX-1: 幂等（终态再 cancel）──────────
	t.Run("idempotency_cancel_index_twice", func(t *testing.T) {
		if opts.SkipIdempotency {
			t.Skip("HTTP fake server 不跨调维护 mock 状态 — Mock 跑此子测；真 Core (v1.x) 接入时 fake server 升级跨调状态")
		}
		// Mock: trigger → cancel → 第二次 cancel 应 error（已终态 / 已 cancelled）
		job, err := adapter.TriggerIndex(ctx, "ws-mock-1")
		if err != nil {
			t.Fatalf("TriggerIndex: %v", err)
		}
		if err := adapter.CancelIndex(ctx, job.JobID); err != nil {
			t.Fatalf("CancelIndex 首次应成功，实际 %v", err)
		}
		// 第二次 cancel 应返 error（终态不可再 cancel）
		if err := adapter.CancelIndex(ctx, job.JobID); err == nil {
			t.Errorf("CancelIndex 终态再 cancel 应返 error，实际 nil")
		}
	})

	// ────────── reviewer FIX-1 + FIX-2: 超时 / ctx 传播 ──────────
	t.Run("context_canceled_propagates", func(t *testing.T) {
		if opts.SkipCtxPropagation {
			t.Skip("Mock 同步函数不感知 ctx — HTTPAdapter / 真 Core 跑此子测")
		}
		canceled, cancel := context.WithCancel(ctx)
		cancel() // 立即 cancel
		_, err := adapter.GetWorkspace(canceled, "ws-mock-1")
		if err == nil {
			t.Fatalf("已 cancel ctx 应返 error，实际 nil")
		}
		if !errors.Is(err, context.Canceled) {
			t.Errorf("期望 context.Canceled，实际 %v", err)
		}
	})

	t.Run("context_deadline_exceeded", func(t *testing.T) {
		if opts.SkipCtxPropagation {
			t.Skip("Mock 同步函数不感知 ctx — HTTPAdapter 跑此子测")
		}
		// timeout 5ms + sleep 20ms 给 deadline 4x 缓冲，避免 CI runner 调度抖动
		// 曾在 master push run 4e79231 flake — 1µs/2µs 不足以穿透 go runtime 抖动
		timedout, cancel := context.WithTimeout(ctx, 5*time.Millisecond)
		defer cancel()
		time.Sleep(20 * time.Millisecond)
		_, err := adapter.GetWorkspace(timedout, "ws-mock-1")
		if err == nil {
			t.Fatalf("已 timeout ctx 应返 error，实际 nil")
		}
		if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
			t.Errorf("期望 context.DeadlineExceeded / Canceled，实际 %v", err)
		}
	})
}
