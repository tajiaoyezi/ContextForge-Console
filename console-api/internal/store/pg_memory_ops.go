package store

// task-5.2 (ADR-003 D3) —— MemoryOpsStore 的 PostgreSQL 实现（v1.x；over *sql.DB / lib/pq）。
// 语义与 InMemoryMemoryOpsStore 等价（ErrMemoryOpNotFound / created_at DESC / 半开时间窗 /
// limit 默认 50 上限 200 / Record 防御默认 / metadata JSONB round-trip）。
// SQL 枚举 0003_memory_ops 全列；metadata JSONB 列经 encoding/json marshal（写）/ unmarshal（读）。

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

// PgMemoryOpsStore 是 MemoryOpsStore 的 PostgreSQL 实现。
type PgMemoryOpsStore struct {
	db *sql.DB
}

// 编译期断言：PgMemoryOpsStore 满足 MemoryOpsStore（与 InMemoryMemoryOpsStore 同接口）。
var _ MemoryOpsStore = (*PgMemoryOpsStore)(nil)

// NewPgMemoryOpsStore 建 store（db 由 caller OpenPool + migration.Up 后注入）。
func NewPgMemoryOpsStore(db *sql.DB) *PgMemoryOpsStore {
	return &PgMemoryOpsStore{db: db}
}

// memoryOpSelectCols 是 GetByID / List 共用的列序（须与 scanMemoryOpRecord 严格对齐）。
const memoryOpSelectCols = `id, memory_id, op_type, actor, created_at, schema_version, metadata`

// scanMemoryOpRecord 把一行扫成 MemoryOpRecord（metadata JSONB 列经 []byte → json.Unmarshal）。
// 复用 pg_jobs.go 的 rowScanner（*sql.Row 与 *sql.Rows 共用 Scan）。
func scanMemoryOpRecord(sc rowScanner) (MemoryOpRecord, error) {
	var (
		r       MemoryOpRecord
		metaRaw []byte
	)
	if err := sc.Scan(
		&r.ID, &r.MemoryID, &r.OpType, &r.Actor, &r.CreatedAt, &r.SchemaVersion, &metaRaw,
	); err != nil {
		return MemoryOpRecord{}, err
	}
	if len(metaRaw) > 0 {
		if err := json.Unmarshal(metaRaw, &r.Metadata); err != nil {
			return MemoryOpRecord{}, fmt.Errorf("scanMemoryOpRecord unmarshal metadata: %w", err)
		}
	}
	// 与 InMemory 等价：nil → 非 nil 空 map（caller 不需判 nil）
	if r.Metadata == nil {
		r.Metadata = map[string]any{}
	}
	return r, nil
}

// Record 写新 record；先套用与 InMemoryMemoryOpsStore 等价的 Go 侧防御默认
// （CreatedAt 零值→time.Now()；Metadata nil→{}；SchemaVersion ""→"v1"）再 INSERT 全列；
// PK 冲突返 error（PG unique_violation；契约仅要求"返 error"，不约束 message 文本）。
func (s *PgMemoryOpsStore) Record(ctx context.Context, rec MemoryOpRecord) error {
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = time.Now()
	}
	if rec.Metadata == nil {
		rec.Metadata = map[string]any{}
	}
	if rec.SchemaVersion == "" {
		rec.SchemaVersion = "v1"
	}
	metaJSON, err := json.Marshal(rec.Metadata)
	if err != nil {
		return fmt.Errorf("PgMemoryOpsStore.Record marshal metadata: %w", err)
	}
	const q = `INSERT INTO memory_ops (
		id, memory_id, op_type, actor, created_at, schema_version, metadata
	) VALUES ($1,$2,$3,$4,$5,$6,$7)`
	_, err = s.db.ExecContext(ctx, q,
		rec.ID, rec.MemoryID, rec.OpType, rec.Actor, rec.CreatedAt, rec.SchemaVersion, metaJSON,
	)
	return err
}

// List 按 filter 返 records（created_at DESC；半开时间窗 [Since, Until)；limit 默认 50 / 上限 200）。
// 无 total count（MemoryOpsStore.List 签名为 ([]MemoryOpRecord, error)，区别于 jobs.List）。
func (s *PgMemoryOpsStore) List(ctx context.Context, filter MemoryOpsFilter) ([]MemoryOpRecord, error) {
	var (
		conds []string
		args  []any
	)
	if filter.MemoryID != "" {
		args = append(args, filter.MemoryID)
		conds = append(conds, fmt.Sprintf("memory_id=$%d", len(args)))
	}
	if filter.OpType != "" {
		args = append(args, filter.OpType)
		conds = append(conds, fmt.Sprintf("op_type=$%d", len(args)))
	}
	if filter.Since != nil {
		args = append(args, *filter.Since)
		conds = append(conds, fmt.Sprintf("created_at>=$%d", len(args)))
	}
	if filter.Until != nil {
		// 半开 [Since, Until) —— 等于 Until 也排除（与 InMemory 一致）
		args = append(args, *filter.Until)
		conds = append(conds, fmt.Sprintf("created_at<$%d", len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	args = append(args, limit)
	q := "SELECT " + memoryOpSelectCols + " FROM memory_ops" + where +
		fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d", len(args))

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// 非 nil 空 slice，与 InMemoryMemoryOpsStore.List 逐字节对齐（无匹配返 [] 非 nil）。
	recs := []MemoryOpRecord{}
	for rows.Next() {
		r, err := scanMemoryOpRecord(rows)
		if err != nil {
			return nil, err
		}
		recs = append(recs, r)
	}
	return recs, rows.Err()
}

// GetByID 取 record；无行返 ErrMemoryOpNotFound。
func (s *PgMemoryOpsStore) GetByID(ctx context.Context, id string) (MemoryOpRecord, error) {
	row := s.db.QueryRowContext(ctx, "SELECT "+memoryOpSelectCols+" FROM memory_ops WHERE id=$1", id)
	r, err := scanMemoryOpRecord(row)
	if errors.Is(err, sql.ErrNoRows) {
		return MemoryOpRecord{}, ErrMemoryOpNotFound
	}
	if err != nil {
		return MemoryOpRecord{}, err
	}
	return r, nil
}
