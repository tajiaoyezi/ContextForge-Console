package store

// task-6.2 (ADR-003 D3) —— eval_runs store backend 选择（env opt-in；默认 InMemory）。
// 精确镜像 SelectMemoryOpsStore / SelectJobsStore：=pg 走独立 migDB 跑全量 migration.Up + 独立 store pool +
// fail-fast；默认 / 非 pg → InMemory（out-of-box 零 PG）。
// per-store env（CONSOLE_API_EVAL_RUNS_STORE，独立于 jobs / memory_ops）—— 用户决策 2026-05-30。

import (
	"context"
	"fmt"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store/migration"
)

// SelectEvalRunsStore 按 backend 选 EvalRunsStore：
//   - backend "pg" → OpenPool(dsn) + 全量 migration.Up + NewPgEvalRunsStore；任一失败返 error（fail-fast）
//   - backend "" / 非 "pg" → InMemoryEvalRunsStore（默认，不碰 DB），cleanup 为 no-op
//
// 返回 (store, cleanup, error)；cleanup 释放 pool（caller defer）。
func SelectEvalRunsStore(ctx context.Context, backend, dsn string) (EvalRunsStore, func(), error) {
	switch backend {
	case "pg":
		// migration 用独立短连接 —— golang-migrate m.Close() 会连带关掉传入的 *sql.DB，
		// 故不能复用为 store pool（否则 store 拿到已关连接）。
		migDB, err := OpenPool(ctx, dsn)
		if err != nil {
			return nil, nil, fmt.Errorf("SelectEvalRunsStore pg (migrate conn): %w", err)
		}
		merr := migration.Up(ctx, migDB, migration.MigrationsFS)
		_ = migDB.Close() // Up 成功时其内部 m.Close() 已关 migDB；失败路径此处兜底（double-close 无害）
		if merr != nil {
			return nil, nil, fmt.Errorf("SelectEvalRunsStore pg migrate: %w", merr)
		}
		// store 用独立 pool（独立生命周期，cleanup 释放）。
		db, err := OpenPool(ctx, dsn)
		if err != nil {
			return nil, nil, fmt.Errorf("SelectEvalRunsStore pg (store conn): %w", err)
		}
		return NewPgEvalRunsStore(db), func() { _ = db.Close() }, nil
	default:
		// "" 或未知值 → 默认 InMemory（out-of-box，零 PG）
		return NewInMemoryEvalRunsStore(), func() {}, nil
	}
}
