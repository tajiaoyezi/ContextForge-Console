package migration

// task-3.4 (issue #41) —— UpTo：应用 migration 直到 target 版本（up-only）。
//
// 动机：jobs pg 模式（jobs-only scope）只需 jobs 表（migration 0002）。用全量 Up() 会：
//   ① 应用 out-of-scope 的 0003 memory_ops / 0004 eval_runs（那两个 store 仍 InMemory）；
//   ② 撞上预存 bug —— 0001_init 建了占位表 eval_runs，0004 复用同名 → CREATE TABLE IF NOT
//      EXISTS 成 no-op，后续 CREATE INDEX(started_at) 在缺列占位表上失败（首次真 PG 全量
//      migrate 才暴露；单测用 fake driver）。该 bug 属 eval_runs/init migration（task-6.1/1.4），
//      非 jobs；本 task 用 UpTo(2) 规避，bug 留独立 issue 修。

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"

	"github.com/golang-migrate/migrate/v4"
)

// UpTo 把 schema 迁到 target 版本（含）。up-only：当前版本 >= target 则跳过（绝不向下迁）。
// dirty 状态返 error（R-dirty：上次 migrate 中断，须手动恢复）。
func UpTo(ctx context.Context, db *sql.DB, sources fs.FS, target uint) error {
	m, err := getMigrateInstance(db, sources)
	if err != nil {
		return err
	}
	defer m.Close()

	cur, dirty, verr := m.Version()
	switch {
	case verr == migrate.ErrNilVersion:
		// 全新库（无 migration 记录）→ 继续迁到 target
	case verr != nil:
		return verr
	case dirty:
		return fmt.Errorf("migration dirty at version %d — 须手动恢复（R-dirty）", cur)
	case cur >= target:
		return nil // 已在/超过 target，不向下迁
	}

	if err := m.Migrate(target); err != nil && err != migrate.ErrNoChange {
		return err
	}
	return nil
}
