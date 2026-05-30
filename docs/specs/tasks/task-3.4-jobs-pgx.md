# Task `3.4`: `jobs-pgx`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-30（主 Agent 推 Draft→Ready —— issue #41 v1.x 收口，AC 由 issue #41 + ADR-003 D3 持久化承诺 + task-3.1 §10「JobsStore 切真 PG 后置 v1.x」推导；落地路径经 5 路并行调查 + spec reviewer 修正 1 处 blocking：**driver 用 lib/pq 非 pgx**（pgx 不在 go.mod；lib/pq 已在 go.sum 间接依赖且 golang-migrate/postgres 本为 `*pq.Error` 设计），架构用 `*sql.DB` 非 `*pgxpool.Pool`；范围 + 默认姿态经用户 2026-05-30 决策：**只 jobs（关 #41）** + **env opt-in，默认仍 InMemory**）。

**Priority**: P3（v1.x deferred follow-up；不阻塞主线，phase-3 已 Done）
**Owner**: `tajiaoyezi`（实施 worker：solo-autonomous tier = 主 Agent 自身）
**Related Phase**: Phase 3 (`docs/specs/phases/phase-3-workspace-index.md`)
**Related Issue**: [#41](https://github.com/tajiaoyezi/ContextForge-Console/issues/41) — `v1.x: JobsStore InMemory → pgxJobsStore 切换`
**Dependencies**: task-1.4 store（migration runner `migration.Up(ctx, *sql.DB, fs.FS)` + 0002_jobs schema + **golang-migrate + lib/pq（间接）已在 go.mod**）；task-3.1 jobs（`JobsStore` 接口 8 方法 + `JobRecord` + `InMemoryJobsStore` 对照实现 + migration 0002_jobs.{up,down}.sql）

> **命名说明**：issue #41 称「pgxJobsStore」，但**实现用 `database/sql` + `lib/pq` driver**（非 pgx）—— 理由见 §5 / §8 R-arch（pgx 不在 go.mod；lib/pq 已在 go.sum 间接依赖；golang-migrate postgres driver 的错误分类基于 `*pq.Error`）。Store 类型命名 **`PgJobsStore`**（PostgreSQL，driver 无关语义）；task 文件名留 `jobs-pgx`（issue #41 标签溯源）。

## 1. Background

task-3.1 jobs 的 `JobsStore` v1.0 用 `InMemoryJobsStore`（map + `sync.RWMutex` 进程内单例），进程重启即丢任务历史；reviewer PR #40 判定 v1.0 deferred 合规（migration 0002 schema + interface + 编译期断言 + spec §10 自报「切 pgx 后置 v1.x」，迁移路径明确），落 issue #41 跟 v1.x。本 task 兑现 **ADR-003 D3**（IndexJob metadata 持久化到 PostgreSQL；重启可查任务历史；多副本 console-api 共享状态）。

**范围限定（用户决策 2026-05-30）**：只做 **jobs**（关 #41）。pool 基础设施虽为 3 store（jobs/memory_ops/eval_runs）共享，但 memory_ops/eval_runs 的 PG 切换留各自未来 issue（本 task 建好基础设施后它们后续很便宜）。

**默认姿态（用户决策 2026-05-30）**：**env opt-in，默认仍 InMemory** —— 不破 out-of-box（`go run` / phase-3 mock smoke / 本地零 PG 开发仍能跑）；production 设 `CONSOLE_API_JOBS_STORE=pg` 才用 PG 得持久化。

## 2. Goal

新增 `store.PgJobsStore`（基于 `*sql.DB` + lib/pq driver，1:1 实现 `JobsStore` 8 方法，落 migration 0002_jobs schema）+ pool 构造器 + 启动期 migration 应用 + main.go 经 `CONSOLE_API_JOBS_STORE` env 选择 store backend（默认 InMemory，`=pg` 切 PgJobsStore）；切 PG 后 IndexJob metadata 跨进程重启持久化。

## 3. Scope

### In Scope

- **`console-api/internal/store`（pool + PG jobs store）**：

  | 改动 | 文件 | 内容 |
  |---|---|---|
  | pool 构造器 | 新 `store/pool.go` | `OpenPool(ctx, dsn) (*sql.DB, error)`：`sql.Open("postgres", dsn)`（lib/pq 注册 `postgres` driver，需 `_ "github.com/lib/pq"` blank import）+ `PingContext` 探活 + 连接池参数（SetMaxOpenConns / SetMaxIdleConns / SetConnMaxLifetime 合理默认）；失败返 error（caller fail-fast） |
  | migration embed | 新 `store/migration/embed.go` | `//go:embed migrations/*.sql` 暴露 `MigrationsFS embed.FS`（现仅测试侧 `migration_test.go` embed `testMigrationsFS`；生产 startup 应用需**生产侧 embed**） |
  | PG jobs store | 新 `store/pg_jobs.go` | `PgJobsStore` 实现 `JobsStore` 全 8 方法 over `*sql.DB`，SQL **枚举 0002_jobs 全列**（含 stage / processed_files / total_files / failed_files / skipped_files / last_sync_error / last_synced_at；`metadata`/`schema_version` 列无 JobRecord 字段 → insert 取默认、select 不取）；`GetByID` 无行返 `ErrJobNotFound`；`Create` PK 冲突返 error；`List` 分页 + total count + created_at DESC；`ListByStatus` 用 `pq.Array(statuses)` 绑 `= ANY($1)`；编译期断言 `var _ JobsStore = (*PgJobsStore)(nil)` |
  | 集成测试 | 新 `store/pg_jobs_integration_test.go` | `//go:build integration` + `INTEGRATION_TEST=1` 门 + 连真 PG（`DATABASE_URL` 或 fallback DSN）→ 应用 migration → 8 方法 round-trip（**全字段一致**）+ 重启持久化语义（新 store 实例读同库旧 record 仍在） |

- **`console-api/cmd/console-api/main.go`（store 选择 + lifecycle）**：经 `CONSOLE_API_JOBS_STORE` env 选 backend —— 未设 / 非 `pg` → `NewInMemoryJobsStore()`（默认，零 PG）；`=pg` → `OpenPool` + `migration.Up` + `NewPgJobsStore(db)`，`defer db.Close()` 绑 ctx 生命周期；`=pg` 但 PG 不可达 → **fatal error 退出**（用户显式 opt-in 即不静默回退 InMemory）。
- **选择逻辑单测**（CI 可跑，无需 PG）：`selectJobsStore` 默认分支返 InMemory；`=pg` + 坏 / 不可达 DSN → ping 失败返 error（fail-fast）。

### Out Of Scope

- ❌ **memory_ops / eval_runs 的 PG 切换** —— 共享 pool 基础设施本 task 建好，但那两个 store 的 PG 实现留各自未来 issue（用户决策 jobs-only）。
- ❌ **改 `JobsStore` 接口 / `JobRecord` / 转换器 / `service` / `reconciler`** —— 接口稳定，PgJobsStore 是 add-only 第二实现；service/reconciler 经依赖注入 `JobsStore` 接口零感切换。
- ❌ **pgx 原生 / pgxpool** —— 用既有 lib/pq（§8 R-arch）；不引入 pgx（新依赖 + golang-migrate 错误分类不匹配）。
- ❌ **pg-first fail-fast 默认 / 自动探测 PG 回退** —— 用户决策 env opt-in（默认 InMemory）；不改 out-of-box。
- ❌ **把集成测试塞进 CI** —— 既定惯例 `//go:build integration` + `INTEGRATION_TEST=1`，CI（无 PG service）默认不跑；不引入 testcontainers（R7 禁动 go.sum）。
- ❌ **连接池调优 / 读写分离 / 多副本协调锁 / Redis 缓存层** —— v1.x 单副本 + PG 持久化主路径足够。

## 4. Users / Actors

- **运维 / 部署者**：production 设 `CONSOLE_API_JOBS_STORE=pg` + `DATABASE_URL` → console-api 重启 / 多副本下任务 metadata 不丢、可查、共享。
- **本地开发者**：默认（不设 env）仍 InMemory，`go run` / phase-3 mock smoke 零 PG 跑通（out-of-box 不破）。
- **service / reconciler（task-3.1）**：经注入的 `JobsStore` 接口消费，对 InMemory vs Pg 实现零感（D1 依赖注入）。

## 5. Behavior Contract

`PgJobsStore` 1:1 实现 `JobsStore` 8 方法 over `*sql.DB`（lib/pq），落 0002_jobs schema，语义与 `InMemoryJobsStore` 等价（`ErrJobNotFound` / 分页 / created_at DESC / 时间戳管理）；main.go 经 `CONSOLE_API_JOBS_STORE` env 选 backend（默认 InMemory，`=pg` 切 Pg 且 PG 不可达 fail-fast）；切 PG 后 metadata 跨重启持久化。**out-of-box 默认行为逐字节不变**。

### 5.1 Required Reading

- 本 task issue：[#41](https://github.com/tajiaoyezi/ContextForge-Console/issues/41)（Pre-existing artifacts + Work to do）
- 上游 spec：`docs/specs/tasks/task-1.4-store.md`（store / migration 选型）+ `docs/specs/tasks/task-3.1-jobs.md`（`JobsStore` 接口语义 + InMemory 对照 + §10「切 PG 后置 v1.x」）+ `docs/specs/tasks/task-7.3-integration.md`（`//go:build integration` + `INTEGRATION_TEST=1` 集成测试惯例）
- ADR：`docs/decisions/adr-003-postgres-redis-persistence.md`（D3 持久化）+ `docs/decisions/adr-005-secure-by-default.md`（env 显式 opt-in）
- 代码对照（**只读**）：`console-api/internal/store/jobs.go`（`JobsStore` 8 方法 + `JobRecord` + `ToIndexJob`/`FromIndexJob` + `JobsListFilter` + `ErrJobNotFound` + `InMemoryJobsStore` 全实现，含时间戳/分页语义对照）+ `console-api/internal/store/migration/migration.go`（`Up(ctx, *sql.DB, fs.FS)`）+ `console-api/internal/store/migration/migrations/0002_jobs.up.sql`（schema 全列）+ `console-api/cmd/console-api/main.go`（store 装配序 L120-149 + `jobs.NewService(adapter, jobsStore, hub, cfg)` 注入点）
- 既有集成测试惯例：`console-api/test/integration/*_test.go`（build tag + env 门 + DSN fallback）；`docker-compose.yml`（postgres service creds + `DATABASE_URL` 接线）；`.env.example`（DB creds）

### 5.2 Imports

- **Go 标准库**：`context`、`database/sql`、`embed`、`fmt`、`time`、`errors`、`os`（main.go env）
- **已在 go.mod / go.sum（本 task 不新增模块 — R7 不触发，无 go.sum delta）**：
  - `github.com/lib/pq`（v1.10.9，现为 golang-migrate 的 `// indirect` 传递依赖；本 task 加 `_ "github.com/lib/pq"` blank import 注册 `postgres` driver，复用现有 go.sum 条目）
  - `github.com/golang-migrate/migrate/v4`（+ `/database/postgres` + `/source/iofs`，migration runner 已用）
- **严禁新增第三方依赖**：❌ pgx（不在 go.mod；引入 = 新模块 + go.sum delta + golang-migrate 错误分类不匹配）；❌ testcontainers / sqlmock（R7 禁动 go.sum）。

> 本 task **不新增模块、不改 go.sum**：lib/pq 已在依赖树（go.sum 有）。若 `go mod tidy` 把 lib/pq 由 `// indirect` 提为 direct（仅 go.mod 注释/分组变化、**go.sum 不变、无新下载**），该 go.mod 微调可留 feat PR 内（无 go.sum delta，R7 实质不触发），§10 注明即可。如真需新模块 → 写 `NEEDS-DEP-task-3.4.md` 走 R7。

### 5.3 函数签名

**精确签名由实施 worker 在 RED 阶段按本骨架落地**（`<module-path>` = `github.com/tajiaoyezi/ContextForge-Console`）。

```go
package store

import (
    "context"
    "database/sql"
    "time"

    _ "github.com/lib/pq" // 注册 "postgres" driver（已在 go.sum 间接依赖）
    "github.com/lib/pq"   // pq.Array 给 ListByStatus 的 = ANY($1)

    "<module-path>/console-api/internal/coreadapter/contractv1"
)

// ────────── pool (store/pool.go) ──────────

// OpenPool 开 *sql.DB（lib/pq "postgres" driver）+ Ping 探活；失败返 error（caller fail-fast）。
//   - dsn: postgres://user:pass@host:port/db?sslmode=disable
//   - 设合理连接池默认（SetMaxOpenConns / SetMaxIdleConns / SetConnMaxLifetime）
func OpenPool(ctx context.Context, dsn string) (*sql.DB, error)

// ────────── migration embed (store/migration/embed.go) ──────────

// MigrationsFS 暴露 migrations/*.sql 给生产 startup 应用（现仅测试侧 testMigrationsFS embed）。
//   //go:embed migrations/*.sql
//   var MigrationsFS embed.FS

// ────────── PgJobsStore (store/pg_jobs.go) ──────────

// PgJobsStore 是 JobsStore 的 PostgreSQL 实现（v1.x；over *sql.DB / lib/pq）。
// 语义与 InMemoryJobsStore 等价（ErrJobNotFound / 分页 / created_at DESC / 时间戳）。
type PgJobsStore struct {
    db *sql.DB
}

var _ JobsStore = (*PgJobsStore)(nil) // 编译期断言（与 InMemory 同接口）

// NewPgJobsStore 建 store（db 由 caller OpenPool + migration.Up 后注入）。
func NewPgJobsStore(db *sql.DB) *PgJobsStore

// 8 方法 1:1 实现 JobsStore（SQL 枚举 0002_jobs 全列，位置参数化防注入）：
//   Create        INSERT 全 JobRecord 列（id/workspace_id/status/trigger_source/stage/
//                 processed_files/total_files/failed_files/skipped_files/error_message/
//                 started_at/finished_at/last_heartbeat_at/retry_of/last_sync_error/
//                 last_synced_at）；created_at/updated_at 由 PG NOW() 或 Go time.Now() —— **二选一统一**
//                 （推荐 RETURNING created_at, updated_at 回扫，避免 Go nanosec vs PG TIMESTAMPTZ 精度漂移）；
//                 PK 冲突返 error
//   GetByID       SELECT 全列；无行返 ErrJobNotFound
//   UpdateStatus  UPDATE status + updated_at=NOW()；0 行返 ErrJobNotFound
//   UpdateHeartbeat UPDATE last_heartbeat_at + updated_at；0 行返 ErrJobNotFound
//   UpdateSync    UPDATE last_sync_error + last_synced_at + updated_at；0 行返 ErrJobNotFound
//   SetRetryOf    UPDATE retry_of + updated_at；0 行返 ErrJobNotFound
//   List          SELECT 全列 WHERE [workspace_id=$] [status=$] ORDER BY created_at DESC
//                 LIMIT size OFFSET (page-1)*size + 单独 COUNT(*) total（分页默认 page1/size20/max100）
//   ListByStatus  SELECT 全列 WHERE status = ANY($1)，参数 pq.Array(statuses)
func (s *PgJobsStore) Create(ctx context.Context, r JobRecord) error
func (s *PgJobsStore) GetByID(ctx context.Context, id string) (JobRecord, error)
func (s *PgJobsStore) UpdateStatus(ctx context.Context, id, status string) error
func (s *PgJobsStore) UpdateHeartbeat(ctx context.Context, id string, t time.Time) error
func (s *PgJobsStore) UpdateSync(ctx context.Context, id string, syncErr string, syncedAt time.Time) error
func (s *PgJobsStore) SetRetryOf(ctx context.Context, id, originalJobID string) error
func (s *PgJobsStore) List(ctx context.Context, filter JobsListFilter) ([]JobRecord, int, error)
func (s *PgJobsStore) ListByStatus(ctx context.Context, statuses []string) ([]JobRecord, error)
```

**main.go 装配（store 选择 + lifecycle）**：

```go
// 选择逻辑（可抽 selectJobsStore 便于单测）：
//   backend := os.Getenv("CONSOLE_API_JOBS_STORE")   // 默认 ""（InMemory）
//   switch backend {
//   case "pg":
//       dsn := os.Getenv("DATABASE_URL")              // 与 docker-compose 接线一致（见下注）
//       db, err := store.OpenPool(ctx, dsn)           // err → log.Fatalf（fail-fast，不静默回退）
//       if err := migration.Up(ctx, db, migration.MigrationsFS); err != nil { log.Fatalf(...) } // 注意 dirty-state（§8 R-dirty）
//       jobsStore = store.NewPgJobsStore(db)
//       // defer db.Close() 绑 ctx（进程退出释放连接池）
//   default: // "" 或未知值
//       jobsStore = store.NewInMemoryJobsStore()       // out-of-box 默认，零 PG
//   }
```

> **DSN env**：用 `DATABASE_URL`（docker-compose.yml 已向 console-api 接线 `DATABASE_URL`；reviewer 实证 `CONSOLE_API_DATABASE_URL` 无人设）。实施时若 `.env.example` 缺 `DATABASE_URL` 则补一行示例（注释默认走 InMemory）。fallback / 集成测试 DSN：`postgres://console:console@localhost:5432/contextforge_console?sslmode=disable`（docker-compose postgres creds，已核对 §8 R-dsn-creds）。

## 6. Acceptance Criteria

<!-- 模式 A：已基于 issue #41 + ADR-003 + 用户决策 + spec review 推导完整写出。review 发现偏差直接改内容，勿删本注释，勿混合 <TBD> 写法。 -->

- [ ] **AC1** (issue #41 / ADR-003 D3 持久化): `PgJobsStore` 1:1 实现 `JobsStore` 8 方法 over `*sql.DB`(lib/pq)，集成测试（真 PG）下 8 方法 round-trip 正确：`Create`→`GetByID` 取回**全字段一致**（含 stage / 各 *_files / retry_of / last_sync_error / last_synced_at）；`UpdateStatus/Heartbeat/Sync/SetRetryOf` 改后可读回；`List` 分页 + total + created_at DESC；`ListByStatus` 过滤；`GetByID` 不存在返 `ErrJobNotFound`；`var _ JobsStore = (*PgJobsStore)(nil)` 编译期断言不破。
- [ ] **AC2** (重启持久化 / issue #41 核心价值): 集成测试中，`Create` 后用**新 `PgJobsStore` 实例**（同库，模拟进程重启）`GetByID` 仍取回该 record（InMemory 做不到）。
- [ ] **AC3** (env opt-in 选择 / 默认不变): `selectJobsStore`（或等价 main.go 逻辑）—— `CONSOLE_API_JOBS_STORE` 未设 / 非 `pg` → 返 `InMemoryJobsStore`（默认，不碰 DB）；`=pg` → 走 PG 路径。单测覆盖默认分支返 InMemory（无需 PG）。
- [ ] **AC4** (pg 模式 fail-fast): `=pg` 但 PG 不可达（坏 / 不可达 DSN）→ `OpenPool` ping 返 error → main.go fatal 退出（**不静默回退 InMemory**，因用户显式 opt-in）。单测覆盖坏 DSN → error。
- [ ] **AC5** (out-of-box 不破 / 零新模块 / R7): 默认（不设 env）`go run` + phase-3 §6 mock smoke 零 PG 跑通不回归；`go vet ./...` + `go build` 过；**不新增第三方模块、go.sum 不变**（lib/pq 已在 go.sum 间接依赖，blank import 复用）；集成测试 `//go:build integration` + `INTEGRATION_TEST=1` 门，CI 默认不跑。

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-3.4.1 | - | TEST-3.4.1 (integration) | runtime-smoke | Done |
| AC2 | SCEN-3.4.1 | - | TEST-3.4.2 (integration) | runtime-smoke | Done |
| AC3 | SCEN-3.4.2 | TEST-3.4.3 | - | unit-test | Done |
| AC4 | SCEN-3.4.2 | TEST-3.4.4 | - | unit-test | Done |
| AC5 | - | - | phase-3 §6 smoke + go vet | typecheck + runtime-smoke | Done |

## 8. Risks

- **R-arch**（driver 选型，已定位 + reviewer 实证）：issue #41 说「pgxJobsStore / 暴露 `*pgxpool.Pool`」，但 **pgx 不在 go.mod**（go.sum 无 jackc），而 **lib/pq v1.10.9 已在**（golang-migrate `// indirect`），且 golang-migrate/postgres driver 的错误分类基于 `*pq.Error`（lib/pq 类型）。**本 spec 强制 `database/sql` + lib/pq + `*sql.DB`**（非 pgx / 非 pgxpool）：零新模块、go.sum 不变、与 migration runner 一致。
- **R-default**（破 out-of-box，已缓解）：默认切 PG 会破 `go run` / phase-3 mock smoke / dev 零 PG。**缓解（用户决策）**：env opt-in，默认 InMemory；AC5 守门"默认行为不回归"。
- **R-migration-embed**（生产 embed 缺失，已定位）：migration 现仅测试侧 `go:embed`（`migration_test.go` testMigrationsFS），**生产无 embed**。生产 startup 应用 migration 须新增 `store/migration/embed.go` 暴露 `MigrationsFS`（§3/§5.3）。
- **R-dsn-port**（compose postgres 无 host port，reviewer 实证）：`docker-compose.yml` 的 postgres service **未发布 host port**（无 `ports:`，只 console-api/console-web/contextforge 暴露）。故集成测试 / runtime-smoke 的 `localhost:5432` **打不到 compose stack**。实施时二选一：① 独立 `docker run -p 5432:5432 -e POSTGRES_DB=contextforge_console -e POSTGRES_USER=console -e POSTGRES_PASSWORD=console postgres:16-alpine`；② 临时给 compose postgres 加 `ports: ["5432:5432"]`（不提交）。§9 runtime-smoke 注明。
- **R-dirty**（golang-migrate dirty-state，中）：若上次 `migration.Up` 半应用留 `schema_migrations.dirty=true`，`m.Up()` 返 `ErrDirty`（非 `ErrNoChange`）→ `migration.Up` 传播 → startup fatal。对持久卷反复 runtime-smoke 可能卡住。**缓解**：runtime-smoke 用全新库 / `docker run` 一次性容器；卡住时手动 `force`/drop schema_migrations。v1.x 单次运行可接受。
- **R-dsn-creds**（DSN/creds，已核对）：docker-compose postgres `POSTGRES_DB=contextforge_console` / `USER=console` / `PASSWORD=console`（compose + `.env.example` 一致）→ fallback DSN creds 正确。
- **R-listbystatus-array**（lib/pq 数组绑定，已定位）：`ListByStatus` 的 `WHERE status = ANY($1)` 在 lib/pq 下须传 `pq.Array(statuses)`（非裸 slice）。其余查询全位置参数化、注入安全。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh  <!-- AC5：go vet + tsc -->
- **Unit**: bash tools/s2v-unit-test.sh  <!-- AC3/AC4 选择逻辑（无需 PG）-->
- **Runtime smoke**: 需 docker PG（见 R-dsn-port，独立 `docker run -p 5432:5432 postgres:16-alpine` 或临时 compose 加 port）：① `INTEGRATION_TEST=1 DATABASE_URL=<DSN> go test -tags=integration ./internal/store/...`（AC1/AC2，8 方法 + 重启持久化）；② server `CONSOLE_API_JOBS_STORE=pg DATABASE_URL=<DSN>` 起 → 创建 job → 重启 → GET job 仍在（持久化端到端）  <!-- AC1/AC2；主 Agent 手动跑留证据 -->

> §9 仅列 adapter 已填实命令字段（install/typecheck/unit）；Runtime smoke 为本 task 特有验证项（adapter §Commands 对应槽位 N/A），由本 spec §9 直列、主 Agent 手动跑留证据（同 task-3.3 runtime-smoke 模式）。集成测试 `//go:build integration` 经此 runtime-smoke 步执行（CI 默认不跑）。

## 10. Completion Notes

- **完成日期**：2026-05-30
- **改动文件**：
  - `console-api/internal/store/pool.go`（新增：`OpenPool` —— lib/pq `postgres` driver + Ping + 连接池参数）
  - `console-api/internal/store/pg_jobs.go`（新增：`PgJobsStore` 8 方法 over `*sql.DB` + `scanJobRecord`/`execAffectOne` helper + 编译期断言）
  - `console-api/internal/store/select.go`（新增：`SelectJobsStore` env 选择 —— 默认 InMemory / `=pg` 切 Pg + migration 独立连接 + fail-fast）
  - `console-api/internal/store/migration/embed.go`（新增：生产侧 `//go:embed migrations/*.sql` → `MigrationsFS`）
  - `console-api/internal/store/migration/upto.go`（新增：`UpTo` up-only 迁到指定版本 —— jobs 只迁 0002，规避 0004 预存 bug）
  - `console-api/internal/store/select_test.go`（新增：TEST-3.4.3/3.4.3b/3.4.4 选择逻辑单测，CI 跑）
  - `console-api/internal/store/pg_jobs_integration_test.go`（新增：TEST-3.4.1/3.4.2 `//go:build integration` 真 PG 测试）
  - `console-api/cmd/console-api/main.go`（修改：store 装配改 `store.SelectJobsStore(ctx, env, dsn)` + `defer cleanup`）
- **commit 列表**：
  - `c718056` test(store): 加 TEST-3.4.1~3.4.4 RED + §5.3 骨架
  - `2ad6809` feat(store): 实现 PgJobsStore 8 方法 + OpenPool + SelectJobsStore + main.go env 选择
  - `b4c83cf` fix(store): jobs pg 经 UpTo(2) 迁移 + migration 独立连接
- **§9 Verification 结果**：
  - install: ✅（bash tools/s2v-install.sh — go mod download + pnpm install 全过；**go.sum 零改**，lib/pq 复用既有间接依赖）
  - typecheck: ✅（bash tools/s2v-typecheck.sh — go vet ./...（lib/pq 编译过，AC5 无新模块）+ tsc --noEmit）
  - unit-test: ✅ console-api go test ./... 全包 ok / 0 failed（含 TEST-3.4.3/3.4.3b/3.4.4 选择逻辑；集成测试 `//go:build integration` 被默认 go test 排除）+ console-web vitest 107 passed / 24 文件
  - runtime-smoke: ✅ 真 docker PG（`postgres:16-alpine` -p 5432:5432）实测 —— ① 集成测试 `INTEGRATION_TEST=1 DATABASE_URL=... go test -tags=integration ./internal/store/`：TEST-3.4.1 8 方法 round-trip 全字段一致 + TEST-3.4.1b Update*/ErrJobNotFound + TEST-3.4.1c List 分页/total/order + ListByStatus + **TEST-3.4.2 新实例读同库旧 record（重启持久化）全 PASS**；② **服务重启端到端**：`CONSOLE_API_JOBS_STORE=pg` 起 server → POST /jobs (job-mock-1) → kill → 重启 → GET /jobs **仍含 job-mock-1**（PG 持久化，InMemory 会丢）
- **剩余风险 / 未做项**：
  - ⚠️ **发现并规避一个预存 migration bug**（非本 task 引入）：`0001_init` 建了占位表 `eval_runs`（generic schema），`0004_eval_runs`（task-6.1）复用同名 → `CREATE TABLE IF NOT EXISTS` 成 no-op，后续 `CREATE INDEX(started_at)` 在缺列占位表上失败。**首次对真 PG 全量 migrate 才暴露**（migration 单测用 fake driver）。属 eval_runs/init migration（task-6.1/task-1.4）非 jobs；本 task 用 `UpTo(2)` 只迁 jobs migration 规避，**该 bug 仍在、建议起独立 issue 修**（0001 删占位 eval_runs/index_jobs/memory_operations，或 0004 先 DROP）—— memory_ops/eval_runs 将来切 pg 前必须先修
  - memory_ops / eval_runs 仍 InMemory（用户 jobs-only scope；各留未来 issue，可复用本 task 的 `OpenPool`/`UpTo`/`SelectJobsStore` 基础设施）
  - R-dirty：migrate 中断留 `schema_migrations.dirty=true` → startup fatal；缓解用一次性库 / 手动 force（v1.x 单次运行可接受）
  - lib/pq 处维护模式（稳定，足够 v1.x；如需 pgx 原生需走 R7 加依赖 + 适配 golang-migrate 错误分类）
  - `.env.example` 未补 `DATABASE_URL` 示例行（默认 InMemory 不需要；production 用 pg 时由运维设 env，docker-compose 已接线 `DATABASE_URL`）
- **下游 task 影响**：无（add-only 第二 `JobsStore` 实现，不改接口 / service / reconciler / contractv1；service/reconciler 经依赖注入零感切换）。memory_ops/eval_runs 的 pg 切换可复用本 task pool/UpTo/select 基础设施（但须先修上述 0004 migration bug）
