//go:build integration

package store_test

// task-1.6 —— 全量 migration.Up（0001→latest）在真 PG 干净的集成测试。
// SCEN-1.6.1 / TEST-1.6.2（AC2）：验 0001 collision 修复后全链 migrate 成功、真实表就位、
// 死占位表（index_jobs/memory_operations）不存在。
// 跑法（需 docker PG）：
//   INTEGRATION_TEST=1 DATABASE_URL=postgres://console:console@localhost:5432/contextforge_console?sslmode=disable \
//     go test -tags=integration ./internal/store/ -run TestMigrationFullChain

import (
	"context"
	"testing"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store/migration"
)

func TestMigrationFullChain(t *testing.T) {
	ctx := context.Background()
	dsn := dsnOrSkip(t) // 复用 pg_jobs_integration_test.go 的 INTEGRATION_TEST 门 + DSN fallback

	// 独立短连接跑全量 Up（m.Close 会关之）。
	migDB, err := store.OpenPool(ctx, dsn)
	if err != nil {
		t.Fatalf("OpenPool(migrate): %v", err)
	}
	merr := migration.Up(ctx, migDB, migration.MigrationsFS)
	_ = migDB.Close()
	if merr != nil {
		t.Fatalf("全量 migration.Up 失败（0001 collision 应已修）: %v", merr)
	}

	db, err := store.OpenPool(ctx, dsn)
	if err != nil {
		t.Fatalf("OpenPool(assert): %v", err)
	}
	defer db.Close()

	tableExists := func(name string) bool {
		var n int
		if err := db.QueryRowContext(ctx,
			"SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_name=$1", name,
		).Scan(&n); err != nil {
			t.Fatalf("query table %q: %v", name, err) // 不吞错：query 失败不得伪装成"表不存在"
		}
		return n > 0
	}
	columnExists := func(table, col string) bool {
		var n int
		if err := db.QueryRowContext(ctx,
			"SELECT count(*) FROM information_schema.columns WHERE table_schema='public' AND table_name=$1 AND column_name=$2", table, col,
		).Scan(&n); err != nil {
			t.Fatalf("query column %q.%q: %v", table, col, err)
		}
		return n > 0
	}

	// AC2：真实域表 + 基础表就位
	for _, tbl := range []string{"console_meta", "workspaces", "jobs", "memory_ops", "eval_runs"} {
		if !tableExists(tbl) {
			t.Errorf("期望表 %q 存在（全量 migrate 后）", tbl)
		}
	}
	// AC2：真实 eval_runs（0004 schema，含 started_at）—— 证明撞名占位表已消、0004 真正生效
	if !columnExists("eval_runs", "started_at") {
		t.Error("eval_runs 缺 started_at 列 —— 0004 真实表未生效（仍是 0001 占位表？collision 未修）")
	}
	// AC2：死占位表不存在
	for _, tbl := range []string{"index_jobs", "memory_operations"} {
		if tableExists(tbl) {
			t.Errorf("死占位表 %q 不应存在（task-1.6 已从 0001 删）", tbl)
		}
	}
}
