package store

// task-6.2 (ADR-003 D3) —— EvalRunsStore 的 PostgreSQL 实现（v1.x；over *sql.DB / lib/pq）。
// RED 骨架：方法体未实现（返 error），GREEN 阶段填实。

import (
	"context"
	"database/sql"
	"errors"
)

// PgEvalRunsStore 是 EvalRunsStore 的 PostgreSQL 实现。
type PgEvalRunsStore struct {
	db *sql.DB
}

// 编译期断言：PgEvalRunsStore 满足 EvalRunsStore（与 InMemoryEvalRunsStore 同接口）。
var _ EvalRunsStore = (*PgEvalRunsStore)(nil)

// NewPgEvalRunsStore 建 store（db 由 caller OpenPool + migration.Up 后注入）。
func NewPgEvalRunsStore(db *sql.DB) *PgEvalRunsStore {
	return &PgEvalRunsStore{db: db}
}

func (s *PgEvalRunsStore) Record(ctx context.Context, rec EvalRunRecord) error {
	return errors.New("PgEvalRunsStore.Record: unimplemented")
}

func (s *PgEvalRunsStore) Update(ctx context.Context, rec EvalRunRecord) error {
	return errors.New("PgEvalRunsStore.Update: unimplemented")
}

func (s *PgEvalRunsStore) GetByID(ctx context.Context, id string) (EvalRunRecord, error) {
	return EvalRunRecord{}, errors.New("PgEvalRunsStore.GetByID: unimplemented")
}

func (s *PgEvalRunsStore) ListRecent(ctx context.Context, filter EvalRunsListFilter) ([]EvalRunRecord, error) {
	return nil, errors.New("PgEvalRunsStore.ListRecent: unimplemented")
}
