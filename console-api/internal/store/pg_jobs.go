package store

// task-3.4 (issue #41) —— JobsStore 的 PostgreSQL 实现（v1.x；over *sql.DB / lib/pq）。
// 语义与 InMemoryJobsStore 等价（ErrJobNotFound / 分页 / created_at DESC / 时间戳）。
// SQL 枚举 0002_jobs 全列（metadata/schema_version 列无 JobRecord 字段 → insert 取默认、select 不取）。

import (
	"context"
	"database/sql"
	"time"
)

// PgJobsStore 是 JobsStore 的 PostgreSQL 实现。
type PgJobsStore struct {
	db *sql.DB
}

// 编译期断言：PgJobsStore 满足 JobsStore（与 InMemoryJobsStore 同接口）。
var _ JobsStore = (*PgJobsStore)(nil)

// NewPgJobsStore 建 store（db 由 caller OpenPool + migration.Up 后注入）。
func NewPgJobsStore(db *sql.DB) *PgJobsStore {
	return &PgJobsStore{db: db}
}

// RED 骨架：8 方法 panic 未实现（GREEN 阶段填；集成测试经 -tags=integration 验，不进 CI）。

func (s *PgJobsStore) Create(ctx context.Context, r JobRecord) error {
	panic("PgJobsStore.Create unimplemented")
}

func (s *PgJobsStore) GetByID(ctx context.Context, id string) (JobRecord, error) {
	panic("PgJobsStore.GetByID unimplemented")
}

func (s *PgJobsStore) UpdateStatus(ctx context.Context, id, status string) error {
	panic("PgJobsStore.UpdateStatus unimplemented")
}

func (s *PgJobsStore) UpdateHeartbeat(ctx context.Context, id string, t time.Time) error {
	panic("PgJobsStore.UpdateHeartbeat unimplemented")
}

func (s *PgJobsStore) UpdateSync(ctx context.Context, id string, syncErr string, syncedAt time.Time) error {
	panic("PgJobsStore.UpdateSync unimplemented")
}

func (s *PgJobsStore) SetRetryOf(ctx context.Context, id, originalJobID string) error {
	panic("PgJobsStore.SetRetryOf unimplemented")
}

func (s *PgJobsStore) List(ctx context.Context, filter JobsListFilter) ([]JobRecord, int, error) {
	panic("PgJobsStore.List unimplemented")
}

func (s *PgJobsStore) ListByStatus(ctx context.Context, statuses []string) ([]JobRecord, error) {
	panic("PgJobsStore.ListByStatus unimplemented")
}
