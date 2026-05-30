package store

// task-6.2 (ADR-003 D3) —— EvalRunsStore 的 PostgreSQL 实现（v1.x；over *sql.DB / lib/pq）。
// 语义与 InMemoryEvalRunsStore 等价（ErrEvalRunNotFound / Record upsert + CreatedAt 零→now /
// Update preserve-created_at + missing→err / ListRecent started_at DESC + N limit /
// 3 JSONB（config_snapshot/metrics/case_results）+ nullable finished_at round-trip）。
// SQL 枚举 0004_eval_runs 全列；3 JSONB 列经 encoding/json marshal/unmarshal；finished_at 经 sql.NullTime。

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "github.com/lib/pq" // 注册 "postgres" driver（已在 go.mod direct dep）
)

// PgEvalRunsStore 是 EvalRunsStore 的 PostgreSQL 实现。
type PgEvalRunsStore struct {
	db *sql.DB
}

// 编译期断言：PgEvalRunsStore 满足 EvalRunsStore（与 InMemoryEvalRunsStore 同接口）。
var _ EvalRunsStore = (*PgEvalRunsStore)(nil)

// NewPgEvalRunsStore 建 store（db 由 caller OpenPool + migration.Up 后注入）。
func NewPgEvalRunsStore(db *sql.DB) *PgEvalRunsStore {
	return &PgEvalRunsStore{db: db}
}

// evalRunSelectCols 是 GetByID / ListRecent 共用的列序（须与 scanEvalRunRecord 严格对齐）。
const evalRunSelectCols = `eval_run_id, workspace_id, status, config_snapshot, metrics, case_results,
	started_at, finished_at, schema_version, created_at`

// marshalEvalRunJSONB 把 3 个 JSONB 列各自 json.Marshal（nil → "null"，存为 JSONB null）。
func marshalEvalRunJSONB(rec EvalRunRecord) (cfg, metrics, cases []byte, err error) {
	if cfg, err = json.Marshal(rec.ConfigSnapshot); err != nil {
		return nil, nil, nil, fmt.Errorf("marshal config_snapshot: %w", err)
	}
	if metrics, err = json.Marshal(rec.Metrics); err != nil {
		return nil, nil, nil, fmt.Errorf("marshal metrics: %w", err)
	}
	if cases, err = json.Marshal(rec.CaseResults); err != nil {
		return nil, nil, nil, fmt.Errorf("marshal case_results: %w", err)
	}
	return cfg, metrics, cases, nil
}

// scanEvalRunRecord 把一行扫成 EvalRunRecord（3 JSONB []byte→json.Unmarshal；finished_at sql.NullTime→*time.Time）。
// 复用 pg_jobs.go 的 rowScanner。nil JSONB（"null"）round-trip 回 nil，与 InMemory「不规整 nil」语义一致。
func scanEvalRunRecord(sc rowScanner) (EvalRunRecord, error) {
	var (
		r          EvalRunRecord
		cfgRaw     []byte
		metricsRaw []byte
		casesRaw   []byte
		finishedAt sql.NullTime
	)
	if err := sc.Scan(
		&r.EvalRunID, &r.WorkspaceID, &r.Status, &cfgRaw, &metricsRaw, &casesRaw,
		&r.StartedAt, &finishedAt, &r.SchemaVersion, &r.CreatedAt,
	); err != nil {
		return EvalRunRecord{}, err
	}
	if len(cfgRaw) > 0 {
		if err := json.Unmarshal(cfgRaw, &r.ConfigSnapshot); err != nil {
			return EvalRunRecord{}, fmt.Errorf("scanEvalRunRecord unmarshal config_snapshot: %w", err)
		}
	}
	if len(metricsRaw) > 0 {
		if err := json.Unmarshal(metricsRaw, &r.Metrics); err != nil {
			return EvalRunRecord{}, fmt.Errorf("scanEvalRunRecord unmarshal metrics: %w", err)
		}
	}
	if len(casesRaw) > 0 {
		if err := json.Unmarshal(casesRaw, &r.CaseResults); err != nil {
			return EvalRunRecord{}, fmt.Errorf("scanEvalRunRecord unmarshal case_results: %w", err)
		}
	}
	if finishedAt.Valid {
		v := finishedAt.Time
		r.FinishedAt = &v
	}
	return r, nil
}

// Record 落新 eval run = upsert（已存在 → 覆盖，含 created_at 取新值，与 InMemory 无条件覆盖等价）。
// CreatedAt 零值→time.Now()（与 InMemory 一致）。3 JSONB json.Marshal；finished_at *time.Time（nil→NULL）。
func (s *PgEvalRunsStore) Record(ctx context.Context, rec EvalRunRecord) error {
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = time.Now()
	}
	cfg, metrics, cases, err := marshalEvalRunJSONB(rec)
	if err != nil {
		return fmt.Errorf("PgEvalRunsStore.Record: %w", err)
	}
	const q = `INSERT INTO eval_runs (
		eval_run_id, workspace_id, status, config_snapshot, metrics, case_results,
		started_at, finished_at, schema_version, created_at
	) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	ON CONFLICT (eval_run_id) DO UPDATE SET
		workspace_id=EXCLUDED.workspace_id, status=EXCLUDED.status,
		config_snapshot=EXCLUDED.config_snapshot, metrics=EXCLUDED.metrics,
		case_results=EXCLUDED.case_results, started_at=EXCLUDED.started_at,
		finished_at=EXCLUDED.finished_at, schema_version=EXCLUDED.schema_version,
		created_at=EXCLUDED.created_at`
	_, err = s.db.ExecContext(ctx, q,
		rec.EvalRunID, rec.WorkspaceID, rec.Status, cfg, metrics, cases,
		rec.StartedAt, rec.FinishedAt, rec.SchemaVersion, rec.CreatedAt,
	)
	return err
}

// Update 更新已有 record（id 不存在 → ErrEvalRunNotFound 防 silent insert）；
// **不动 created_at**（保留旧值，与 InMemory Update 等价）。
func (s *PgEvalRunsStore) Update(ctx context.Context, rec EvalRunRecord) error {
	cfg, metrics, cases, err := marshalEvalRunJSONB(rec)
	if err != nil {
		return fmt.Errorf("PgEvalRunsStore.Update: %w", err)
	}
	const q = `UPDATE eval_runs SET
		workspace_id=$2, status=$3, config_snapshot=$4, metrics=$5, case_results=$6,
		started_at=$7, finished_at=$8, schema_version=$9
		WHERE eval_run_id=$1`
	res, err := s.db.ExecContext(ctx, q,
		rec.EvalRunID, rec.WorkspaceID, rec.Status, cfg, metrics, cases,
		rec.StartedAt, rec.FinishedAt, rec.SchemaVersion,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrEvalRunNotFound
	}
	return nil
}

// GetByID 取 record；无行返 ErrEvalRunNotFound。
func (s *PgEvalRunsStore) GetByID(ctx context.Context, id string) (EvalRunRecord, error) {
	row := s.db.QueryRowContext(ctx, "SELECT "+evalRunSelectCols+" FROM eval_runs WHERE eval_run_id=$1", id)
	r, err := scanEvalRunRecord(row)
	if errors.Is(err, sql.ErrNoRows) {
		return EvalRunRecord{}, ErrEvalRunNotFound
	}
	if err != nil {
		return EvalRunRecord{}, err
	}
	return r, nil
}

// ListRecent 列最近 N runs（started_at DESC；workspace_id 非空时过滤；N≤0 不限，与 InMemory 等价）。
func (s *PgEvalRunsStore) ListRecent(ctx context.Context, filter EvalRunsListFilter) ([]EvalRunRecord, error) {
	var (
		conds []string
		args  []any
	)
	if filter.WorkspaceID != "" {
		args = append(args, filter.WorkspaceID)
		conds = append(conds, fmt.Sprintf("workspace_id=$%d", len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}
	q := "SELECT " + evalRunSelectCols + " FROM eval_runs" + where + " ORDER BY started_at DESC"
	if filter.N > 0 {
		args = append(args, filter.N)
		q += fmt.Sprintf(" LIMIT $%d", len(args))
	}

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// 非 nil 空 slice，与 InMemoryEvalRunsStore.ListRecent（make([]T,0,...)）逐字节对齐。
	recs := []EvalRunRecord{}
	for rows.Next() {
		r, err := scanEvalRunRecord(rows)
		if err != nil {
			return nil, err
		}
		recs = append(recs, r)
	}
	return recs, rows.Err()
}
