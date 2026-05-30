package store

// task-3.4 (issue #41) —— PostgreSQL 连接池构造（lib/pq driver；database/sql）。
//
// driver 选型（spec §8 R-arch）：用 lib/pq（已在 go.sum 间接依赖，golang-migrate/postgres
// 本为 *pq.Error 设计），非 pgx —— 零新模块、go.sum 不变。

import (
	"context"
	"database/sql"
	"errors"

	_ "github.com/lib/pq" // 注册 "postgres" driver（已在 go.sum 间接依赖）
)

// OpenPool 开 *sql.DB（lib/pq "postgres" driver）+ Ping 探活；失败返 error（caller fail-fast）。
//   - dsn: postgres://user:pass@host:port/db?sslmode=disable
func OpenPool(ctx context.Context, dsn string) (*sql.DB, error) {
	return nil, errors.New("OpenPool unimplemented") // RED：GREEN 阶段填
}
