package store

// task-3.4 (issue #41) —— jobs store backend 选择（env opt-in；默认 InMemory）。
// 用户决策 2026-05-30：默认 InMemory 不破 out-of-box；CONSOLE_API_JOBS_STORE=pg 切 PgJobsStore，
// PG 不可达 fail-fast（不静默回退）。

import (
	"context"
	"errors"
)

// SelectJobsStore 按 backend 选 JobsStore：
//   - backend "" / 非 "pg" → InMemoryJobsStore（默认，不碰 DB），cleanup 为 no-op
//   - backend "pg"        → OpenPool(dsn) + migration.Up + NewPgJobsStore；任一失败返 error（fail-fast）
// 返回 (store, cleanup, error)；cleanup 释放 pool（caller defer）。
func SelectJobsStore(ctx context.Context, backend, dsn string) (JobsStore, func(), error) {
	return nil, nil, errors.New("SelectJobsStore unimplemented") // RED：GREEN 阶段填
}
