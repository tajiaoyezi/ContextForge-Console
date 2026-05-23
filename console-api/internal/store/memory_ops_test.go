// task-5.1 §6 — store/memory_ops_test.go 覆盖 MemoryOpsStore interface 3 方法
// + InMemoryMemoryOpsStore impl + ErrMemoryOpNotFound sentinel + filter 行为
// （MemoryID / OpType / Since / Until / Limit 默认 50 上限 200 倒序）。
package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
)

func mkRec(id, memID, op, actor string, ts time.Time) store.MemoryOpRecord {
	return store.MemoryOpRecord{
		ID:            id,
		MemoryID:      memID,
		OpType:        op,
		Actor:         actor,
		CreatedAt:     ts,
		SchemaVersion: "v1",
		Metadata:      map[string]any{},
	}
}

// TEST-5.1-store-1: Record + GetByID 基本写入 + 读取。
func TestInMemoryMemoryOpsStore_RecordAndGetByID(t *testing.T) {
	s := store.NewInMemoryMemoryOpsStore()
	ctx := context.Background()

	rec := mkRec("memop-1", "mem-1", "pin", "console-local", time.Now())
	if err := s.Record(ctx, rec); err != nil {
		t.Fatalf("Record err: %v", err)
	}

	got, err := s.GetByID(ctx, "memop-1")
	if err != nil {
		t.Fatalf("GetByID err: %v", err)
	}
	if got.ID != "memop-1" || got.MemoryID != "mem-1" || got.OpType != "pin" {
		t.Fatalf("got=%+v", got)
	}
	if got.SchemaVersion != "v1" {
		t.Fatalf("SchemaVersion=%q want v1", got.SchemaVersion)
	}
}

// TEST-store-memory_ops.4 (reviewer PR #47 n-8 fix): Record 防御兜底 — caller 忘记
// 设 SchemaVersion 时，store.Record 自动填 "v1"，对齐 jobs 表 migration `DEFAULT 'v1'`
// 同款约定（防未来其他 caller 忘字段破 AC5）。
func TestInMemoryMemoryOpsStore_RecordSchemaVersionDefault(t *testing.T) {
	s := store.NewInMemoryMemoryOpsStore()
	ctx := context.Background()

	rec := store.MemoryOpRecord{
		ID:        "memop-no-sv",
		MemoryID:  "mem-1",
		OpType:    "pin",
		Actor:     "console-local",
		CreatedAt: time.Now(),
		// SchemaVersion intentionally empty — store must default to "v1"
		Metadata: map[string]any{},
	}
	if err := s.Record(ctx, rec); err != nil {
		t.Fatalf("Record err: %v", err)
	}

	got, err := s.GetByID(ctx, "memop-no-sv")
	if err != nil {
		t.Fatalf("GetByID err: %v", err)
	}
	if got.SchemaVersion != "v1" {
		t.Fatalf("SchemaVersion=%q want v1 (store should default empty → v1)", got.SchemaVersion)
	}
}

// TEST-5.1-store-2: GetByID 不存在返 ErrMemoryOpNotFound。
func TestInMemoryMemoryOpsStore_NotFound(t *testing.T) {
	s := store.NewInMemoryMemoryOpsStore()
	_, err := s.GetByID(context.Background(), "missing")
	if !errors.Is(err, store.ErrMemoryOpNotFound) {
		t.Fatalf("err=%v, want ErrMemoryOpNotFound", err)
	}
}

// TEST-5.1-store-3: Record 重复 ID 返错。
func TestInMemoryMemoryOpsStore_DuplicateID(t *testing.T) {
	s := store.NewInMemoryMemoryOpsStore()
	ctx := context.Background()
	rec := mkRec("memop-1", "mem-1", "pin", "actor", time.Now())
	if err := s.Record(ctx, rec); err != nil {
		t.Fatal(err)
	}
	if err := s.Record(ctx, rec); err == nil {
		t.Fatal("重复 ID 应返错")
	}
}

// TEST-5.1-store-4: List filter MemoryID / OpType。
func TestInMemoryMemoryOpsStore_ListFilter(t *testing.T) {
	s := store.NewInMemoryMemoryOpsStore()
	ctx := context.Background()
	base := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)

	recs := []store.MemoryOpRecord{
		mkRec("memop-1", "mem-A", "pin", "u", base),
		mkRec("memop-2", "mem-A", "deprecate", "u", base.Add(time.Minute)),
		mkRec("memop-3", "mem-B", "pin", "u", base.Add(2*time.Minute)),
		mkRec("memop-4", "mem-A", "soft_delete", "u", base.Add(3*time.Minute)),
	}
	for _, r := range recs {
		if err := s.Record(ctx, r); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("filter MemoryID=mem-A → 3 records", func(t *testing.T) {
		out, err := s.List(ctx, store.MemoryOpsFilter{MemoryID: "mem-A"})
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 3 {
			t.Fatalf("len=%d want 3 (records=%+v)", len(out), out)
		}
	})

	t.Run("filter OpType=pin → 2 records", func(t *testing.T) {
		out, err := s.List(ctx, store.MemoryOpsFilter{OpType: "pin"})
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 2 {
			t.Fatalf("len=%d want 2", len(out))
		}
	})

	t.Run("filter MemoryID + OpType → 1 record", func(t *testing.T) {
		out, err := s.List(ctx, store.MemoryOpsFilter{MemoryID: "mem-A", OpType: "pin"})
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 1 || out[0].ID != "memop-1" {
			t.Fatalf("got %+v", out)
		}
	})

	t.Run("CreatedAt 倒序（最新在前）", func(t *testing.T) {
		out, err := s.List(ctx, store.MemoryOpsFilter{})
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 4 {
			t.Fatalf("len=%d want 4", len(out))
		}
		// 倒序：最新 memop-4 在前
		if out[0].ID != "memop-4" || out[3].ID != "memop-1" {
			t.Fatalf("order=%v %v %v %v", out[0].ID, out[1].ID, out[2].ID, out[3].ID)
		}
	})

	t.Run("filter Since=base+90s → 含 memop-3 / memop-4 仅 2 条", func(t *testing.T) {
		since := base.Add(90 * time.Second)
		out, err := s.List(ctx, store.MemoryOpsFilter{Since: &since})
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 2 {
			t.Fatalf("len=%d want 2", len(out))
		}
	})

	t.Run("filter Until=base+150s 半开 → 含 memop-1 / memop-2 / memop-3 (0/60/120s 都 <150) 3 条", func(t *testing.T) {
		until := base.Add(150 * time.Second)
		out, err := s.List(ctx, store.MemoryOpsFilter{Until: &until})
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 3 {
			t.Fatalf("len=%d want 3 (records=%+v)", len(out), out)
		}
	})

	t.Run("filter Until=base+120s 半开 → 不含 memop-3 (120s == Until 排除)", func(t *testing.T) {
		until := base.Add(120 * time.Second)
		out, err := s.List(ctx, store.MemoryOpsFilter{Until: &until})
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 2 {
			t.Fatalf("len=%d want 2 (Until 半开 should exclude memop-3 at 120s)", len(out))
		}
	})
}

// TEST-5.1-store-5: List Limit 默认 50 / 上限 200 / 自定义。
func TestInMemoryMemoryOpsStore_ListLimit(t *testing.T) {
	s := store.NewInMemoryMemoryOpsStore()
	ctx := context.Background()
	base := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)

	// 写 60 条
	for i := 0; i < 60; i++ {
		rec := mkRec(
			"memop-"+strconvI(i),
			"mem-X",
			"pin",
			"u",
			base.Add(time.Duration(i)*time.Second),
		)
		if err := s.Record(ctx, rec); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("默认 Limit=0 → 取 50 条", func(t *testing.T) {
		out, err := s.List(ctx, store.MemoryOpsFilter{})
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 50 {
			t.Fatalf("len=%d want 50", len(out))
		}
	})

	t.Run("Limit=10 → 取 10 条", func(t *testing.T) {
		out, err := s.List(ctx, store.MemoryOpsFilter{Limit: 10})
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 10 {
			t.Fatalf("len=%d want 10", len(out))
		}
	})

	t.Run("Limit=500 → 上限 200（但只有 60 条，应返 60）", func(t *testing.T) {
		out, err := s.List(ctx, store.MemoryOpsFilter{Limit: 500})
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 60 {
			t.Fatalf("len=%d want 60", len(out))
		}
	})
}

// strconvI 是一个最小内联 strconv.Itoa 替身，避免本测试文件 import strconv 引入
// 额外依赖噪声（package store_test 已 import 5 个）。
func strconvI(i int) string {
	if i == 0 {
		return "0"
	}
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	var buf [20]byte
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}
