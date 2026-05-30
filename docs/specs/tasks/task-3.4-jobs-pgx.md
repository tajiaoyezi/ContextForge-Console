# Task `3.4`: `jobs-pgx`

**Status**: Ready

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-30（主 Agent 推 Draft→Ready —— issue #41 v1.x 收口，AC 由 issue #41 + ADR-003 D3 持久化承诺 + task-3.1 §10「JobsStore 切真 PG 后置 v1.x」推导；落地路径经 5 路并行调查高置信定位，含一处对 issue 措辞的架构修正（`*sql.DB` 非 `*pgxpool.Pool`，见 §5）；范围 + 默认姿态经用户 2026-05-30 决策：**只 jobs（关 #41）** + **env opt-in pgx，默认仍 InMemory**）。

**Priority**: P3（v1.x deferred follow-up；不阻塞主线，phase-3 已 Done）
**Owner**: `tajiaoyezi`（实施 worker：solo-autonomous tier = 主 Agent 自身）
**Related Phase**: Phase 3 (`docs/specs/phases/phase-3-workspace-index.md`)
**Related Issue**: [#41](https://github.com/tajiaoyezi/ContextForge-Console/issues/41) — `v1.x: JobsStore InMemory → pgxJobsStore 切换`
**Dependencies**: task-1.4 store（migration runner `migration.Up(ctx, *sql.DB, fs.FS)` + 0002_jobs schema + pgx/v5/stdlib + golang-migrate 已在 go.mod）；task-3.1 jobs（`JobsStore` 接口 8 方法 + `JobRecord` + `InMemoryJobsStore` 对照实现 + migration 0002_jobs.{up,down}.sql）

## 1. Background

task-3.1 jobs 的 `JobsStore` v1.0 用 `InMemoryJobsStore`（map + `sync.RWMutex` 进程内单例），进程重启即丢任务历史；reviewer PR #40 判定 v1.0 deferred 合规（migration 0002 schema + interface + 编译期断言 + spec §10 自报「切 pgx 后置 v1.x」，迁移路径明确），落 issue #41 跟 v1.x。本 task 兑现 **ADR-003 D3**（IndexJob metadata 持久化到 PostgreSQL；重启可查任务历史；多副本 console-api 共享状态）。

**范围限定（用户决策 2026-05-30）**：只做 **jobs**（关 #41）。pool 基础设施虽为 3 store（jobs/memory_ops/eval_runs）共享，但 memory_ops/eval_runs 的 pgx 切换留各自未来 issue（本 task 建好基础设施后它们后续很便宜）。

**默认姿态（用户决策 2026-05-30）**：**env opt-in pgx，默认仍 InMemory** —— 不破 out-of-box（`go run` / phase-3 mock smoke / 本地零 PG 开发仍能跑）；production 设 `CONSOLE_API_JOBS_STORE=pgx` 才用 PG 得持久化。

## 2. Goal

新增 `store.PgxJobsStore`（基于 `*sql.DB` + pgx stdlib 驱动，1:1 实现 `JobsStore` 8 方法，落 migration 0002_jobs schema）+ pool 构造器 + 启动期 migration 应用 + main.go 经 `CONSOLE_API_JOBS_STORE` env 选择 store backend（默认 InMemory，`=pgx` 切 PgxJobsStore）；切 pgx 后 IndexJob metadata 跨进程重启持久化。

## 3. Scope

### In Scope

- **`console-api/internal/store`（pool + pgx jobs store）**：

  | 改动 | 文件 | 内容 |
  |---|---|---|
  | pool 构造器 | 新 `store/pool.go` | `OpenPool(ctx, dsn) (*sql.DB, error)`：`sql.Open("pgx", dsn)`（pgx/v5/stdlib 已注册 `pgx` driver）+ `PingContext` 探活 + 连接池参数（MaxOpenConns 等合理默认）；失败返 error（caller fail-fast） |
  | migration embed | 新 `store/migration/embed.go`（若生产侧无 embed）| `//go:embed migrations/*.sql` 暴露 `MigrationsFS embed.FS`（现仅测试侧 embed；生产 startup 应用需生产 embed） |
  | pgx jobs store | 新 `store/pgx_jobs.go` | `PgxJobsStore` 实现 `JobsStore` 全 8 方法（Create/GetByID/UpdateStatus/UpdateHeartbeat/UpdateSync/SetRetryOf/List/ListByStatus）over `*sql.DB`，SQL 对齐 0002_jobs 列；`GetByID` 无行返 `ErrJobNotFound`；`Create` 重复 PK 返 error；`List` 分页 + total count + CreatedAt DESC；编译期断言 `var _ JobsStore = (*PgxJobsStore)(nil)` |
  | 集成测试 | 新 `store/pgx_jobs_integration_test.go` | `//go:build integration` + `INTEGRATION_TEST=1` 门 + 连真 PG（`CONSOLE_API_DATABASE_URL` 或 fallback DSN）→ 应用 migration → 8 方法 round-trip + 重启持久化语义（新 store 实例读同库旧 record 仍在） |

- **`console-api/cmd/console-api/main.go`（store 选择 + lifecycle）**：经 `CONSOLE_API_JOBS_STORE` env 选 backend —— 未设 / 非 `pgx` → `NewInMemoryJobsStore()`（默认，零 PG）；`=pgx` → `OpenPool` + `migration.Up` + `NewPgxJobsStore(db)`，`defer db.Close()` 绑 ctx 生命周期；`=pgx` 但 PG 不可达 → **fatal error 退出**（用户显式选 pgx 即不静默回退 InMemory）。
- **选择逻辑单测**（CI 可跑，无需 PG）：`selectJobsStore` 默认分支返 InMemory；`=pgx` + 坏 DSN → ping 失败返 error（fail-fast）。

### Out Of Scope

- ❌ **memory_ops / eval_runs 的 pgx 切换** —— 共享 pool 基础设施本 task 建好，但那两个 store 的 pgx 实现留各自未来 issue（用户决策 jobs-only）。
- ❌ **改 `JobsStore` 接口 / `JobRecord` / 转换器 / `service` / `reconciler`** —— 接口稳定，PgxJobsStore 是 add-only 第二实现；service/reconciler 经依赖注入 `JobsStore` 接口零感切换。
- ❌ **pgx-first fail-fast 默认 / 自动探测 PG 回退** —— 用户决策 env opt-in（默认 InMemory）；不改 out-of-box。
- ❌ **把集成测试塞进 CI** —— 既定惯例 `//go:build integration` + `INTEGRATION_TEST=1`，CI（无 PG service）默认不跑；不引入 testcontainers（R7 禁动 go.sum）。
- ❌ **连接池调优 / 读写分离 / 多副本协调锁** —— v1.x 单副本足够；合理默认连接池参数即可。
- ❌ Redis 缓存层 jobs（ADR-003 提的 Redis 最近活跃任务缓存）—— 本 task 只切 PG 持久化主路径。

## 4. Users / Actors

- **运维 / 部署者**：production 设 `CONSOLE_API_JOBS_STORE=pgx` + `CONSOLE_API_DATABASE_URL` → console-api 重启 / 多副本下任务 metadata 不丢、可查、共享。
- **本地开发者**：默认（不设 env）仍 InMemory，`go run` / phase-3 mock smoke 零 PG 跑通（out-of-box 不破）。
- **service / reconciler（task-3.1）**：经注入的 `JobsStore` 接口消费，对 InMemory vs Pgx 实现零感（D1 依赖注入）。

## 5. Behavior Contract

`PgxJobsStore` 1:1 实现 `JobsStore` 8 方法 over `*sql.DB`（pgx stdlib），落 0002_jobs schema，语义与 `InMemoryJobsStore` 等价（`ErrJobNotFound` / 分页 / CreatedAt DESC / 时间戳管理）；main.go 经 `CONSOLE_API_JOBS_STORE` env 选 backend（默认 InMemory，`=pgx` 切 Pgx 且 PG 不可达 fail-fast）；切 pgx 后 metadata 跨重启持久化。**out-of-box 默认行为逐字节不变**。

### 5.1 Required Reading

- 本 task issue：[#41](https://github.com/tajiaoyezi/ContextForge-Console/issues/41)（Pre-existing artifacts + Work to do）
- 上游 spec：`docs/specs/tasks/task-1.4-store.md`（store / migration / pgx stdlib 选型 §54-59）+ `docs/specs/tasks/task-3.1-jobs.md`（`JobsStore` 接口语义 + InMemory 对照 + §10「切 pgx 后置 v1.x」）+ `docs/specs/tasks/task-7.3-integration.md`（`//go:build integration` + `INTEGRATION_TEST=1` 集成测试惯例）
- ADR：`docs/decisions/adr-003-postgres-redis-persistence.md`（D3 持久化）+ `docs/decisions/adr-005-secure-by-default.md`（env 显式 opt-in）
- 代码对照（**只读**）：`console-api/internal/store/jobs.go`（`JobsStore` 8 方法 + `JobRecord` + `ToIndexJob`/`FromIndexJob` + `JobsListFilter` + `ErrJobNotFound` + `InMemoryJobsStore` 全实现）+ `console-api/internal/store/migration/migration.go`（`Up(ctx, *sql.DB, fs.FS)`）+ `console-api/internal/store/migration/migrations/0002_jobs.up.sql`（schema）+ `console-api/cmd/console-api/main.go`（store 装配序 L120-149）
- 既有集成测试惯例：`console-api/test/integration/*_test.go`（build tag + env 门 + DSN fallback）+ `console-api/internal/store/redis/redis_test.go`（miniredis 单测对照）

### 5.2 Imports

- **Go 标准库**：`context`、`database/sql`、`embed`、`fmt`、`time`、`errors`、`os`（main.go env）
- **已在 go.mod（task-1.4 引入，本 task 不新增 — R7 不触发）**：
  - `github.com/jackc/pgx/v5/stdlib`（注册 `pgx` database/sql driver）
  - `github.com/golang-migrate/migrate/v4`（+ `/database/postgres` + `/source/iofs`，migration runner 已用）
- **Console 内部**：`internal/store`（同包扩 PgxJobsStore）+ `internal/store/migration`（`Up` + `MigrationsFS`）+ `internal/coreadapter/contractv1`（`JobRecord` 已 import）
- **严禁新增第三方依赖**：❌ testcontainers / sqlmock（go.mod 无 + R7 禁动 go.sum）；集成测试连真 PG（docker compose）不靠容器库。

> 本 task 无新第三方依赖（pgx stdlib + golang-migrate 均 task-1.4 已在 go.mod）。如发现需新增 → 写 `NEEDS-DEP-task-3.4.md` 走 R7。

### 5.3 函数签名

**精确签名由实施 worker 在 RED 阶段按本骨架落地**（`<module-path>` = `github.com/tajiaoyezi/ContextForge-Console`）。

```go
package store

import (
    "context"
    "database/sql"

    _ "github.com/jackc/pgx/v5/stdlib" // 注册 "pgx" driver

    "<module-path>/console-api/internal/coreadapter/contractv1"
)

// ────────── pool (store/pool.go) ──────────

// OpenPool 开 *sql.DB（pgx stdlib driver）+ Ping 探活；失败返 error（caller fail-fast）。
//   - dsn: postgres://user:pass@host:port/db?sslmode=...
//   - 设合理连接池默认（SetMaxOpenConns / SetMaxIdleConns / SetConnMaxLifetime）
func OpenPool(ctx context.Context, dsn string) (*sql.DB, error)

// ────────── migration embed (store/migration/embed.go) ──────────

// MigrationsFS 暴露 migrations/*.sql 给生产 startup 应用（现仅测试侧 embed）。
//   //go:embed migrations/*.sql
//   var MigrationsFS embed.FS

// ────────── PgxJobsStore (store/pgx_jobs.go) ──────────

// PgxJobsStore 是 JobsStore 的 PostgreSQL 实现（v1.x；over *sql.DB / pgx stdlib）。
// 语义与 InMemoryJobsStore 等价（ErrJobNotFound / 分页 / CreatedAt DESC / 时间戳）。
type PgxJobsStore struct {
    db *sql.DB
}

var _ JobsStore = (*PgxJobsStore)(nil) // 编译期断言（与 InMemory 同接口）

// NewPgxJobsStore 建 store（db 由 caller OpenPool + migration.Up 后注入）。
func NewPgxJobsStore(db *sql.DB) *PgxJobsStore

// 8 方法 1:1 实现 JobsStore（SQL 对齐 0002_jobs 列）：
//   Create        INSERT（PK 冲突返 error）；created_at/updated_at = NOW()
//   GetByID       SELECT；无行返 ErrJobNotFound
//   UpdateStatus  UPDATE status + updated_at；0 行返 ErrJobNotFound
//   UpdateHeartbeat UPDATE last_heartbeat_at + updated_at；0 行返 ErrJobNotFound
//   UpdateSync    UPDATE last_sync_error + last_synced_at + updated_at；0 行返 ErrJobNotFound
//   SetRetryOf    UPDATE retry_of + updated_at；0 行返 ErrJobNotFound
//   List          SELECT ... WHERE [workspace_id] [status] ORDER BY created_at DESC
//                 LIMIT size OFFSET (page-1)*size + COUNT(*) total（分页默认 page1/size20/max100）
//   ListByStatus  SELECT ... WHERE status = ANY($1)
func (s *PgxJobsStore) Create(ctx context.Context, r JobRecord) error
func (s *PgxJobsStore) GetByID(ctx context.Context, id string) (JobRecord, error)
func (s *PgxJobsStore) UpdateStatus(ctx context.Context, id, status string) error
func (s *PgxJobsStore) UpdateHeartbeat(ctx context.Context, id string, t time.Time) error
func (s *PgxJobsStore) UpdateSync(ctx context.Context, id string, syncErr string, syncedAt time.Time) error
func (s *PgxJobsStore) SetRetryOf(ctx context.Context, id, originalJobID string) error
func (s *PgxJobsStore) List(ctx context.Context, filter JobsListFilter) ([]JobRecord, int, error)
func (s *PgxJobsStore) ListByStatus(ctx context.Context, statuses []string) ([]JobRecord, error)
```

**main.go 装配（store 选择 + lifecycle）**：

```go
// 选择逻辑（可抽 selectJobsStore 便于单测）：
//   backend := os.Getenv("CONSOLE_API_JOBS_STORE")   // 默认 ""（InMemory）
//   switch backend {
//   case "pgx":
//       dsn := os.Getenv("CONSOLE_API_DATABASE_URL")  // 必填（pgx 模式）
//       db, err := store.OpenPool(ctx, dsn)           // err → log.Fatalf（fail-fast，不静默回退）
//       if err := migration.Up(ctx, db, store_migration.MigrationsFS); err != nil { log.Fatalf(...) }
//       jobsStore = store.NewPgxJobsStore(db)
//       // defer db.Close() 绑 ctx（进程退出释放连接池）
//   default: // "" 或未知值
//       jobsStore = store.NewInMemoryJobsStore()       // out-of-box 默认，零 PG
//   }
```

> DSN env 名 `CONSOLE_API_DATABASE_URL`（与项目 `CONSOLE_API_*` 前缀一致）；集成测试 fallback DSN `postgres://console:console@localhost:5432/contextforge_console`（docker-compose postgres creds，实施时核对 compose）。

## 6. Acceptance Criteria

<!-- 模式 A：已基于 issue #41 + ADR-003 + 用户决策推导完整写出。review 发现偏差直接改内容，勿删本注释，勿混合 <TBD> 写法。 -->

- [ ] **AC1** (issue #41 / ADR-003 D3 持久化): `PgxJobsStore` 1:1 实现 `JobsStore` 8 方法 over `*sql.DB`，集成测试（真 PG）下 8 方法 round-trip 正确：`Create`→`GetByID` 取回全字段一致；`UpdateStatus/Heartbeat/Sync/SetRetryOf` 改后可读回；`List` 分页 + total + CreatedAt DESC；`ListByStatus` 过滤；`GetByID` 不存在返 `ErrJobNotFound`；`var _ JobsStore = (*PgxJobsStore)(nil)` 编译期断言不破。
- [ ] **AC2** (重启持久化 / issue #41 核心价值): 集成测试中，`Create` 后用**新 `PgxJobsStore` 实例**（同库，模拟进程重启）`GetByID` 仍取回该 record（InMemory 做不到）。
- [ ] **AC3** (env opt-in 选择 / 默认不变): `selectJobsStore`（或等价 main.go 逻辑）—— `CONSOLE_API_JOBS_STORE` 未设 / 非 `pgx` → 返 `InMemoryJobsStore`（默认，不碰 DB）；`=pgx` → 走 pgx 路径。单测覆盖默认分支返 InMemory（无需 PG）。
- [ ] **AC4** (pgx 模式 fail-fast): `=pgx` 但 PG 不可达（坏 DSN）→ `OpenPool`/ping 返 error → main.go fatal 退出（**不静默回退 InMemory**，因用户显式 opt-in）。单测覆盖坏 DSN → error。
- [ ] **AC5** (out-of-box 不破 / 零新依赖 / R7): 默认（不设 env）`go run` + phase-3 §6 mock smoke 零 PG 跑通不回归；`go vet ./...` + `go build` 过；无新第三方依赖（pgx stdlib + golang-migrate 均已在 go.mod，go.sum 不变）；集成测试 `//go:build integration` + `INTEGRATION_TEST=1` 门，CI 默认不跑。

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-3.4.1 | - | TEST-3.4.1 (integration) | runtime-smoke | Spec Ready |
| AC2 | SCEN-3.4.1 | - | TEST-3.4.2 (integration) | runtime-smoke | Spec Ready |
| AC3 | SCEN-3.4.2 | TEST-3.4.3 | - | unit-test | Spec Ready |
| AC4 | SCEN-3.4.2 | TEST-3.4.4 | - | unit-test | Spec Ready |
| AC5 | - | - | phase-3 §6 smoke + go vet | typecheck + runtime-smoke | Spec Ready |

## 8. Risks

- **R-arch**（issue 措辞 vs 既定约定，已定位）：issue #41 说「暴露 `*pgxpool.Pool`」，但本仓既定是 **`database/sql` + `pgx/v5/stdlib`**（task-1.4 §54-59「用 database/sql 避免锁死 pgx 原生 API」，migration runner 吃 `*sql.DB`）。**本 spec 强制用 `*sql.DB`**（非 pgxpool 原生），与 migration runner + 既有约定一致，避免双连接体系。
- **R-default**（破 out-of-box，已缓解）：若默认切 pgx 会破 `go run` / phase-3 mock smoke / dev 零 PG。**缓解（用户决策）**：env opt-in，默认 InMemory；AC5 守门"默认行为不回归"。
- **R-migration-embed**（生产 embed 缺失，中）：migration 现仅测试侧 `go:embed`（调查 strand-2）。生产 startup 应用 migration 需**生产侧 embed**（新 `store/migration/embed.go`）。实施时核对：若已有生产 embed 则复用，否则新增。
- **R-test-no-ci**（集成测试不进 CI）：pgx SQL 正确性由 `//go:build integration` 测试 + runtime-smoke 验，CI 默认不跑（无 PG service）。**这是既定惯例（task-7.3），非缺口**；§9 runtime-smoke 由主 Agent 手动跑（docker PG）留证据。
- **R-dsn-creds**（DSN/creds，低）：集成测试 + runtime-smoke 用 docker-compose postgres creds（fallback `postgres://console:console@localhost:5432/contextforge_console`）；实施时核对 compose 实际 creds/db 名。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh  <!-- AC5：go vet + tsc -->
- **Unit**: bash tools/s2v-unit-test.sh  <!-- AC3/AC4 选择逻辑（无需 PG）-->
- **Runtime smoke**: ① `INTEGRATION_TEST=1 CONSOLE_API_DATABASE_URL=<docker DSN> go test -tags=integration ./internal/store/...`（AC1/AC2，8 方法 + 重启持久化，需 docker PG）；② server `CONSOLE_API_JOBS_STORE=pgx` 起 → 创建 job → 重启 → GET job 仍在（持久化端到端）  <!-- AC1/AC2；手动/Gate 跑，docker PG -->

> §9 仅列 adapter 已填实命令字段（install/typecheck/unit）；Integration + Runtime smoke 为本 task 特有验证项（adapter §Commands 对应槽位 N/A），由本 spec §9 直列、主 Agent 手动跑留证据（同 task-3.3 runtime-smoke 模式）。

## 10. Completion Notes

- **完成日期**：`<TBD-after-impl>`
- **改动文件**：`<TBD-after-impl>`
- **commit 列表**：`<TBD-after-impl>`
- **§9 Verification 结果**：`<TBD-after-impl>`
- **剩余风险 / 未做项**：`<TBD-after-impl>`
- **下游 task 影响**：`<TBD-after-impl>`
