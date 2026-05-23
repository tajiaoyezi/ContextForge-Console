// Package store 提供 task-3.1 jobs metadata 持久化的 repository pattern。
//
// JobsStore interface（task-3.1 §3 模块 store/jobs.go）由 service / reconciler
// 注入消费；v1.0 进程内单例用 InMemoryJobsStore（map + sync.RWMutex），等
// task-1.4 PG pool 暴露后切 pgxJobsStore（v1.x；migration 0002_jobs.{up,down}.sql
// 已就位）。
//
// D3（ADR-003）：metadata 持久化经 PostgreSQL，schema 含 trigger_source / retry_of
// / last_heartbeat_at / last_sync_error / last_synced_at / metadata jsonb 等字段。
package store

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// ErrJobNotFound 是 JobsStore 操作返的标准"未找到"错误（service / handler 据此
// 映射 HTTP 404）。
var ErrJobNotFound = errors.New("job not found")

// JobRecord 是 jobs 表行的领域 record（含 IndexJob 全字段 + reconciler / retry
// 元数据 — 不在 contractv1.IndexJob 但 store 层需要持久化的字段）。
type JobRecord struct {
	JobID           string
	WorkspaceID     string
	Status          string
	TriggerSource   string
	Stage           string
	ProcessedFiles  int
	TotalFiles      int
	FailedFiles     int
	SkippedFiles    int
	ErrorMessage    *string
	StartedAt       *time.Time
	FinishedAt      *time.Time
	LastHeartbeatAt *time.Time
	RetryOf         *string    // metadata：重试关联原 jobID（spec §5.2 + dispatch §5.2）
	LastSyncError   string     // reconciler 上次对账失败原因（heartbeat_timeout 等）
	LastSyncedAt    *time.Time // reconciler 上次对账时间（UI "最后同步时间"，R5）
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// ToIndexJob 把 JobRecord 转 contractv1.IndexJob（暴露给 handler / service caller）。
func (r JobRecord) ToIndexJob() contractv1.IndexJob {
	return contractv1.IndexJob{
		JobID:           r.JobID,
		WorkspaceID:     r.WorkspaceID,
		TriggerSource:   r.TriggerSource,
		Status:          r.Status,
		Stage:           r.Stage,
		ProcessedFiles:  r.ProcessedFiles,
		TotalFiles:      r.TotalFiles,
		FailedFiles:     r.FailedFiles,
		SkippedFiles:    r.SkippedFiles,
		ErrorMessage:    r.ErrorMessage,
		StartedAt:       r.StartedAt,
		FinishedAt:      r.FinishedAt,
		LastHeartbeatAt: r.LastHeartbeatAt,
		Availability:    contractv1.FieldAvailability{Object: "IndexJob"},
	}
}

// FromIndexJob 把 contractv1.IndexJob 转 JobRecord（service.CreateIndexJob 用）。
// CreatedAt / UpdatedAt 由 Create / Update store 方法填实。
func FromIndexJob(job contractv1.IndexJob) JobRecord {
	return JobRecord{
		JobID:           job.JobID,
		WorkspaceID:     job.WorkspaceID,
		Status:          job.Status,
		TriggerSource:   job.TriggerSource,
		Stage:           job.Stage,
		ProcessedFiles:  job.ProcessedFiles,
		TotalFiles:      job.TotalFiles,
		FailedFiles:     job.FailedFiles,
		SkippedFiles:    job.SkippedFiles,
		ErrorMessage:    job.ErrorMessage,
		StartedAt:       job.StartedAt,
		FinishedAt:      job.FinishedAt,
		LastHeartbeatAt: job.LastHeartbeatAt,
	}
}

// JobsListFilter 列表过滤（service.ListIndexJobs → store.List 直传）。
type JobsListFilter struct {
	WorkspaceID string
	Status      string
	Page        int // 1-based；0 视为 1
	Size        int // 默认 20；上限 100
}

// JobsStore 是 jobs 持久化 repository（task-3.1 §3 模块）。
//
// 实现：v1.0 InMemoryJobsStore（本文件）；v1.x pgxJobsStore（task-1.4 PG pool
// 暴露后实装，migration 0002_jobs.{up,down}.sql 已就位）。
type JobsStore interface {
	// Create 写新 record；JobID 重复返 error（业务唯一约束在 PG 层 PK + UNIQUE）。
	Create(ctx context.Context, r JobRecord) error
	// GetByID 取 record；不存在返 ErrJobNotFound。
	GetByID(ctx context.Context, id string) (JobRecord, error)
	// UpdateStatus 更新 record status；不存在返 ErrJobNotFound；不校验状态转移
	// （调用方 service / reconciler 自己校验 CanTransition）。
	UpdateStatus(ctx context.Context, id, status string) error
	// UpdateHeartbeat 更新 last_heartbeat_at（reconciler / Core 推进度时调）。
	UpdateHeartbeat(ctx context.Context, id string, t time.Time) error
	// UpdateSync 更新 reconciler 对账结果（syncErr 空 = 成功；syncErr 非空 =
	// 失败原因）。
	UpdateSync(ctx context.Context, id string, syncErr string, syncedAt time.Time) error
	// SetRetryOf 设置重试关联原 jobID（service.RetryIndexJob 用）。
	SetRetryOf(ctx context.Context, id, originalJobID string) error
	// List 按 filter 返 records + total count（total 用于 UI 分页）。
	List(ctx context.Context, filter JobsListFilter) ([]JobRecord, int, error)
	// ListByStatus 返指定状态列表（reconciler 拉 active 任务用）。
	ListByStatus(ctx context.Context, statuses []string) ([]JobRecord, error)
}

// InMemoryJobsStore 是 JobsStore 的进程内单例实现（v1.0 fallback；task-1.4 PG
// pool 暴露后切 pgxJobsStore v1.x）。
//
// 线程安全：sync.RWMutex 守护 rows map。读用 RLock；写用 Lock。
type InMemoryJobsStore struct {
	mu   sync.RWMutex
	rows map[string]JobRecord
}

// NewInMemoryJobsStore 建 in-memory store（生产 main.go + 单测共用）。
func NewInMemoryJobsStore() *InMemoryJobsStore {
	return &InMemoryJobsStore{rows: map[string]JobRecord{}}
}

// Create 写新 record；重复 JobID 返 error。CreatedAt / UpdatedAt 由 store 填
// 当前时间。
func (s *InMemoryJobsStore) Create(ctx context.Context, r JobRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.rows[r.JobID]; exists {
		return errors.New("job already exists: " + r.JobID)
	}
	now := time.Now()
	if r.CreatedAt.IsZero() {
		r.CreatedAt = now
	}
	r.UpdatedAt = now
	s.rows[r.JobID] = r
	return nil
}

// GetByID 取 record。
func (s *InMemoryJobsStore) GetByID(ctx context.Context, id string) (JobRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.rows[id]
	if !ok {
		return JobRecord{}, ErrJobNotFound
	}
	return r, nil
}

// UpdateStatus 更新 record status + UpdatedAt（写 time.Now）。
func (s *InMemoryJobsStore) UpdateStatus(ctx context.Context, id, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.rows[id]
	if !ok {
		return ErrJobNotFound
	}
	r.Status = status
	r.UpdatedAt = time.Now()
	s.rows[id] = r
	return nil
}

// UpdateHeartbeat 更新 last_heartbeat_at + UpdatedAt。
func (s *InMemoryJobsStore) UpdateHeartbeat(ctx context.Context, id string, t time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.rows[id]
	if !ok {
		return ErrJobNotFound
	}
	r.LastHeartbeatAt = &t
	r.UpdatedAt = time.Now()
	s.rows[id] = r
	return nil
}

// UpdateSync 更新 reconciler 对账结果（last_sync_error + last_synced_at）。
func (s *InMemoryJobsStore) UpdateSync(ctx context.Context, id string, syncErr string, syncedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.rows[id]
	if !ok {
		return ErrJobNotFound
	}
	r.LastSyncError = syncErr
	r.LastSyncedAt = &syncedAt
	r.UpdatedAt = time.Now()
	s.rows[id] = r
	return nil
}

// SetRetryOf 设置 retry_of 字段。
func (s *InMemoryJobsStore) SetRetryOf(ctx context.Context, id, originalJobID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.rows[id]
	if !ok {
		return ErrJobNotFound
	}
	r.RetryOf = &originalJobID
	r.UpdatedAt = time.Now()
	s.rows[id] = r
	return nil
}

// List 按 filter 返 records + total。Page/Size 默认 1/20，上限 100。
func (s *InMemoryJobsStore) List(ctx context.Context, filter JobsListFilter) ([]JobRecord, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 按 filter 过滤
	matched := make([]JobRecord, 0, len(s.rows))
	for _, r := range s.rows {
		if filter.WorkspaceID != "" && r.WorkspaceID != filter.WorkspaceID {
			continue
		}
		if filter.Status != "" && r.Status != filter.Status {
			continue
		}
		matched = append(matched, r)
	}
	total := len(matched)

	// 按 CreatedAt 倒序（最新在前），稳定排序
	sort.SliceStable(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})

	// 分页：默认 page=1 / size=20；size 上限 100
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	size := filter.Size
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	start := (page - 1) * size
	if start >= total {
		return []JobRecord{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// ListByStatus 返指定状态列表（reconciler 拉 queued/running 用）。
func (s *InMemoryJobsStore) ListByStatus(ctx context.Context, statuses []string) ([]JobRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	want := map[string]struct{}{}
	for _, st := range statuses {
		want[st] = struct{}{}
	}
	out := make([]JobRecord, 0)
	for _, r := range s.rows {
		if _, ok := want[r.Status]; ok {
			out = append(out, r)
		}
	}
	return out, nil
}

// 编译期断言：InMemoryJobsStore 满足 JobsStore 接口。
var _ JobsStore = (*InMemoryJobsStore)(nil)
