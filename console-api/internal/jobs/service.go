package jobs

import (
	"context"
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
func LoadConfig() (*Config, error) {
	// RED 占位：GREEN 阶段填 env parse + ParseDuration + fallback
	_ = os.Getenv // mark used
	return &Config{}, nil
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
//   - publish ObservabilityEvent (event_type="job_created", job_id=新 jobID)
func (s *Service) CreateIndexJob(ctx context.Context, workspaceID, triggerSource string) (contractv1.IndexJob, error) {
	// RED 占位：GREEN 阶段填 adapter.TriggerIndex + 改 TriggerSource + store.Create + PublishCreated
	return contractv1.IndexJob{}, nil
}

// CancelIndexJob 取消任务：
//   - 校验 CanTransition(current.Status, StateCancelled)
//   - 经 adapter.CancelIndex(ctx, jobID)
//   - 落 store：status="cancelled"
//   - publish ObservabilityEvent (event_type="job_cancelled")
func (s *Service) CancelIndexJob(ctx context.Context, jobID string) error {
	// RED 占位
	return nil
}

// RetryIndexJob 重试失败任务：
//   - 校验原任务 status==failed
//   - 新建 jobID（trigger_source="console-retry"，关联 retry_of=原 jobID 字段落库）
//   - 调 adapter.TriggerIndex + 落 store + publish job_created
func (s *Service) RetryIndexJob(ctx context.Context, failedJobID string) (contractv1.IndexJob, error) {
	// RED 占位
	return contractv1.IndexJob{}, nil
}

// ListFilter 列表过滤（spec §5.3）。
type ListFilter struct {
	WorkspaceID string
	Status      string
	Page        int // 1-based；0 视为 1
	Size        int // 默认 20；上限 100
}

// ListIndexJobs 列表（经 store 读 metadata，不调 adapter — list 走 store 缓存，
// detail 才合并 Core）。
func (s *Service) ListIndexJobs(ctx context.Context, filter ListFilter) ([]contractv1.IndexJob, error) {
	// RED 占位
	return nil, nil
}

// GetIndexJob 详情：
//   - 先 store 读 → 再 adapter.GetIndexJob 拉最新 Core 状态 → 合并
//   - 合并优先级：Core 字段覆盖 store 字段（除 trigger_source / retry_of /
//     created_at 等不可变字段）
//   - Core 不可达 → 返 store 单边值（StaleSync 软降级，不报错）
func (s *Service) GetIndexJob(ctx context.Context, jobID string) (contractv1.IndexJob, error) {
	// RED 占位
	return contractv1.IndexJob{}, nil
}
