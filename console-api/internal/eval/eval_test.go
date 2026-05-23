// Package eval task-6.1 §7 TEST-6.1.1~6.1.6 测试覆盖 AC1-AC6。
package eval_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/eval"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/observability"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
)

// callCounterAdapter 记录 adapter eval 方法调用计数（AC6 D1 唯一边界证据）
type callCounterAdapter struct {
	*coreadapter.MockAdapter
	triggerCalls int64
	getCalls     int64
	lastTrigger  contractv1.EvalRunCreate
}

func (c *callCounterAdapter) TriggerEvalRun(ctx context.Context, req contractv1.EvalRunCreate) (contractv1.EvalRun, error) {
	atomic.AddInt64(&c.triggerCalls, 1)
	c.lastTrigger = req
	return c.MockAdapter.TriggerEvalRun(ctx, req)
}

func (c *callCounterAdapter) GetEvalRun(ctx context.Context, id string) (contractv1.EvalRun, error) {
	atomic.AddInt64(&c.getCalls, 1)
	return c.MockAdapter.GetEvalRun(ctx, id)
}

var _ coreadapter.CoreAdapter = (*callCounterAdapter)(nil)

func newService(t *testing.T) (*eval.Service, *callCounterAdapter, store.EvalRunsStore) {
	t.Helper()
	adapter := &callCounterAdapter{MockAdapter: coreadapter.NewMockAdapter()}
	st := store.NewInMemoryEvalRunsStore()
	hub := observability.NewHub(context.Background(), observability.WithTickerInterval(time.Hour))
	cfg := &eval.Config{DefaultRecentN: 5, MaxRecentN: 10, ProgressPollInterval: time.Hour}
	svc := eval.NewService(adapter, st, hub, cfg)
	return svc, adapter, st
}

// TEST-6.1.1 / AC1: 触发 eval run 经 adapter.TriggerEvalRun + 落 store
func TestService_TriggerEvalRun(t *testing.T) {
	svc, adapter, st := newService(t)
	req := contractv1.EvalRunCreate{
		WorkspaceID:    "ws-1",
		ConfigSnapshot: map[string]any{"top_k": 10},
	}
	run, err := svc.TriggerEvalRun(context.Background(), req)
	if err != nil {
		t.Fatalf("TriggerEvalRun err: %v", err)
	}
	if run.Status != "running" {
		t.Fatalf("期望 status=running，实际 %q", run.Status)
	}
	if atomic.LoadInt64(&adapter.triggerCalls) != 1 {
		t.Fatalf("adapter.TriggerEvalRun 应被调 1 次")
	}
	// 落 store 含 schema_version v1 (AC2 D3)
	rec, err := st.GetByID(context.Background(), run.EvalRunID)
	if err != nil {
		t.Fatalf("store.GetByID: %v", err)
	}
	if rec.SchemaVersion != "v1" {
		t.Fatalf("AC2 D3: schema_version 期望 'v1'，实际 %q", rec.SchemaVersion)
	}
}

// TEST-6.1.2 / AC2 D3: 落 record 显式 schema_version="v1"
func TestService_PersistsSchemaVersion(t *testing.T) {
	svc, _, st := newService(t)
	run, err := svc.TriggerEvalRun(context.Background(), contractv1.EvalRunCreate{WorkspaceID: "ws-x"})
	if err != nil {
		t.Fatalf("TriggerEvalRun: %v", err)
	}
	rec, err := st.GetByID(context.Background(), run.EvalRunID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if rec.SchemaVersion != "v1" {
		t.Fatalf("schema_version=%q，期望 'v1'", rec.SchemaVersion)
	}
}

// TEST-6.1.3 / AC3: GetEvalRun 合并 store + Core 最新 metrics
func TestService_GetEvalRunMergesMetrics(t *testing.T) {
	svc, _, _ := newService(t)
	run, _ := svc.TriggerEvalRun(context.Background(), contractv1.EvalRunCreate{WorkspaceID: "ws-1"})
	merged, err := svc.GetEvalRun(context.Background(), run.EvalRunID)
	if err != nil {
		t.Fatalf("GetEvalRun: %v", err)
	}
	if merged.Status != "succeeded" {
		t.Fatalf("Core 已完成，merged.Status 应为 succeeded，实际 %q", merged.Status)
	}
	if len(merged.Metrics) == 0 {
		t.Fatalf("merged.Metrics 应非空")
	}
}

// TEST-6.1.4 / AC4: ListRecentEvalRuns 默认 N=5 按 started_at desc + filter workspace_id
func TestService_ListRecentEvalRuns(t *testing.T) {
	svc, _, _ := newService(t)
	for i := 0; i < 7; i++ {
		ws := "ws-A"
		if i%2 == 0 {
			ws = "ws-B"
		}
		_, _ = svc.TriggerEvalRun(context.Background(), contractv1.EvalRunCreate{WorkspaceID: ws})
	}
	// 不带 N → 默认 5
	all, err := svc.ListRecentEvalRuns(context.Background(), eval.ListFilter{})
	if err != nil {
		t.Fatalf("ListRecentEvalRuns: %v", err)
	}
	if len(all) != 5 {
		t.Fatalf("默认 N=5，实际 %d", len(all))
	}
	// filter workspace_id
	wsA, _ := svc.ListRecentEvalRuns(context.Background(), eval.ListFilter{WorkspaceID: "ws-A"})
	for _, r := range wsA {
		if r.WorkspaceID != "ws-A" {
			t.Fatalf("filter 失效：%q", r.WorkspaceID)
		}
	}
	// N 上限 clamp 到 cfg.MaxRecentN=10
	clamped, _ := svc.ListRecentEvalRuns(context.Background(), eval.ListFilter{N: 1000})
	if len(clamped) > 10 {
		t.Fatalf("N 上限 clamp 失效，实际 %d", len(clamped))
	}
}

// TEST-6.1.5 / AC5: CompareEvalRuns + BuildComparison 算 metric delta + case diff
func TestService_CompareEvalRuns(t *testing.T) {
	svc, _, _ := newService(t)
	r1, _ := svc.TriggerEvalRun(context.Background(), contractv1.EvalRunCreate{WorkspaceID: "ws-1"})
	// 等 mock 完成 + 拿到 metrics（直接调 GetEvalRun 更新 store）
	_, _ = svc.GetEvalRun(context.Background(), r1.EvalRunID)
	r2, _ := svc.TriggerEvalRun(context.Background(), contractv1.EvalRunCreate{WorkspaceID: "ws-2"})
	_, _ = svc.GetEvalRun(context.Background(), r2.EvalRunID)
	cmp, err := svc.CompareEvalRuns(context.Background(), []string{r1.EvalRunID, r2.EvalRunID})
	if err != nil {
		t.Fatalf("CompareEvalRuns: %v", err)
	}
	if len(cmp.RunIDs) != 2 {
		t.Fatalf("RunIDs len=%d，期望 2", len(cmp.RunIDs))
	}
	// mock 返同 metrics → delta 全 0；同 case_results → stable_count==3 (case c1/c2/c3 同 pass/fail)
	if cmp.StableCount == 0 {
		t.Fatalf("同 mock 数据应 stable_count > 0，实际 %d", cmp.StableCount)
	}
	if len(cmp.MetricChanges) == 0 {
		t.Fatalf("MetricChanges 应非空")
	}
}

// TEST-6.1.6 / AC5 / AC6: ListCaseResults onlyFailed=true 只返 passed=false
func TestService_ListCaseResultsOnlyFailed(t *testing.T) {
	svc, _, _ := newService(t)
	run, _ := svc.TriggerEvalRun(context.Background(), contractv1.EvalRunCreate{WorkspaceID: "ws-1"})
	_, _ = svc.GetEvalRun(context.Background(), run.EvalRunID) // 把 mock case_results 同步到 store
	failed, err := svc.ListCaseResults(context.Background(), run.EvalRunID, true)
	if err != nil {
		t.Fatalf("ListCaseResults: %v", err)
	}
	for _, c := range failed {
		if c.Passed {
			t.Fatalf("onlyFailed=true 返回了 passed=true 项")
		}
	}
	all, _ := svc.ListCaseResults(context.Background(), run.EvalRunID, false)
	if len(all) <= len(failed) {
		t.Fatalf("all (%d) 应大于 failed (%d)", len(all), len(failed))
	}
}
