//go:build integration

package store_test

// task-3.4 (issue #41) —— PgJobsStore 集成测试（真 PG）。
// 既定惯例（task-7.3）：//go:build integration + INTEGRATION_TEST=1 门 + DATABASE_URL/fallback DSN；
// CI 默认不跑（无 PG service）。跑法（需 docker PG，见 spec §8 R-dsn-port）：
//   INTEGRATION_TEST=1 DATABASE_URL=postgres://console:console@localhost:5432/contextforge_console?sslmode=disable \
//     go test -tags=integration ./internal/store/...
// SCEN-3.4.1 覆盖 AC1（8 方法 round-trip 全字段一致）/ AC2（重启持久化）。

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store/migration"
)

func strp(s string) *string { return &s }

func dsnOrSkip(t *testing.T) string {
	t.Helper()
	if os.Getenv("INTEGRATION_TEST") != "1" {
		t.Skip("set INTEGRATION_TEST=1 (+ docker PG) to run pg integration tests")
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://console:console@localhost:5432/contextforge_console?sslmode=disable"
	}
	return dsn
}

func openMigratedDB(t *testing.T) *store.PgJobsStore {
	t.Helper()
	ctx := context.Background()
	dsn := dsnOrSkip(t)
	// migration 用独立短连接（UpTo 内 golang-migrate m.Close() 会关之；与 SelectJobsStore 同款）。
	// jobs pg 只迁到 jobs migration(0002)，规避 0004 eval_runs 预存 bug。
	migDB, err := store.OpenPool(ctx, dsn)
	if err != nil {
		t.Fatalf("OpenPool(migrate): %v", err)
	}
	merr := migration.UpTo(ctx, migDB, migration.MigrationsFS, 2)
	_ = migDB.Close()
	if merr != nil {
		t.Fatalf("migration.UpTo(2): %v", merr)
	}
	// store 用独立连接
	db, err := store.OpenPool(ctx, dsn)
	if err != nil {
		t.Fatalf("OpenPool(store): %v", err)
	}
	t.Cleanup(func() { db.Close() })
	// 干净起点（本集成测试独占测试库）
	if _, err := db.ExecContext(ctx, "TRUNCATE jobs"); err != nil {
		t.Fatalf("TRUNCATE jobs: %v", err)
	}
	return store.NewPgJobsStore(db)
}

func sampleRecord(id, ws, status string) store.JobRecord {
	base := time.Date(2026, 5, 30, 10, 0, 0, 0, time.UTC)
	return store.JobRecord{
		JobID:           id,
		WorkspaceID:     ws,
		Status:          status,
		TriggerSource:   "console",
		Stage:           "parse",
		ProcessedFiles:  3,
		TotalFiles:      10,
		FailedFiles:     1,
		SkippedFiles:    2,
		ErrorMessage:    strp("boom"),
		StartedAt:       &base,
		FinishedAt:      nil,
		LastHeartbeatAt: &base,
		RetryOf:         nil,
		LastSyncError:   "",
		LastSyncedAt:    nil,
	}
}

func eqTimePtr(t *testing.T, field string, want, got *time.Time) {
	t.Helper()
	if (want == nil) != (got == nil) {
		t.Errorf("%s nil 不一致: want=%v got=%v", field, want, got)
		return
	}
	if want != nil && !want.UTC().Truncate(time.Microsecond).Equal(got.UTC().Truncate(time.Microsecond)) {
		t.Errorf("%s 不等: want=%v got=%v", field, want.UTC(), got.UTC())
	}
}

func assertBusinessEqual(t *testing.T, want, got store.JobRecord) {
	t.Helper()
	if got.JobID != want.JobID {
		t.Errorf("JobID: want %q got %q", want.JobID, got.JobID)
	}
	if got.WorkspaceID != want.WorkspaceID {
		t.Errorf("WorkspaceID: want %q got %q", want.WorkspaceID, got.WorkspaceID)
	}
	if got.Status != want.Status {
		t.Errorf("Status: want %q got %q", want.Status, got.Status)
	}
	if got.TriggerSource != want.TriggerSource {
		t.Errorf("TriggerSource: want %q got %q", want.TriggerSource, got.TriggerSource)
	}
	if got.Stage != want.Stage {
		t.Errorf("Stage: want %q got %q", want.Stage, got.Stage)
	}
	if got.ProcessedFiles != want.ProcessedFiles || got.TotalFiles != want.TotalFiles ||
		got.FailedFiles != want.FailedFiles || got.SkippedFiles != want.SkippedFiles {
		t.Errorf("file counters: want %+v got (%d/%d/%d/%d)", want, got.ProcessedFiles, got.TotalFiles, got.FailedFiles, got.SkippedFiles)
	}
	if (got.ErrorMessage == nil) != (want.ErrorMessage == nil) ||
		(want.ErrorMessage != nil && *got.ErrorMessage != *want.ErrorMessage) {
		t.Errorf("ErrorMessage: want %v got %v", want.ErrorMessage, got.ErrorMessage)
	}
	eqTimePtr(t, "StartedAt", want.StartedAt, got.StartedAt)
	eqTimePtr(t, "FinishedAt", want.FinishedAt, got.FinishedAt)
	eqTimePtr(t, "LastHeartbeatAt", want.LastHeartbeatAt, got.LastHeartbeatAt)
	if (got.RetryOf == nil) != (want.RetryOf == nil) ||
		(want.RetryOf != nil && *got.RetryOf != *want.RetryOf) {
		t.Errorf("RetryOf: want %v got %v", want.RetryOf, got.RetryOf)
	}
	if got.LastSyncError != want.LastSyncError {
		t.Errorf("LastSyncError: want %q got %q", want.LastSyncError, got.LastSyncError)
	}
	eqTimePtr(t, "LastSyncedAt", want.LastSyncedAt, got.LastSyncedAt)
}

func TestPgJobsStoreIntegration(t *testing.T) {
	ctx := context.Background()
	pg := openMigratedDB(t)

	// TEST-3.4.1: Create → GetByID 全字段一致
	t.Run("TEST-3.4.1: Create→GetByID 全字段 round-trip", func(t *testing.T) {
		rec := sampleRecord("job-it-1", "ws-it-1", "queued")
		if err := pg.Create(ctx, rec); err != nil {
			t.Fatalf("Create: %v", err)
		}
		got, err := pg.GetByID(ctx, "job-it-1")
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		assertBusinessEqual(t, rec, got)
		if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
			t.Errorf("created_at/updated_at 应由 store 填实，实际 zero")
		}
	})

	// TEST-3.4.1: 更新方法 + ErrJobNotFound
	t.Run("TEST-3.4.1b: Update* + ErrJobNotFound", func(t *testing.T) {
		if err := pg.UpdateStatus(ctx, "job-it-1", "running"); err != nil {
			t.Fatalf("UpdateStatus: %v", err)
		}
		hb := time.Date(2026, 5, 30, 11, 0, 0, 0, time.UTC)
		if err := pg.UpdateHeartbeat(ctx, "job-it-1", hb); err != nil {
			t.Fatalf("UpdateHeartbeat: %v", err)
		}
		synced := time.Date(2026, 5, 30, 12, 0, 0, 0, time.UTC)
		if err := pg.UpdateSync(ctx, "job-it-1", "stale-timeout", synced); err != nil {
			t.Fatalf("UpdateSync: %v", err)
		}
		if err := pg.SetRetryOf(ctx, "job-it-1", "job-orig-0"); err != nil {
			t.Fatalf("SetRetryOf: %v", err)
		}
		got, err := pg.GetByID(ctx, "job-it-1")
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.Status != "running" {
			t.Errorf("Status: want running got %q", got.Status)
		}
		eqTimePtr(t, "LastHeartbeatAt", &hb, got.LastHeartbeatAt)
		if got.LastSyncError != "stale-timeout" {
			t.Errorf("LastSyncError: want stale-timeout got %q", got.LastSyncError)
		}
		eqTimePtr(t, "LastSyncedAt", &synced, got.LastSyncedAt)
		if got.RetryOf == nil || *got.RetryOf != "job-orig-0" {
			t.Errorf("RetryOf: want job-orig-0 got %v", got.RetryOf)
		}

		if _, err := pg.GetByID(ctx, "nope"); err != store.ErrJobNotFound {
			t.Errorf("GetByID(missing) 应返 ErrJobNotFound，实际 %v", err)
		}
		if err := pg.UpdateStatus(ctx, "nope", "x"); err != store.ErrJobNotFound {
			t.Errorf("UpdateStatus(missing) 应返 ErrJobNotFound，实际 %v", err)
		}
	})

	// TEST-3.4.1: List 分页/total/order + ListByStatus
	t.Run("TEST-3.4.1c: List 分页+total+order / ListByStatus", func(t *testing.T) {
		// job-it-1 已存在(running)；再加 2 个
		_ = pg.Create(ctx, sampleRecord("job-it-2", "ws-it-1", "queued"))
		_ = pg.Create(ctx, sampleRecord("job-it-3", "ws-it-2", "succeeded"))

		recs, total, err := pg.List(ctx, store.JobsListFilter{WorkspaceID: "ws-it-1", Page: 1, Size: 20})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if total != 2 {
			t.Errorf("total: want 2 (ws-it-1) got %d", total)
		}
		if len(recs) != 2 {
			t.Fatalf("len: want 2 got %d", len(recs))
		}
		// created_at DESC：后建的 job-it-2 应在前
		if recs[0].JobID != "job-it-2" {
			t.Errorf("order: want job-it-2 first (created_at DESC) got %q", recs[0].JobID)
		}

		byStatus, err := pg.ListByStatus(ctx, []string{"queued", "running"})
		if err != nil {
			t.Fatalf("ListByStatus: %v", err)
		}
		// running(job-it-1) + queued(job-it-2) = 2
		if len(byStatus) != 2 {
			t.Errorf("ListByStatus queued+running: want 2 got %d", len(byStatus))
		}
	})

	// TEST-3.4.2: 重启持久化 —— 新 store 实例（同库）读旧 record 仍在
	t.Run("TEST-3.4.2: 重启持久化（新 PgJobsStore 实例读同库旧 record）", func(t *testing.T) {
		dsn := dsnOrSkip(t)
		db2, err := store.OpenPool(ctx, dsn)
		if err != nil {
			t.Fatalf("OpenPool#2: %v", err)
		}
		defer db2.Close()
		pg2 := store.NewPgJobsStore(db2)
		got, err := pg2.GetByID(ctx, "job-it-1")
		if err != nil {
			t.Fatalf("新实例 GetByID(job-it-1): %v（重启持久化失败）", err)
		}
		if got.JobID != "job-it-1" || got.Status != "running" {
			t.Errorf("新实例读回不一致: %+v", got)
		}
	})
}
