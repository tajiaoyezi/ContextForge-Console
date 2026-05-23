// Package eval task-6.1 §5.3 Service — 触发 + 持久化 + 进度 poll + 比较 + 失败聚合。
//
// D1：经 adapter.TriggerEvalRun + adapter.GetEvalRun 唯一边界。
// D3：schema_version="v1" 显式（store.Record）。
// D4：publish eval_run_started / eval_run_completed 经 hub（task-7.2 跨链路聚合订阅）。
package eval

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/observability"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
)

const schemaVersionV1 = "v1"

// Service eval 编排。
type Service struct {
	adapter coreadapter.CoreAdapter
	store   store.EvalRunsStore
	hub     *observability.Hub
	cfg     *Config
}

// NewService 建服务（注入 adapter / store / hub / cfg）。
func NewService(adapter coreadapter.CoreAdapter, evalStore store.EvalRunsStore, hub *observability.Hub, cfg *Config) *Service {
	if cfg == nil {
		// 缺省兜底
		cfg = &Config{DefaultRecentN: 5, MaxRecentN: 50, ProgressPollInterval: 5 * time.Second}
	}
	return &Service{adapter: adapter, store: evalStore, hub: hub, cfg: cfg}
}

// TriggerEvalRun 触发新 eval run。
//   - 经 adapter.TriggerEvalRun(ctx, req) 拿 EvalRun（Status="running"）
//   - 落 store（schema_version="v1"，AC2/D3）
//   - publish ObservabilityEvent (event_type="eval_run_started", source="eval")
//   - v1.0 简化：不起 progress poll goroutine（避免 service 内部隐式 goroutine
//     生命周期 + 难测）；GetEvalRun 时合并 Core 最新数据 — 兑现 AC1 + AC2
func (s *Service) TriggerEvalRun(ctx context.Context, req contractv1.EvalRunCreate) (contractv1.EvalRun, error) {
	run, err := s.adapter.TriggerEvalRun(ctx, req)
	if err != nil {
		return contractv1.EvalRun{}, fmt.Errorf("adapter.TriggerEvalRun: %w", err)
	}
	rec := evalRunToRecord(run)
	rec.SchemaVersion = schemaVersionV1
	rec.CreatedAt = time.Now()
	if err := s.store.Record(ctx, rec); err != nil {
		return contractv1.EvalRun{}, fmt.Errorf("store.Record: %w", err)
	}
	publishEvent(s.hub, "eval_run_started", run.EvalRunID, fmt.Sprintf("workspace=%s", run.WorkspaceID))
	return run, nil
}

// GetEvalRun 详情。经 store 读 + 经 adapter.GetEvalRun 拉最新合并（Core 权威字段
// 覆盖 store；schema_version / CreatedAt 等不可变字段保留）。
func (s *Service) GetEvalRun(ctx context.Context, runID string) (contractv1.EvalRun, error) {
	stored, err := s.store.GetByID(ctx, runID)
	if err != nil {
		return contractv1.EvalRun{}, err
	}
	// 经 adapter 取最新（Core 权威源）。adapter 失败时回退用 store 数据（兜底）。
	latest, aerr := s.adapter.GetEvalRun(ctx, runID)
	if aerr != nil {
		// Core 不可达 — 用 store 缓存兜底（D5 / R5 一致性策略）
		return recordToEvalRun(stored), nil
	}
	// 合并：Core 数据为主，store 补不可变字段
	merged := latest
	if merged.SchemaVersion == "" {
		merged.SchemaVersion = stored.SchemaVersion
	}
	// 总是 Update store（reviewer PR #55 FIX-1）— 不只 status 变化，metrics /
	// case_results 渐进刷新（running 状态多次 poll）也立即写回 store，避免 store
	// 长期持有过期数据；InMemory 写代价小。Update 失败兜底用 stored 数据返。
	newRec := evalRunToRecord(merged)
	newRec.SchemaVersion = stored.SchemaVersion
	newRec.CreatedAt = stored.CreatedAt
	_ = s.store.Update(ctx, newRec)
	// status 变化到终态时 publish eval_run_completed（保留原逻辑 — 终态事件不应
	// 重复 publish）
	if merged.Status != stored.Status &&
		(merged.Status == "succeeded" || merged.Status == "failed" || merged.Status == "cancelled") {
		publishEvent(s.hub, "eval_run_completed", merged.EvalRunID,
			fmt.Sprintf("status=%s workspace=%s", merged.Status, merged.WorkspaceID))
	}
	return merged, nil
}

// ListFilter 列表过滤。
type ListFilter struct {
	WorkspaceID string
	N           int // 默认 cfg.DefaultRecentN；上限 cfg.MaxRecentN
}

// ListRecentEvalRuns 列最近 N runs（默认 5；按 started_at desc）。
// 经 store 读，不调 adapter（store 是单一事实源：trigger 时落 + GetEvalRun 时更新）。
func (s *Service) ListRecentEvalRuns(ctx context.Context, filter ListFilter) ([]contractv1.EvalRun, error) {
	n := filter.N
	if n <= 0 {
		n = s.cfg.DefaultRecentN
	}
	if n > s.cfg.MaxRecentN {
		n = s.cfg.MaxRecentN
	}
	records, err := s.store.ListRecent(ctx, store.EvalRunsListFilter{
		WorkspaceID: filter.WorkspaceID,
		N:           n,
	})
	if err != nil {
		return nil, err
	}
	out := make([]contractv1.EvalRun, 0, len(records))
	for _, r := range records {
		out = append(out, recordToEvalRun(r))
	}
	return out, nil
}

// CompareEvalRuns 对比 ≤MaxRecentN runs（AC4 / 次要指标）。runIDs 顺序作 axis
// (runIDs[0] = baseline)。
func (s *Service) CompareEvalRuns(ctx context.Context, runIDs []string) (Comparison, error) {
	if len(runIDs) < 2 {
		return Comparison{}, fmt.Errorf("CompareEvalRuns: 至少 2 个 runIDs")
	}
	if len(runIDs) > s.cfg.MaxRecentN {
		return Comparison{}, fmt.Errorf("CompareEvalRuns: runIDs 数量 %d 超上限 %d", len(runIDs), s.cfg.MaxRecentN)
	}
	runs := make([]contractv1.EvalRun, 0, len(runIDs))
	for _, id := range runIDs {
		rec, err := s.store.GetByID(ctx, id)
		if err != nil {
			return Comparison{}, fmt.Errorf("GetByID %s: %w", id, err)
		}
		runs = append(runs, recordToEvalRun(rec))
	}
	return BuildComparison(runs), nil
}

// ListCaseResults 单 run case_results；onlyFailed=true 时只返 passed=false 子集。
func (s *Service) ListCaseResults(ctx context.Context, runID string, onlyFailed bool) ([]contractv1.CaseResult, error) {
	rec, err := s.store.GetByID(ctx, runID)
	if err != nil {
		return nil, err
	}
	if !onlyFailed {
		return rec.CaseResults, nil
	}
	out := make([]contractv1.CaseResult, 0)
	for _, c := range rec.CaseResults {
		if !c.Passed {
			out = append(out, c)
		}
	}
	return out, nil
}

// ────────── helpers ──────────

func evalRunToRecord(run contractv1.EvalRun) store.EvalRunRecord {
	var cfg map[string]any
	if len(run.ConfigSnapshot) > 0 {
		_ = json.Unmarshal(run.ConfigSnapshot, &cfg)
	}
	return store.EvalRunRecord{
		EvalRunID:      run.EvalRunID,
		WorkspaceID:    run.WorkspaceID,
		Status:         run.Status,
		ConfigSnapshot: cfg,
		Metrics:        run.Metrics,
		CaseResults:    run.CaseResults,
		StartedAt:      run.StartedAt,
		FinishedAt:     run.FinishedAt,
		SchemaVersion:  run.SchemaVersion,
	}
}

func recordToEvalRun(rec store.EvalRunRecord) contractv1.EvalRun {
	var cfg json.RawMessage
	if rec.ConfigSnapshot != nil {
		cfg, _ = json.Marshal(rec.ConfigSnapshot)
	}
	if cfg == nil {
		cfg = json.RawMessage("{}")
	}
	metrics := rec.Metrics
	if metrics == nil {
		metrics = map[string]float64{}
	}
	cases := rec.CaseResults
	if cases == nil {
		cases = []contractv1.CaseResult{}
	}
	return contractv1.EvalRun{
		EvalRunID:      rec.EvalRunID,
		WorkspaceID:    rec.WorkspaceID,
		Status:         rec.Status,
		ConfigSnapshot: cfg,
		StartedAt:      rec.StartedAt,
		FinishedAt:     rec.FinishedAt,
		Metrics:        metrics,
		CaseResults:    cases,
		SchemaVersion:  rec.SchemaVersion,
		Availability:   contractv1.FieldAvailability{Object: "EvalRun"},
	}
}

func publishEvent(hub *observability.Hub, eventType, runID, message string) {
	if hub == nil {
		return
	}
	runIDCopy := runID // ObservabilityEvent.JobID 是 *string
	hub.Publish(contractv1.ObservabilityEvent{
		// EventID 拼 eventType 后缀避免 started + completed 同 ID 撞键（reviewer
		// PR #55 FIX-2）— 防 Hub 端 dedupe 时丢 event。
		EventID:   "evt-eval-" + runID + "-" + eventType,
		EventType: eventType,
		Severity:  "info",
		Source:    "eval",
		Message:   message,
		Timestamp: time.Now(),
		TraceID:   nil,
		JobID:     &runIDCopy,
		Availability: contractv1.FieldAvailability{
			Object: "ObservabilityEvent",
		},
	})
}
