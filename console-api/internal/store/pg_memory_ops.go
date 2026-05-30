package store

// task-5.2 (ADR-003 D3) —— MemoryOpsStore 的 PostgreSQL 实现（v1.x；over *sql.DB / lib/pq）。
// RED 骨架：方法体未实现（返 error），GREEN 阶段填实。

import (
	"context"
	"database/sql"
	"errors"
)

// PgMemoryOpsStore 是 MemoryOpsStore 的 PostgreSQL 实现。
type PgMemoryOpsStore struct {
	db *sql.DB
}

// 编译期断言：PgMemoryOpsStore 满足 MemoryOpsStore（与 InMemoryMemoryOpsStore 同接口）。
var _ MemoryOpsStore = (*PgMemoryOpsStore)(nil)

// NewPgMemoryOpsStore 建 store（db 由 caller OpenPool + migration.Up 后注入）。
func NewPgMemoryOpsStore(db *sql.DB) *PgMemoryOpsStore {
	return &PgMemoryOpsStore{db: db}
}

func (s *PgMemoryOpsStore) Record(ctx context.Context, rec MemoryOpRecord) error {
	return errors.New("PgMemoryOpsStore.Record: unimplemented")
}

func (s *PgMemoryOpsStore) List(ctx context.Context, filter MemoryOpsFilter) ([]MemoryOpRecord, error) {
	return nil, errors.New("PgMemoryOpsStore.List: unimplemented")
}

func (s *PgMemoryOpsStore) GetByID(ctx context.Context, id string) (MemoryOpRecord, error) {
	return MemoryOpRecord{}, errors.New("PgMemoryOpsStore.GetByID: unimplemented")
}
