# NEEDS-DEP — task-1.4 `store`

> 状态：**待主 agent R7 处置**

## 需要加的依赖

按 task-1.4 spec §5.2 提案（worker 可建议小版本，主 agent 终裁）：

- `github.com/jackc/pgx/v5/stdlib` — Postgres driver（v5 系列）
- `github.com/redis/go-redis/v9` — Redis client
- `github.com/golang-migrate/migrate/v4` + `migrate/v4/database/postgres` + `migrate/v4/source/iofs` — migration 框架
- `github.com/stretchr/testify` — 测试断言
- `github.com/alicebob/miniredis/v2` — Redis 单测替身
- `github.com/ory/dockertest/v3` — Postgres 集成测试容器（可选 — 如果 miniredis 风格够用就不加）

## 替代方案考虑

- pgx 原生 API vs database/sql：用 `pgx/v5/stdlib` 经 database/sql 接入避免锁定 pgx API（spec §5.3 已定）
- 不用 dockertest 的方案：纯 SQL 文件渲染 + mock `database/sql` driver — 但 migration 行为难以真实验证；推荐还是用 dockertest（仅测试时启 container）

## 用途
- AC1 / AC3 (migration up/down + schema_version): pgx + golang-migrate
- AC2 (Redis ping): go-redis + miniredis（测试侧）
- 单测断言：testify
