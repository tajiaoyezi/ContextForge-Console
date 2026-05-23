// task-5.1 §5.3 — MemoryOpsStore + InMemoryMemoryOpsStore（v1.0 fallback）。
//
// D3（ADR-003）：每条 record 显式落 SchemaVersion="v1"，对齐 jobs 表 `schema_version`
// 列的同款 schema 演进约定；migration 0003_memory_ops.{up,down}.sql 已就位，
// v1.x 切 pgxMemoryOpsStore 留 issue 跟踪（同 task-3.1 InMemoryJobsStore 模式）。
//
// 线程安全：sync.RWMutex 守护 records map（读 RLock / 写 Lock）。
//
// 仅暴露 v1.0 必需的 3 方法（Record / List / GetByID）；不暴露 Delete / Update
// （memory_ops 表设计为 append-only audit log — 即使 memory 本身被 soft-delete
// 后被 30 天 TTL 物理清理，operation history 依旧保留，为审计 trace 兜底）。
package store

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"
)

// ErrMemoryOpNotFound 是 MemoryOpsStore 操作返的标准"未找到"错误（handler 据此
// 映射 HTTP 404）。
var ErrMemoryOpNotFound = errors.New("memory op not found")

// MemoryOpRecord 是 memory_ops 表行的领域 record（内部表示；handler 层经
// contractv1.MemoryOperation 暴露给前端）。
type MemoryOpRecord struct {
	// ID 唯一标识（v1.0 InMemory 用 fmt.Sprintf("memop-%d", nextID)；v1.x PG
	// 用 UUID v7 + 单调时间戳）。
	ID string
	// MemoryID 目标 memory 的 ID（contractv1.MemoryItem.MemoryID）。
	MemoryID string
	// OpType 操作类型：pin / deprecate / soft_delete（migration CHECK 约束同款）。
	OpType string
	// Actor 操作主体（v1.0 = "console-local"；v1.x 多用户场景为 user/agent ID）。
	Actor string
	// CreatedAt 操作时间（store 层 time.Now() 兜底；caller 传 zero 自动填）。
	CreatedAt time.Time
	// SchemaVersion v1.0 固定 "v1"（service 层显式注入；store 不再二次默认）。
	SchemaVersion string
	// Metadata 扩展位（v1.0 默认空 map；不绑死 Core 内部 schema，D1）。
	Metadata map[string]any
}

// MemoryOpsFilter ListOperationHistory 入参 filter（service 层 HistoryFilter →
// 转 store 层 MemoryOpsFilter 直传）。
type MemoryOpsFilter struct {
	// MemoryID 限定单 memory（空 → 不过滤）。
	MemoryID string
	// OpType 限定操作类型（pin / deprecate / soft_delete；空 → 不过滤）。
	OpType string
	// Since/Until 时间窗口（半开区间 [Since, Until)；nil 视为不限）。
	Since *time.Time
	Until *time.Time
	// Limit 上限（默认 50；上限 200；0 / 负数 → 默认 50）。
	Limit int
}

// MemoryOpsStore 是 memory_ops 持久化 repository（task-5.1 §3 模块）。
//
// 实现：v1.0 InMemoryMemoryOpsStore（本文件）；v1.x pgxMemoryOpsStore（PG pool
// 暴露后实装，migration 0003_memory_ops.{up,down}.sql 已就位）。
type MemoryOpsStore interface {
	// Record 写新 record；ID 重复返 error（业务唯一约束在 PG 层 PK）。
	Record(ctx context.Context, rec MemoryOpRecord) error
	// List 按 filter 返 records（按 CreatedAt 倒序，最新在前）。
	List(ctx context.Context, filter MemoryOpsFilter) ([]MemoryOpRecord, error)
	// GetByID 取 record；不存在返 ErrMemoryOpNotFound。
	GetByID(ctx context.Context, id string) (MemoryOpRecord, error)
}

// InMemoryMemoryOpsStore 是 MemoryOpsStore 的进程内单例实现（v1.0 fallback；
// v1.x 切 pgxMemoryOpsStore，migration 0003 已就位）。
//
// 线程安全：sync.RWMutex 守护 records map。读 RLock；写 Lock。
type InMemoryMemoryOpsStore struct {
	mu      sync.RWMutex
	records map[string]MemoryOpRecord // by ID
}

// NewInMemoryMemoryOpsStore 建 in-memory store（生产 main.go + 单测共用）。
func NewInMemoryMemoryOpsStore() *InMemoryMemoryOpsStore {
	return &InMemoryMemoryOpsStore{records: map[string]MemoryOpRecord{}}
}

// Record 写新 record。ID 重复返 error；CreatedAt 零值由 store 填 time.Now()。
//
// reviewer PR #47 n-8 fix — SchemaVersion 防御兜底：caller 忘设字段时 store 自动
// 填 "v1"，对齐 migration `DEFAULT 'v1' NOT NULL` 同款约定（防未来其他 caller 忘字段
// 破坏 AC5 — operation record 必带 schema_version）。
func (s *InMemoryMemoryOpsStore) Record(ctx context.Context, rec MemoryOpRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.records[rec.ID]; exists {
		return errors.New("memory op already exists: " + rec.ID)
	}
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = time.Now()
	}
	if rec.Metadata == nil {
		rec.Metadata = map[string]any{}
	}
	if rec.SchemaVersion == "" {
		rec.SchemaVersion = "v1"
	}
	s.records[rec.ID] = rec
	return nil
}

// List 按 filter 返 records（按 CreatedAt 倒序）。Limit 默认 50；上限 200。
func (s *InMemoryMemoryOpsStore) List(ctx context.Context, filter MemoryOpsFilter) ([]MemoryOpRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	matched := make([]MemoryOpRecord, 0, len(s.records))
	for _, r := range s.records {
		if filter.MemoryID != "" && r.MemoryID != filter.MemoryID {
			continue
		}
		if filter.OpType != "" && r.OpType != filter.OpType {
			continue
		}
		if filter.Since != nil && r.CreatedAt.Before(*filter.Since) {
			continue
		}
		if filter.Until != nil && !r.CreatedAt.Before(*filter.Until) {
			// 半开 [Since, Until) — 等于 Until 也排除
			continue
		}
		matched = append(matched, r)
	}

	// 按 CreatedAt 倒序（最新在前；稳定排序）
	sort.SliceStable(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	if len(matched) > limit {
		matched = matched[:limit]
	}
	return matched, nil
}

// GetByID 取 record。
func (s *InMemoryMemoryOpsStore) GetByID(ctx context.Context, id string) (MemoryOpRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.records[id]
	if !ok {
		return MemoryOpRecord{}, ErrMemoryOpNotFound
	}
	return r, nil
}

// 编译期断言：InMemoryMemoryOpsStore 满足 MemoryOpsStore 接口。
var _ MemoryOpsStore = (*InMemoryMemoryOpsStore)(nil)
