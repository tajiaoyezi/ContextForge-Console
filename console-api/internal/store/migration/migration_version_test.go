package migration

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
)

// fakeIssue14Driver — stdlib-only minimal database/sql/driver.Driver 实现，
// 用于 issue #14 Version() 行为测试：捕获 emitted SQL + 注入 canned rows / sentinel errors。
// 选这套方案是因为 console-api/go.mod 无 sqlmock / testcontainers 直接依赖，且 dispatch
// 硬约束禁动 go.sum（R7）。
type fakeIssue14Driver struct {
	capturedSQL string
	rows        [][]driver.Value
	queryErr    error
}

func (d *fakeIssue14Driver) Open(name string) (driver.Conn, error) {
	return &fakeIssue14Conn{drv: d}, nil
}

type fakeIssue14Conn struct{ drv *fakeIssue14Driver }

func (c *fakeIssue14Conn) Prepare(query string) (driver.Stmt, error) {
	return nil, errors.New("fakeIssue14Conn: Prepare not implemented (tests走 QueryerContext 路径)")
}
func (c *fakeIssue14Conn) Close() error { return nil }
func (c *fakeIssue14Conn) Begin() (driver.Tx, error) {
	return nil, errors.New("fakeIssue14Conn: Begin not implemented")
}

// QueryContext 实现 driver.QueryerContext —— sql.DB.QueryRowContext 走此路径，
// 跳过 Prepare/Stmt，让我们直接捕获 query 字符串。
func (c *fakeIssue14Conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.drv.capturedSQL = query
	if c.drv.queryErr != nil {
		return nil, c.drv.queryErr
	}
	return &fakeIssue14Rows{drv: c.drv}, nil
}

type fakeIssue14Rows struct {
	drv *fakeIssue14Driver
	idx int
}

func (r *fakeIssue14Rows) Columns() []string { return []string{"version", "dirty"} }
func (r *fakeIssue14Rows) Close() error      { return nil }
func (r *fakeIssue14Rows) Next(dest []driver.Value) error {
	if r.idx >= len(r.drv.rows) {
		return io.EOF
	}
	copy(dest, r.drv.rows[r.idx])
	r.idx++
	return nil
}

var issue14DriverCounter atomic.Int64

func newFakeDBForIssue14(t *testing.T, rows [][]driver.Value, queryErr error) (*sql.DB, *fakeIssue14Driver) {
	t.Helper()
	drv := &fakeIssue14Driver{rows: rows, queryErr: queryErr}
	name := fmt.Sprintf("issue14-fake-%d", issue14DriverCounter.Add(1))
	sql.Register(name, drv)
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("sql.Open(%s): %v", name, err)
	}
	return db, drv
}

func TestIssue14Version(t *testing.T) {
	ctx := context.Background()

	t.Run("TEST-14.1: SQL 必须含 ORDER BY ... DESC（DEFER-1.1 多 migration 安全）", func(t *testing.T) {
		// 模拟 schema_migrations 有版本 3 的最高记录（fake driver 不真排序，只能验证 SQL 文本）
		// pre-fix: SQL 无 ORDER BY → 多 migration 时返回不确定版本 → 本 assert RED
		// post-fix: SQL 含 ORDER BY version DESC → GREEN
		db, drv := newFakeDBForIssue14(t, [][]driver.Value{{int64(3), false}}, nil)
		defer db.Close()

		version, dirty, err := Version(ctx, db)
		assert.NoError(t, err)
		assert.Equal(t, uint(3), version)
		assert.False(t, dirty)
		assert.Contains(t, drv.capturedSQL, "ORDER BY", "Version() SQL 必须含 ORDER BY 子句（DEFER-1.1）")
		assert.Contains(t, drv.capturedSQL, "DESC", "Version() SQL 必须含 DESC（DEFER-1.1）")
	})

	t.Run("TEST-14.2: schema_migrations 空时返回 (0, false, nil)（regression-lock）", func(t *testing.T) {
		// fake driver 返空 rows → io.EOF → sql.ErrNoRows → 期望 (0, false, nil)
		// pre-fix 因吞所有 err 也返 (0, false, nil) → 该测试 pre/post 均 GREEN，作 regression-lock
		db, _ := newFakeDBForIssue14(t, nil, nil)
		defer db.Close()

		version, dirty, err := Version(ctx, db)
		assert.NoError(t, err, "sql.ErrNoRows 不应传播给调用方（空表是合法状态）")
		assert.Equal(t, uint(0), version)
		assert.False(t, dirty)
	})

	t.Run("TEST-14.3: DB 错误必须传播 + 含 'query schema_migrations' 包装（DEFER-1.2 不再静默吞）", func(t *testing.T) {
		// 模拟 DB 错误（如表不存在 / 连接失败）
		// pre-fix: 所有 err 吞为 nil → assert.Error RED
		// post-fix: fmt.Errorf("query schema_migrations: %w", err) → GREEN
		sentinel := errors.New(`relation "schema_migrations" does not exist`)
		db, _ := newFakeDBForIssue14(t, nil, sentinel)
		defer db.Close()

		version, dirty, err := Version(ctx, db)
		assert.Error(t, err, "DB 错误必须传播（DEFER-1.2 不再静默吞）")
		assert.Equal(t, uint(0), version)
		assert.False(t, dirty)
		assert.ErrorContains(t, err, "query schema_migrations", "错误必须被 fmt.Errorf 包装含 'query schema_migrations'")
		assert.ErrorIs(t, err, sentinel, "%w 包装必须保留原 sentinel（调用方可 errors.Is 区分）")
	})
}
