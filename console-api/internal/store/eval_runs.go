// Package store task-6.1 §5.3 EvalRunsStore — eval run 持久化抽象（同 task-3.1
// InMemoryJobsStore / task-5.1 InMemoryMemoryOpsStore 模式）。
//
// v1.0 InMemory fallback；migration 0004_eval_runs 已 ready；切 pgx 留 v1.x issue。
// schema_version="v1" 显式字段（D3 ADR / AC2）— 为 schema 演进预留审计追溯。
package store

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// ErrEvalRunNotFound 单 run 详情查不到时返（同 ErrMemoryNotFound / ErrJobNotFound 模式）。
var ErrEvalRunNotFound = errors.New("eval run not found")

// EvalRunRecord 内部表示（API 层经 contractv1.EvalRun 暴露）。
type EvalRunRecord struct {
	EvalRunID      string
	WorkspaceID    string
	Status         string // running / succeeded / failed / cancelled
	ConfigSnapshot map[string]any
	Metrics        map[string]float64
	CaseResults    []contractv1.CaseResult
	StartedAt      time.Time
	FinishedAt     *time.Time
	SchemaVersion  string // v1.0 固定 "v1"（AC2 / D3）
	CreatedAt      time.Time
}

// EvalRunsListFilter 列表过滤。
type EvalRunsListFilter struct {
	WorkspaceID string // 空 = all
	N           int    // ≤ MaxRecentN（由 service 层 clamp；store 层兜底接受任意正整数）
}

// EvalRunsStore eval run 持久化接口。
type EvalRunsStore interface {
	Record(ctx context.Context, rec EvalRunRecord) error            // trigger 时落
	Update(ctx context.Context, rec EvalRunRecord) error            // progress poll 时更新
	GetByID(ctx context.Context, id string) (EvalRunRecord, error)  // 详情
	ListRecent(ctx context.Context, filter EvalRunsListFilter) ([]EvalRunRecord, error)
}

// InMemoryEvalRunsStore v1.0 fallback（同 task-3.1 InMemoryJobsStore / 5.1
// InMemoryMemoryOpsStore 模式；v1.x 切 pgxEvalRunsStore 见 issue 跟踪）。
type InMemoryEvalRunsStore struct {
	mu      sync.RWMutex
	records map[string]EvalRunRecord // by EvalRunID
}

// NewInMemoryEvalRunsStore 建 InMemory store。
func NewInMemoryEvalRunsStore() *InMemoryEvalRunsStore {
	return &InMemoryEvalRunsStore{records: make(map[string]EvalRunRecord)}
}

// Record 落新 eval run（已存在 → overwrite，与 Update 等价；调用方按生命周期选 Record / Update）。
func (s *InMemoryEvalRunsStore) Record(ctx context.Context, rec EvalRunRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = time.Now()
	}
	s.records[rec.EvalRunID] = rec
	return nil
}

// Update 更新已有 record（id 不存在 → 返 ErrEvalRunNotFound 防 silent insert）。
func (s *InMemoryEvalRunsStore) Update(ctx context.Context, rec EvalRunRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.records[rec.EvalRunID]
	if !ok {
		return ErrEvalRunNotFound
	}
	// 保留 CreatedAt 不变（不可变字段）
	rec.CreatedAt = existing.CreatedAt
	s.records[rec.EvalRunID] = rec
	return nil
}

// GetByID 拿单 record。
func (s *InMemoryEvalRunsStore) GetByID(ctx context.Context, id string) (EvalRunRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec, ok := s.records[id]
	if !ok {
		return EvalRunRecord{}, ErrEvalRunNotFound
	}
	return rec, nil
}

// ListRecent 列最近 N runs (按 StartedAt desc；filter.WorkspaceID 非空时过滤)。
func (s *InMemoryEvalRunsStore) ListRecent(ctx context.Context, filter EvalRunsListFilter) ([]EvalRunRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]EvalRunRecord, 0, len(s.records))
	for _, rec := range s.records {
		if filter.WorkspaceID != "" && rec.WorkspaceID != filter.WorkspaceID {
			continue
		}
		out = append(out, rec)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartedAt.After(out[j].StartedAt) })
	if filter.N > 0 && len(out) > filter.N {
		out = out[:filter.N]
	}
	return out, nil
}

var _ EvalRunsStore = (*InMemoryEvalRunsStore)(nil)
