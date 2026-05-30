package store

// task-3.4 (issue #41) —— jobs store backend 选择（env opt-in；默认 InMemory）。
// 用户决策 2026-05-30：默认 InMemory 不破 out-of-box；CONSOLE_API_JOBS_STORE=pg 切 PgJobsStore，
// PG 不可达 fail-fast（不静默回退）。

import (
	"context"
	"fmt"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store/migration"
)

// jobsMigrationVersion 是 jobs 表所在 migration 版本（0002_jobs）。jobs pg 模式只迁到此版本
// （up-only，UpTo）—— jobs-only scope 不应用 0003/0004（其 store 仍 InMemory），且规避 0004
// eval_runs 预存 migration bug（见 migration/upto.go 注释 + 本 task §10）。
const jobsMigrationVersion = 2

// SelectJobsStore 按 backend 选 JobsStore：
//   - backend "" / 非 "pg" → InMemoryJobsStore（默认，不碰 DB），cleanup 为 no-op
//   - backend "pg"        → OpenPool(dsn) + migration.Up + NewPgJobsStore；任一失败返 error（fail-fast）
// 返回 (store, cleanup, error)；cleanup 释放 pool（caller defer）。
func SelectJobsStore(ctx context.Context, backend, dsn string) (JobsStore, func(), error) {
	switch backend {
	case "pg":
		// migration 用独立短连接 —— golang-migrate m.Close() 会连带关掉传入的 *sql.DB，
		// 故不能复用为 store pool（否则 store 拿到已关连接）。
		migDB, err := OpenPool(ctx, dsn)
		if err != nil {
			return nil, nil, fmt.Errorf("SelectJobsStore pg (migrate conn): %w", err)
		}
		merr := migration.UpTo(ctx, migDB, migration.MigrationsFS, jobsMigrationVersion)
		_ = migDB.Close() // UpTo 成功时其内部已关；getMigrateInstance 失败时此处兜底（double-close 无害）
		if merr != nil {
			return nil, nil, fmt.Errorf("SelectJobsStore pg migrate: %w", merr)
		}
		// store 用独立 pool（独立生命周期，cleanup 释放）。
		db, err := OpenPool(ctx, dsn)
		if err != nil {
			return nil, nil, fmt.Errorf("SelectJobsStore pg (store conn): %w", err)
		}
		return NewPgJobsStore(db), func() { _ = db.Close() }, nil
	default:
		// "" 或未知值 → 默认 InMemory（out-of-box，零 PG）
		return NewInMemoryJobsStore(), func() {}, nil
	}
}
