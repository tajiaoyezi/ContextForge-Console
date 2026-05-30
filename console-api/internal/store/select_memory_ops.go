package store

// task-5.2 (ADR-003 D3) —— memory_ops store backend 选择（env opt-in；默认 InMemory）。
// 精确镜像 SelectJobsStore（task-3.4）：=pg 走独立 migDB 跑全量 migration.Up + 独立 store pool +
// fail-fast；默认 / 非 pg → InMemory（out-of-box 零 PG）。
// per-store env（CONSOLE_API_MEMORY_OPS_STORE，独立于 jobs 的 CONSOLE_API_JOBS_STORE）——
// 用户决策 2026-05-30：per-store 开关，不引入统一开关 / 不 retrofit jobs。

import (
	"context"
	"fmt"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store/migration"
)

// SelectMemoryOpsStore 按 backend 选 MemoryOpsStore：
//   - backend "pg" → OpenPool(dsn) + 全量 migration.Up + NewPgMemoryOpsStore；任一失败返 error（fail-fast）
//   - backend "" / 非 "pg" → InMemoryMemoryOpsStore（默认，不碰 DB），cleanup 为 no-op
//
// 返回 (store, cleanup, error)；cleanup 释放 pool（caller defer）。
// task-1.6：0001 占位 eval_runs collision 已修，全量 migration.Up（0001→latest）在真 PG 干净。
func SelectMemoryOpsStore(ctx context.Context, backend, dsn string) (MemoryOpsStore, func(), error) {
	switch backend {
	case "pg":
		// migration 用独立短连接 —— golang-migrate m.Close() 会连带关掉传入的 *sql.DB，
		// 故不能复用为 store pool（否则 store 拿到已关连接）。
		migDB, err := OpenPool(ctx, dsn)
		if err != nil {
			return nil, nil, fmt.Errorf("SelectMemoryOpsStore pg (migrate conn): %w", err)
		}
		merr := migration.Up(ctx, migDB, migration.MigrationsFS)
		_ = migDB.Close() // Up 成功时其内部 m.Close() 已关 migDB；失败路径此处兜底（double-close 无害）
		if merr != nil {
			return nil, nil, fmt.Errorf("SelectMemoryOpsStore pg migrate: %w", merr)
		}
		// store 用独立 pool（独立生命周期，cleanup 释放）。
		db, err := OpenPool(ctx, dsn)
		if err != nil {
			return nil, nil, fmt.Errorf("SelectMemoryOpsStore pg (store conn): %w", err)
		}
		return NewPgMemoryOpsStore(db), func() { _ = db.Close() }, nil
	default:
		// "" 或未知值 → 默认 InMemory（out-of-box，零 PG）
		return NewInMemoryMemoryOpsStore(), func() {}, nil
	}
}
