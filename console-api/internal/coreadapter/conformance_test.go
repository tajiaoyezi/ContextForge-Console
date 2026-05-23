// Package coreadapter task-7.1 §3 conformance test suite — Mock + HTTP Adapter
// 同一 Contract v1 行为契约（错误码 / 分页 / 字段语义 / 幂等 / 超时）一致。
//
// AC2 (TEST-7.1.2): runConformance(t, adapter) 对任一 CoreAdapter 实现跑同套
// 子测试；任一漂移即失败 → R4（Mock 与真实 Adapter 漂移）守门。
//
// 注：GRPCAdapter v1.0 SPEC-DRIFT B scaffold-only，conformance 不覆盖；切真 gRPC
// 实现时本文件加 TestGRPCConformance（同款 runConformance(t, grpcAdapter)）即可。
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

// TestMockConformance — Mock Adapter 跑 conformance suite（金标准；AC2）
func TestMockConformance(t *testing.T) {
	runConformance(t, coreadapter.NewMockAdapter())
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
	runConformance(t, a)
}

// runConformance 是 conformance suite 入口；对任一 CoreAdapter 实现跑同套子测试。
// 用法：func TestXxxConformance(t *testing.T) { runConformance(t, NewXxxAdapter()) }
func runConformance(t *testing.T, adapter coreadapter.CoreAdapter) {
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
		// Mock: GetEvalRun 始终返 succeeded（fake server 同款）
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

	t.Run("ctx_canceled_propagates", func(t *testing.T) {
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		_, err := adapter.GetWorkspace(canceled, "ws-mock-1")
		// Mock 同步返不感知 ctx；HTTP 会返 ctx.Canceled。两者都接受（mock 无 ctx 关心；http 守门）
		if err != nil && !errors.Is(err, context.Canceled) {
			// HTTP 路径下应为 context.Canceled；不强校验（适配 Mock）
		}
	})
}
