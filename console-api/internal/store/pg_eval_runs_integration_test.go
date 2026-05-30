//go:build integration

package store_test

// task-6.2 (ADR-003 D3) —— PgEvalRunsStore 集成测试（真 PG）。
// 既定惯例（task-3.4 / task-5.2）：//go:build integration + INTEGRATION_TEST=1 门 + DATABASE_URL/fallback DSN。
// 跑法：INTEGRATION_TEST=1 DATABASE_URL=postgres://console:console@localhost:5432/contextforge_console?sslmode=disable \
//        go test -tags=integration ./internal/store/...
// SCEN-6.2.1 覆盖 AC1（4 方法 round-trip + 3 JSONB + nullable finished_at + upsert/update + ListRecent）/ AC2（重启持久化）。
// 复用 pg_jobs_integration_test.go 的 dsnOrSkip / eqTimePtr + pg_memory_ops_integration_test.go 的 eqMemOpTime。

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store/migration"
)

func openMigratedEvalRunsDB(t *testing.T) *store.PgEvalRunsStore {
	t.Helper()
	ctx := context.Background()
	dsn := dsnOrSkip(t)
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
	if _, err := db.ExecContext(ctx, "TRUNCATE eval_runs"); err != nil {
		t.Fatalf("TRUNCATE eval_runs: %v", err)
	}
	return store.NewPgEvalRunsStore(db)
}

func sampleEvalRun(id, ws, status string, startedAt time.Time, finishedAt *time.Time, createdAt time.Time) store.EvalRunRecord {
	return store.EvalRunRecord{
		EvalRunID:      id,
		WorkspaceID:    ws,
		Status:         status,
		ConfigSnapshot: map[string]any{"k": float64(5), "model": "test-" + id}, // JSON 数字 round-trip 为 float64
		Metrics:        map[string]float64{"recall": 0.8, "precision": 0.9},
		CaseResults: []contractv1.CaseResult{
			{CaseID: "c1", Query: "q1", ExpectedChunks: []string{"a"}, ActualChunks: []string{"a", "b"}, Score: 0.75, Passed: true},
		},
		StartedAt:     startedAt,
		FinishedAt:    finishedAt,
		SchemaVersion: "v1",
		CreatedAt:     createdAt,
	}
}

func assertEvalRunEqual(t *testing.T, want, got store.EvalRunRecord) {
	t.Helper()
	if got.EvalRunID != want.EvalRunID {
		t.Errorf("EvalRunID: want %q got %q", want.EvalRunID, got.EvalRunID)
	}
	if got.WorkspaceID != want.WorkspaceID {
		t.Errorf("WorkspaceID: want %q got %q", want.WorkspaceID, got.WorkspaceID)
	}
	if got.Status != want.Status {
		t.Errorf("Status: want %q got %q", want.Status, got.Status)
	}
	if got.SchemaVersion != want.SchemaVersion {
		t.Errorf("SchemaVersion: want %q got %q", want.SchemaVersion, got.SchemaVersion)
	}
	if !reflect.DeepEqual(want.ConfigSnapshot, got.ConfigSnapshot) {
		t.Errorf("ConfigSnapshot JSONB round-trip 不等: want=%v got=%v", want.ConfigSnapshot, got.ConfigSnapshot)
	}
	if !reflect.DeepEqual(want.Metrics, got.Metrics) {
		t.Errorf("Metrics JSONB round-trip 不等: want=%v got=%v", want.Metrics, got.Metrics)
	}
	if !reflect.DeepEqual(want.CaseResults, got.CaseResults) {
		t.Errorf("CaseResults JSONB round-trip 不等: want=%+v got=%+v", want.CaseResults, got.CaseResults)
	}
	eqMemOpTime(t, "StartedAt", want.StartedAt, got.StartedAt)
	eqTimePtr(t, "FinishedAt", want.FinishedAt, got.FinishedAt)
}

func TestPgEvalRunsStoreIntegration(t *testing.T) {
	ctx := context.Background()
	pg := openMigratedEvalRunsDB(t)
	base := time.Date(2026, 5, 30, 10, 0, 0, 0, time.UTC)
	fin := base.Add(30 * time.Minute)

	// TEST-6.2.1: Record → GetByID 全字段一致（3 JSONB + 非 nil finished_at）+ GetByID 不存在
	t.Run("TEST-6.2.1: Record→GetByID 全字段 round-trip + 3 JSONB + finished_at", func(t *testing.T) {
		rec := sampleEvalRun("run-it-1", "ws-it-1", "succeeded", base, &fin, base)
		if err := pg.Record(ctx, rec); err != nil {
			t.Fatalf("Record: %v", err)
		}
		got, err := pg.GetByID(ctx, "run-it-1")
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		assertEvalRunEqual(t, rec, got)
		eqMemOpTime(t, "CreatedAt", rec.CreatedAt, got.CreatedAt)

		if _, err := pg.GetByID(ctx, "nope"); err != store.ErrEvalRunNotFound {
			t.Errorf("GetByID(missing) 应返 ErrEvalRunNotFound，实际 %v", err)
		}
	})

	// TEST-6.2.1b: Record upsert（二次覆盖，created_at 取新值）+ nil JSONB / nil finished_at（running）round-trip
	t.Run("TEST-6.2.1b: Record upsert（created_at 取新）+ nil JSONB / running finished_at", func(t *testing.T) {
		// 二次 Record 同 id：upsert 覆盖，created_at 取新值（与 InMemory 无条件覆盖等价）
		c1 := base
		c2 := base.Add(1 * time.Hour)
		_ = pg.Record(ctx, sampleEvalRun("run-up", "ws-up", "running", base, nil, c1))
		_ = pg.Record(ctx, sampleEvalRun("run-up", "ws-up", "succeeded", base, &fin, c2))
		got, err := pg.GetByID(ctx, "run-up")
		if err != nil {
			t.Fatalf("GetByID(run-up): %v", err)
		}
		if got.Status != "succeeded" {
			t.Errorf("upsert 后 Status 应 succeeded，实际 %q", got.Status)
		}
		eqMemOpTime(t, "CreatedAt(upsert 取新)", c2, got.CreatedAt)

		// nil JSONB（caller 不设 map/slice）+ nil finished_at（running）—— 与 InMemory 不规整 nil 等价
		nilRec := store.EvalRunRecord{
			EvalRunID: "run-nil", WorkspaceID: "ws-nil", Status: "running",
			StartedAt: base, FinishedAt: nil, SchemaVersion: "v1", CreatedAt: base,
		}
		if err := pg.Record(ctx, nilRec); err != nil {
			t.Fatalf("Record(nil JSONB): %v", err)
		}
		gotNil, err := pg.GetByID(ctx, "run-nil")
		if err != nil {
			t.Fatalf("GetByID(run-nil): %v", err)
		}
		if gotNil.FinishedAt != nil {
			t.Errorf("running run finished_at 应 nil，实际 %v", gotNil.FinishedAt)
		}
		if gotNil.ConfigSnapshot != nil || gotNil.Metrics != nil || gotNil.CaseResults != nil {
			t.Errorf("nil JSONB 应 round-trip 回 nil（InMemory 不规整）：cfg=%v metrics=%v cases=%v",
				gotNil.ConfigSnapshot, gotNil.Metrics, gotNil.CaseResults)
		}
	})

	// TEST-6.2.1c: Update 保留 created_at + Update 不存在 → ErrEvalRunNotFound
	t.Run("TEST-6.2.1c: Update 保留 created_at + missing→ErrEvalRunNotFound", func(t *testing.T) {
		origCreated := base
		_ = pg.Record(ctx, sampleEvalRun("run-upd", "ws-upd", "running", base, nil, origCreated))

		// Update：改 status/finished_at，传一个不同的 created_at —— 应被忽略（保留旧值）
		upd := sampleEvalRun("run-upd", "ws-upd", "succeeded", base, &fin, base.Add(99*time.Hour))
		if err := pg.Update(ctx, upd); err != nil {
			t.Fatalf("Update: %v", err)
		}
		got, err := pg.GetByID(ctx, "run-upd")
		if err != nil {
			t.Fatalf("GetByID(run-upd): %v", err)
		}
		if got.Status != "succeeded" {
			t.Errorf("Update 后 Status 应 succeeded，实际 %q", got.Status)
		}
		eqMemOpTime(t, "CreatedAt(Update 保留旧)", origCreated, got.CreatedAt)
		eqTimePtr(t, "FinishedAt(Update 后)", &fin, got.FinishedAt)

		// Update 不存在 id → ErrEvalRunNotFound（防 silent insert）
		missing := sampleEvalRun("run-ghost", "ws", "succeeded", base, &fin, base)
		if err := pg.Update(ctx, missing); err != store.ErrEvalRunNotFound {
			t.Errorf("Update(missing) 应返 ErrEvalRunNotFound，实际 %v", err)
		}
	})

	// TEST-6.2.1d: ListRecent started_at DESC + workspace_id 过滤 + N limit
	t.Run("TEST-6.2.1d: ListRecent started_at DESC + workspace 过滤 + N limit", func(t *testing.T) {
		pg2 := openMigratedEvalRunsDB(t) // TRUNCATE 重起
		s1 := base
		s2 := base.Add(1 * time.Hour)
		s3 := base.Add(2 * time.Hour)
		_ = pg2.Record(ctx, sampleEvalRun("r1", "ws-A", "succeeded", s1, &fin, base))
		_ = pg2.Record(ctx, sampleEvalRun("r2", "ws-A", "succeeded", s2, &fin, base))
		_ = pg2.Record(ctx, sampleEvalRun("r3", "ws-B", "succeeded", s3, &fin, base))

		// workspace 过滤 + started_at DESC（ws-A 两条，s2 较新在前）
		listA, err := pg2.ListRecent(ctx, store.EvalRunsListFilter{WorkspaceID: "ws-A"})
		if err != nil {
			t.Fatalf("ListRecent(ws-A): %v", err)
		}
		if len(listA) != 2 {
			t.Fatalf("ListRecent(ws-A) len: want 2 got %d", len(listA))
		}
		if listA[0].EvalRunID != "r2" || listA[1].EvalRunID != "r1" {
			t.Errorf("started_at DESC 顺序错: got [%s, %s]，want [r2, r1]", listA[0].EvalRunID, listA[1].EvalRunID)
		}

		// 全部 + N limit=2（最新 r3, r2）
		listN, err := pg2.ListRecent(ctx, store.EvalRunsListFilter{N: 2})
		if err != nil {
			t.Fatalf("ListRecent(N=2): %v", err)
		}
		if len(listN) != 2 || listN[0].EvalRunID != "r3" || listN[1].EvalRunID != "r2" {
			t.Errorf("N=2 started_at DESC 应 [r3, r2]，实际 %+v", listN)
		}

		// N<=0 不限（全 3 条）
		listAll, err := pg2.ListRecent(ctx, store.EvalRunsListFilter{N: 0})
		if err != nil {
			t.Fatalf("ListRecent(N=0): %v", err)
		}
		if len(listAll) != 3 {
			t.Errorf("N=0 应不限返全 3 条，实际 %d", len(listAll))
		}
	})

	// TEST-6.2.2: 重启持久化 —— 新 store 实例（同库）读旧 record 仍在（自包含）
	t.Run("TEST-6.2.2: 重启持久化（新 PgEvalRunsStore 实例读同库旧 record）", func(t *testing.T) {
		persist := sampleEvalRun("run-persist", "ws-persist", "succeeded", base, &fin, base)
		if err := pg.Record(ctx, persist); err != nil {
			t.Fatalf("Record(run-persist): %v", err)
		}
		dsn := dsnOrSkip(t)
		db2, err := store.OpenPool(ctx, dsn)
		if err != nil {
			t.Fatalf("OpenPool#2: %v", err)
		}
		defer db2.Close()
		pg2 := store.NewPgEvalRunsStore(db2)
		got, err := pg2.GetByID(ctx, "run-persist")
		if err != nil {
			t.Fatalf("新实例 GetByID(run-persist): %v（重启持久化失败）", err)
		}
		if got.EvalRunID != "run-persist" || got.Status != "succeeded" {
			t.Errorf("新实例读回不一致: %+v", got)
		}
	})
}
