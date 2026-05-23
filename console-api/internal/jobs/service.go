package jobs

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/observability"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
)

// Config jobs 服务配置（env 加载；spec §3 默认 ReconcileInterval=30s /
// HeartbeatTTL=60s）。
type Config struct {
	ReconcileInterval time.Duration // env CONSOLE_API_JOBS_RECONCILE_INTERVAL
	HeartbeatTTL      time.Duration // env CONSOLE_API_JOBS_HEARTBEAT_TTL
}

// LoadConfig 从 env 加载 jobs 配置（带默认值）。
// 默认 ReconcileInterval=30s / HeartbeatTTL=60s（spec §3）。
func LoadConfig() (*Config, error) {
	cfg := &Config{
		ReconcileInterval: 30 * time.Second,
		HeartbeatTTL:      60 * time.Second,
	}
	if v := os.Getenv("CONSOLE_API_JOBS_RECONCILE_INTERVAL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("invalid CONSOLE_API_JOBS_RECONCILE_INTERVAL %q: %w", v, err)
		}
		cfg.ReconcileInterval = d
	}
	if v := os.Getenv("CONSOLE_API_JOBS_HEARTBEAT_TTL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("invalid CONSOLE_API_JOBS_HEARTBEAT_TTL %q: %w", v, err)
		}
		cfg.HeartbeatTTL = d
	}
	return cfg, nil
}

// Service jobs 编排服务（spec §5.3）。
type Service struct {
	adapter coreadapter.CoreAdapter
	store   store.JobsStore
	hub     *observability.Hub
	cfg     *Config
}

// NewService 建服务（注入 adapter / store / hub / cfg）。
func NewService(adapter coreadapter.CoreAdapter, jobsStore store.JobsStore, hub *observability.Hub, cfg *Config) *Service {
	return &Service{
		adapter: adapter,
		store:   jobsStore,
		hub:     hub,
		cfg:     cfg,
	}
}

// CreateIndexJob 创建索引任务（spec §5.3）：
//   - 经 adapter.TriggerIndex(ctx, workspaceID) 触发 Core 入口
//   - trigger_source 由 caller 注入（handler="console" / reconciler="core" /
//     retry handler="console-retry"）
//   - 落 store：status="queued" + 完整 metadata
//   - publish ObservabilityEvent (event_type="job_created")
//   - err 路径不 publish（防 partial 事件 — adapter 失败时不让 UI 看到幽灵任务）
func (s *Service) CreateIndexJob(ctx context.Context, workspaceID, triggerSource string) (contractv1.IndexJob, error) {
	job, err := s.adapter.TriggerIndex(ctx, workspaceID)
	if err != nil {
		return contractv1.IndexJob{}, fmt.Errorf("adapter.TriggerIndex: %w", err)
	}
	// 覆盖 trigger_source（Mock 默认 "console-ui"，service 按 caller 意图覆盖）+
	// status="queued"（确保 Core 不一致时的本地约束）。
	job.TriggerSource = triggerSource
	job.Status = string(StateQueued)
	rec := store.FromIndexJob(job)
	if err := s.store.Create(ctx, rec); err != nil {
		return contractv1.IndexJob{}, fmt.Errorf("store.Create: %w", err)
	}
	PublishCreated(s.hub, job.JobID)
	return job, nil
}

// CancelIndexJob 取消任务：
//   - 校验 CanTransition(current.Status, StateCancelled)
//   - 经 adapter.CancelIndex(ctx, jobID)
//   - 落 store：status="cancelled"
//   - publish ObservabilityEvent (event_type="job_cancelled")
func (s *Service) CancelIndexJob(ctx context.Context, jobID string) error {
	rec, err := s.store.GetByID(ctx, jobID)
	if err != nil {
		return err
	}
	if !CanTransition(IndexJobState(rec.Status), StateCancelled) {
		return fmt.Errorf("cannot cancel job %s in state %s (terminal or invalid)", jobID, rec.Status)
	}
	if err := s.adapter.CancelIndex(ctx, jobID); err != nil {
		return fmt.Errorf("adapter.CancelIndex: %w", err)
	}
	if err := s.store.UpdateStatus(ctx, jobID, string(StateCancelled)); err != nil {
		return fmt.Errorf("store.UpdateStatus: %w", err)
	}
	PublishCancelled(s.hub, jobID)
	return nil
}

// RetryIndexJob 重试失败任务：
//   - 校验原任务 status==failed（非 failed 任务不可 retry）
//   - 经 adapter.TriggerIndex 拿新 jobID（Core 决定）
//   - 落 store：新 record + trigger_source="console-retry" + retry_of=原 jobID
//   - publish job_created（新 jobID）
//   - 原 jobID 状态不变（保留 failed 供审计）
func (s *Service) RetryIndexJob(ctx context.Context, failedJobID string) (contractv1.IndexJob, error) {
	orig, err := s.store.GetByID(ctx, failedJobID)
	if err != nil {
		return contractv1.IndexJob{}, err
	}
	if orig.Status != string(StateFailed) {
		return contractv1.IndexJob{}, fmt.Errorf("cannot retry job %s in state %s (only failed jobs can retry)", failedJobID, orig.Status)
	}
	newJob, err := s.adapter.TriggerIndex(ctx, orig.WorkspaceID)
	if err != nil {
		return contractv1.IndexJob{}, fmt.Errorf("adapter.TriggerIndex: %w", err)
	}
	newJob.TriggerSource = "console-retry"
	newJob.Status = string(StateQueued)
	rec := store.FromIndexJob(newJob)
	if err := s.store.Create(ctx, rec); err != nil {
		return contractv1.IndexJob{}, fmt.Errorf("store.Create: %w", err)
	}
	if err := s.store.SetRetryOf(ctx, newJob.JobID, failedJobID); err != nil {
		return contractv1.IndexJob{}, fmt.Errorf("store.SetRetryOf: %w", err)
	}
	PublishCreated(s.hub, newJob.JobID)
	return newJob, nil
}

// ListFilter 列表过滤（spec §5.3）。
type ListFilter struct {
	WorkspaceID string
	Status      string
	Page        int // 1-based；0 视为 1
	Size        int // 默认 20；上限 100
}

// ListIndexJobs 列表（经 store 读 metadata，不调 adapter —— list 走 store 缓存，
// detail 才合并 Core；性能 + 一致性双赢，spec §5.3 + dispatch §5.2）。
func (s *Service) ListIndexJobs(ctx context.Context, filter ListFilter) ([]contractv1.IndexJob, error) {
	storeFilter := store.JobsListFilter{
		WorkspaceID: filter.WorkspaceID,
		Status:      filter.Status,
		Page:        filter.Page,
		Size:        filter.Size,
	}
	records, _, err := s.store.List(ctx, storeFilter)
	if err != nil {
		return nil, fmt.Errorf("store.List: %w", err)
	}
	out := make([]contractv1.IndexJob, len(records))
	for i, r := range records {
		out[i] = r.ToIndexJob()
	}
	return out, nil
}

// GetIndexJob 详情：
//   - 先 store 读 → 再 adapter.GetIndexJob 拉最新 Core 状态合并
//   - 合并优先级：Core 字段覆盖 store 字段（除 trigger_source 等不可变字段）
//   - Core 不可达 → 返 store 单边值（StaleSync 软降级，不报错；R1 异常流）
func (s *Service) GetIndexJob(ctx context.Context, jobID string) (contractv1.IndexJob, error) {
	rec, err := s.store.GetByID(ctx, jobID)
	if err != nil {
		return contractv1.IndexJob{}, err
	}
	// 拉 Core 最新状态（不可达不报错 — softgrade for R1 异常流）
	coreJob, coreErr := s.adapter.GetIndexJob(ctx, jobID)
	if coreErr != nil {
		// Core 不可达 → 返 store 单边值 + 不报错（UI 仍可显示缓存）
		return rec.ToIndexJob(), nil
	}
	// 合并：Core 字段覆盖 store；不可变字段保留 store 权威
	merged := coreJob
	merged.TriggerSource = rec.TriggerSource // store 权威（Core 不知 trigger_source 语义）
	merged.Availability = contractv1.FieldAvailability{Object: "IndexJob"}
	return merged, nil
}
