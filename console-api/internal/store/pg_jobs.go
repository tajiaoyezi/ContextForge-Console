package store

// task-3.4 (issue #41) —— JobsStore 的 PostgreSQL 实现（v1.x；over *sql.DB / lib/pq）。
// 语义与 InMemoryJobsStore 等价（ErrJobNotFound / 分页 / created_at DESC / 时间戳）。
// SQL 枚举 0002_jobs 全列（metadata/schema_version 列无 JobRecord 字段 → insert 取默认、select 不取）。

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
)

// PgJobsStore 是 JobsStore 的 PostgreSQL 实现。
type PgJobsStore struct {
	db *sql.DB
}

// 编译期断言：PgJobsStore 满足 JobsStore（与 InMemoryJobsStore 同接口）。
var _ JobsStore = (*PgJobsStore)(nil)

// NewPgJobsStore 建 store（db 由 caller OpenPool + migration.Up 后注入）。
func NewPgJobsStore(db *sql.DB) *PgJobsStore {
	return &PgJobsStore{db: db}
}

// jobSelectCols 是 GetByID / List / ListByStatus 共用的列序（须与 scanJobRecord 严格对齐）。
const jobSelectCols = `id, workspace_id, status, trigger_source, stage,
	processed_files, total_files, failed_files, skipped_files,
	error_message, started_at, finished_at, last_heartbeat_at, retry_of,
	last_sync_error, last_synced_at, created_at, updated_at`

// rowScanner 抽象 *sql.Row 与 *sql.Rows 的 Scan。
type rowScanner interface {
	Scan(dest ...any) error
}

// scanJobRecord 把一行扫成 JobRecord（nullable 列经 sql.Null* 转 *T）。
func scanJobRecord(sc rowScanner) (JobRecord, error) {
	var (
		r                                                    JobRecord
		errMsg, retryOf                                      sql.NullString
		startedAt, finishedAt, lastHeartbeatAt, lastSyncedAt sql.NullTime
	)
	if err := sc.Scan(
		&r.JobID, &r.WorkspaceID, &r.Status, &r.TriggerSource, &r.Stage,
		&r.ProcessedFiles, &r.TotalFiles, &r.FailedFiles, &r.SkippedFiles,
		&errMsg, &startedAt, &finishedAt, &lastHeartbeatAt, &retryOf,
		&r.LastSyncError, &lastSyncedAt, &r.CreatedAt, &r.UpdatedAt,
	); err != nil {
		return JobRecord{}, err
	}
	if errMsg.Valid {
		v := errMsg.String
		r.ErrorMessage = &v
	}
	if retryOf.Valid {
		v := retryOf.String
		r.RetryOf = &v
	}
	if startedAt.Valid {
		v := startedAt.Time
		r.StartedAt = &v
	}
	if finishedAt.Valid {
		v := finishedAt.Time
		r.FinishedAt = &v
	}
	if lastHeartbeatAt.Valid {
		v := lastHeartbeatAt.Time
		r.LastHeartbeatAt = &v
	}
	if lastSyncedAt.Valid {
		v := lastSyncedAt.Time
		r.LastSyncedAt = &v
	}
	return r, nil
}

// execAffectOne 执行 UPDATE 并要求恰好命中行；0 行返 ErrJobNotFound。
func (s *PgJobsStore) execAffectOne(ctx context.Context, query string, args ...any) error {
	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrJobNotFound
	}
	return nil
}

// Create 写新 record（PK 冲突返 error）；created_at/updated_at 由 PG NOW() 默认填实。
func (s *PgJobsStore) Create(ctx context.Context, r JobRecord) error {
	const q = `INSERT INTO jobs (
		id, workspace_id, status, trigger_source, stage,
		processed_files, total_files, failed_files, skipped_files,
		error_message, started_at, finished_at, last_heartbeat_at, retry_of,
		last_sync_error, last_synced_at
	) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`
	_, err := s.db.ExecContext(ctx, q,
		r.JobID, r.WorkspaceID, r.Status, r.TriggerSource, r.Stage,
		r.ProcessedFiles, r.TotalFiles, r.FailedFiles, r.SkippedFiles,
		r.ErrorMessage, r.StartedAt, r.FinishedAt, r.LastHeartbeatAt, r.RetryOf,
		r.LastSyncError, r.LastSyncedAt,
	)
	return err
}

// GetByID 取 record；无行返 ErrJobNotFound。
func (s *PgJobsStore) GetByID(ctx context.Context, id string) (JobRecord, error) {
	row := s.db.QueryRowContext(ctx, "SELECT "+jobSelectCols+" FROM jobs WHERE id=$1", id)
	r, err := scanJobRecord(row)
	if errors.Is(err, sql.ErrNoRows) {
		return JobRecord{}, ErrJobNotFound
	}
	if err != nil {
		return JobRecord{}, err
	}
	return r, nil
}

// UpdateStatus 更新 status（+ updated_at）；0 行返 ErrJobNotFound。
func (s *PgJobsStore) UpdateStatus(ctx context.Context, id, status string) error {
	return s.execAffectOne(ctx, "UPDATE jobs SET status=$1, updated_at=NOW() WHERE id=$2", status, id)
}

// UpdateHeartbeat 更新 last_heartbeat_at（+ updated_at）；0 行返 ErrJobNotFound。
func (s *PgJobsStore) UpdateHeartbeat(ctx context.Context, id string, t time.Time) error {
	return s.execAffectOne(ctx, "UPDATE jobs SET last_heartbeat_at=$1, updated_at=NOW() WHERE id=$2", t, id)
}

// UpdateSync 更新 reconciler 对账结果（last_sync_error + last_synced_at + updated_at）；0 行返 ErrJobNotFound。
func (s *PgJobsStore) UpdateSync(ctx context.Context, id string, syncErr string, syncedAt time.Time) error {
	return s.execAffectOne(ctx, "UPDATE jobs SET last_sync_error=$1, last_synced_at=$2, updated_at=NOW() WHERE id=$3", syncErr, syncedAt, id)
}

// SetRetryOf 设置重试关联原 jobID（+ updated_at）；0 行返 ErrJobNotFound。
func (s *PgJobsStore) SetRetryOf(ctx context.Context, id, originalJobID string) error {
	return s.execAffectOne(ctx, "UPDATE jobs SET retry_of=$1, updated_at=NOW() WHERE id=$2", originalJobID, id)
}

// List 按 filter 返 records + total count（created_at DESC，分页默认 page1/size20/max100）。
func (s *PgJobsStore) List(ctx context.Context, filter JobsListFilter) ([]JobRecord, int, error) {
	var (
		conds []string
		args  []any
	)
	if filter.WorkspaceID != "" {
		args = append(args, filter.WorkspaceID)
		conds = append(conds, fmt.Sprintf("workspace_id=$%d", len(args)))
	}
	if filter.Status != "" {
		args = append(args, filter.Status)
		conds = append(conds, fmt.Sprintf("status=$%d", len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM jobs"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	size := filter.Size
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	args = append(args, size, (page-1)*size)
	q := "SELECT " + jobSelectCols + " FROM jobs" + where +
		fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args))

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	recs, err := scanJobRows(rows)
	if err != nil {
		return nil, 0, err
	}
	return recs, total, nil
}

// ListByStatus 返指定状态列表（reconciler 拉 active 任务用；lib/pq 数组绑定 pq.Array）。
func (s *PgJobsStore) ListByStatus(ctx context.Context, statuses []string) ([]JobRecord, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT "+jobSelectCols+" FROM jobs WHERE status = ANY($1) ORDER BY created_at DESC, id DESC",
		pq.Array(statuses),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanJobRows(rows)
}

// scanJobRows 扫多行 + 检查 rows.Err。
func scanJobRows(rows *sql.Rows) ([]JobRecord, error) {
	var recs []JobRecord
	for rows.Next() {
		r, err := scanJobRecord(rows)
		if err != nil {
			return nil, err
		}
		recs = append(recs, r)
	}
	return recs, rows.Err()
}
