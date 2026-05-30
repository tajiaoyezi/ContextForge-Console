//go:build integration

package store_test

// task-5.2 (ADR-003 D3) —— PgMemoryOpsStore 集成测试（真 PG）。
// 既定惯例（task-3.4 / task-7.3）：//go:build integration + INTEGRATION_TEST=1 门 + DATABASE_URL/fallback DSN；
// CI 默认不跑（无 PG service）。跑法（需 docker PG，见 spec §8 R-dsn-port）：
//   INTEGRATION_TEST=1 DATABASE_URL=postgres://console:console@localhost:5432/contextforge_console?sslmode=disable \
//     go test -tags=integration ./internal/store/...
// SCEN-5.2.1 覆盖 AC1（3 方法 round-trip 全字段一致 + metadata JSONB + List 过滤/排序/limit）/ AC2（重启持久化）。
// 复用 pg_jobs_integration_test.go 的 dsnOrSkip（同 package store_test，同 build tag）。

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store/migration"
)

func openMigratedMemOpsDB(t *testing.T) *store.PgMemoryOpsStore {
	t.Helper()
	ctx := context.Background()
	dsn := dsnOrSkip(t)
	// migration 用独立短连接（golang-migrate m.Close() 会关之；与 SelectMemoryOpsStore 同款）。
	migDB, err := store.OpenPool(ctx, dsn)
	if err != nil {
		t.Fatalf("OpenPool(migrate): %v", err)
	}
	merr := migration.Up(ctx, migDB, migration.MigrationsFS)
	_ = migDB.Close()
	if merr != nil {
		t.Fatalf("migration.Up: %v", merr)
	}
	db, err := store.OpenPool(ctx, dsn)
	if err != nil {
		t.Fatalf("OpenPool(store): %v", err)
	}
	t.Cleanup(func() { db.Close() })
	// 干净起点（本集成测试独占测试库）
	if _, err := db.ExecContext(ctx, "TRUNCATE memory_ops"); err != nil {
		t.Fatalf("TRUNCATE memory_ops: %v", err)
	}
	return store.NewPgMemoryOpsStore(db)
}

func sampleMemOp(id, memID, opType string, createdAt time.Time) store.MemoryOpRecord {
	return store.MemoryOpRecord{
		ID:            id,
		MemoryID:      memID,
		OpType:        opType,
		Actor:         "console-local",
		CreatedAt:     createdAt,
		SchemaVersion: "v1",
		// JSON 数字 round-trip 为 float64 —— sample 用 float64 便于 DeepEqual 比对
		Metadata: map[string]any{"reason": "test-" + id, "n": float64(42)},
	}
}

func eqMemOpTime(t *testing.T, field string, want, got time.Time) {
	t.Helper()
	if !want.UTC().Truncate(time.Microsecond).Equal(got.UTC().Truncate(time.Microsecond)) {
		t.Errorf("%s 不等: want=%v got=%v", field, want.UTC(), got.UTC())
	}
}

func assertMemOpEqual(t *testing.T, want, got store.MemoryOpRecord) {
	t.Helper()
	if got.ID != want.ID {
		t.Errorf("ID: want %q got %q", want.ID, got.ID)
	}
	if got.MemoryID != want.MemoryID {
		t.Errorf("MemoryID: want %q got %q", want.MemoryID, got.MemoryID)
	}
	if got.OpType != want.OpType {
		t.Errorf("OpType: want %q got %q", want.OpType, got.OpType)
	}
	if got.Actor != want.Actor {
		t.Errorf("Actor: want %q got %q", want.Actor, got.Actor)
	}
	if got.SchemaVersion != want.SchemaVersion {
		t.Errorf("SchemaVersion: want %q got %q", want.SchemaVersion, got.SchemaVersion)
	}
	eqMemOpTime(t, "CreatedAt", want.CreatedAt, got.CreatedAt)
	if got.Metadata == nil {
		t.Errorf("Metadata 应非 nil（InMemory 同款：nil→{}）")
	}
	if !reflect.DeepEqual(want.Metadata, got.Metadata) {
		t.Errorf("Metadata JSONB round-trip 不等: want=%v got=%v", want.Metadata, got.Metadata)
	}
}

func TestPgMemoryOpsStoreIntegration(t *testing.T) {
	ctx := context.Background()
	pg := openMigratedMemOpsDB(t)
	base := time.Date(2026, 5, 30, 10, 0, 0, 0, time.UTC)

	// TEST-5.2.1: Record → GetByID 全字段一致（含 metadata JSONB round-trip）
	t.Run("TEST-5.2.1: Record→GetByID 全字段 round-trip + metadata JSONB", func(t *testing.T) {
		rec := sampleMemOp("memop-it-1", "mem-it-1", "pin", base)
		if err := pg.Record(ctx, rec); err != nil {
			t.Fatalf("Record: %v", err)
		}
		got, err := pg.GetByID(ctx, "memop-it-1")
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		assertMemOpEqual(t, rec, got)

		// GetByID 不存在 → ErrMemoryOpNotFound
		if _, err := pg.GetByID(ctx, "nope"); err != store.ErrMemoryOpNotFound {
			t.Errorf("GetByID(missing) 应返 ErrMemoryOpNotFound，实际 %v", err)
		}
	})

	// TEST-5.2.1: Record 防御默认（零值 CreatedAt→now / nil Metadata→{} / 空 SchemaVersion→v1）
	t.Run("TEST-5.2.1b: Record 防御默认（与 InMemory 等价）", func(t *testing.T) {
		rec := store.MemoryOpRecord{ID: "memop-defaults", MemoryID: "mem-d", OpType: "deprecate", Actor: "console-local"}
		if err := pg.Record(ctx, rec); err != nil {
			t.Fatalf("Record(defaults): %v", err)
		}
		got, err := pg.GetByID(ctx, "memop-defaults")
		if err != nil {
			t.Fatalf("GetByID(defaults): %v", err)
		}
		if got.SchemaVersion != "v1" {
			t.Errorf("SchemaVersion 默认应 v1，实际 %q", got.SchemaVersion)
		}
		if got.Metadata == nil {
			t.Errorf("Metadata 默认应非 nil 空 map")
		}
		if got.CreatedAt.IsZero() {
			t.Errorf("CreatedAt 零值应由 store 填实，实际 zero")
		}

		// PK 冲突 → error（仅校验返 error，不校验 message）
		if err := pg.Record(ctx, rec); err == nil {
			t.Errorf("Record 同 ID 应返 error（PK 冲突）")
		}
	})

	// TEST-5.2.1: List 过滤（memory_id / op_type / since-until 半开）+ created_at DESC + limit
	t.Run("TEST-5.2.1c: List 过滤 + created_at DESC + limit", func(t *testing.T) {
		// 干净库重起（独立 sub-store 同库 TRUNCATE）
		pg2 := openMigratedMemOpsDB(t)
		t1 := base
		t2 := base.Add(1 * time.Hour)
		t3 := base.Add(2 * time.Hour)
		_ = pg2.Record(ctx, sampleMemOp("op-a", "mem-X", "pin", t1))
		_ = pg2.Record(ctx, sampleMemOp("op-b", "mem-X", "deprecate", t2))
		_ = pg2.Record(ctx, sampleMemOp("op-c", "mem-Y", "pin", t3))

		// memory_id 过滤 + created_at DESC（mem-X 两条，后建 op-b 在前）
		byMem, err := pg2.List(ctx, store.MemoryOpsFilter{MemoryID: "mem-X"})
		if err != nil {
			t.Fatalf("List(mem-X): %v", err)
		}
		if len(byMem) != 2 {
			t.Fatalf("List(mem-X) len: want 2 got %d", len(byMem))
		}
		if byMem[0].ID != "op-b" || byMem[1].ID != "op-a" {
			t.Errorf("created_at DESC 顺序错: got [%s, %s]，want [op-b, op-a]", byMem[0].ID, byMem[1].ID)
		}

		// op_type 过滤
		byType, err := pg2.List(ctx, store.MemoryOpsFilter{OpType: "pin"})
		if err != nil {
			t.Fatalf("List(pin): %v", err)
		}
		if len(byType) != 2 {
			t.Errorf("List(op_type=pin) len: want 2 (op-a, op-c) got %d", len(byType))
		}

		// 半开时间窗 [t2, t3)：含 t2（op-b）排除 t3（op-c）
		until := t3
		win, err := pg2.List(ctx, store.MemoryOpsFilter{Since: &t2, Until: &until})
		if err != nil {
			t.Fatalf("List(window): %v", err)
		}
		if len(win) != 1 || win[0].ID != "op-b" {
			t.Errorf("半开窗 [t2,t3) 应只含 op-b，实际 %+v", win)
		}

		// limit
		lim, err := pg2.List(ctx, store.MemoryOpsFilter{Limit: 1})
		if err != nil {
			t.Fatalf("List(limit=1): %v", err)
		}
		if len(lim) != 1 || lim[0].ID != "op-c" {
			t.Errorf("limit=1 应返最新 op-c，实际 %+v", lim)
		}
	})

	// TEST-5.2.2: 重启持久化 —— 新 store 实例（同库）读旧 record 仍在。
	// 自包含：先经 pg 落一条本测试专属 record（前面 TEST-5.2.1c 的 TRUNCATE 已清库），
	// 再用全新连接 / 全新 store 实例（模拟进程重启）读回。
	t.Run("TEST-5.2.2: 重启持久化（新 PgMemoryOpsStore 实例读同库旧 record）", func(t *testing.T) {
		persist := sampleMemOp("memop-persist", "mem-persist", "soft_delete", base)
		if err := pg.Record(ctx, persist); err != nil {
			t.Fatalf("Record(memop-persist): %v", err)
		}
		dsn := dsnOrSkip(t)
		db2, err := store.OpenPool(ctx, dsn)
		if err != nil {
			t.Fatalf("OpenPool#2: %v", err)
		}
		defer db2.Close()
		pg2 := store.NewPgMemoryOpsStore(db2)
		got, err := pg2.GetByID(ctx, "memop-persist")
		if err != nil {
			t.Fatalf("新实例 GetByID(memop-persist): %v（重启持久化失败）", err)
		}
		if got.ID != "memop-persist" || got.OpType != "soft_delete" {
			t.Errorf("新实例读回不一致: %+v", got)
		}
	})
}
