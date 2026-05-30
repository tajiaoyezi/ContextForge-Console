# Task `5.2`: `pg-memory-ops`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-30（主 Agent 推 Draft→Ready —— ADR-003 D3 持久化三件套之 memory_ops 收口；AC 由 ADR-003 D3 持久化承诺 + task-5.1 §10「切 pgxMemoryOpsStore 留 v1.x」+ 2026-05-30 backlog 审计推导。落地路径**精确镜像 task-3.4（jobs-pgx）已 ship 模式**：`database/sql` + lib/pq + `*sql.DB`（非 pgx），复用 task-3.4 建的 `OpenPool` / `migration.MigrationsFS` / `SelectJobsStore` 基础设施；范围 + 默认姿态经用户 2026-05-30 决策：**per-store env 开关**（`CONSOLE_API_MEMORY_OPS_STORE`，独立于 jobs 的 `CONSOLE_API_JOBS_STORE`）+ **env opt-in，默认仍 InMemory**）。

**Priority**: P2（v1.x deferred follow-up；ADR-003 D3 持久化三件套之 memory_ops，jobs 已由 task-3.4 ship；不阻塞主线，phase-5 已 Done）
**Owner**: `tajiaoyezi`（实施 worker：solo-autonomous tier = 主 Agent 自身）
**Related Phase**: Phase 5 (`docs/specs/phases/phase-5-memory-ops.md`)
**Related Issue**: 无现成 GitHub issue —— AC 由 ADR-003 D3 + task-5.1 §10 自报「切 pgxMemoryOpsStore 留 v1.x」+ 2026-05-30 backlog 审计（30-agent 复核：memory_ops 进程内 map 重启即丢、违反 D3）推导
**Dependencies**: task-1.4 store（migration runner `migration.Up(ctx, *sql.DB, fs.FS)` + 0003_memory_ops schema + golang-migrate + lib/pq 已在 go.mod）；task-3.4 jobs-pgx（**复用** `store.OpenPool` + `migration.MigrationsFS`（embed.go）+ `SelectJobsStore` 镜像模式 + lib/pq 已提为 direct dep）；task-5.1 memory（`MemoryOpsStore` 接口 3 方法 + `MemoryOpRecord` + `InMemoryMemoryOpsStore` 对照实现 + `ErrMemoryOpNotFound` + migration 0003_memory_ops.{up,down}.sql）；task-1.6 migration-init-fix（0001 占位 `eval_runs` collision 已修 → 全量 `migration.Up`（0001→latest）在真 PG 干净，本 task 直接用标准 `Up()`）

> **命名说明**：task-5.1 §10 称未来「pgxMemoryOpsStore」，但**实现用 `database/sql` + `lib/pq` driver**（非 pgx）—— 与 task-3.4 同款理由（pgx 不在 go.mod；lib/pq 已在 go.mod 为 direct dep；golang-migrate postgres driver 的错误分类基于 `*pq.Error`）。Store 类型命名 **`PgMemoryOpsStore`**（PostgreSQL，driver 无关语义）；task 文件名 `pg-memory-ops`。

## 1. Background

task-5.1 memory 的 `MemoryOpsStore` v1.0 用 `InMemoryMemoryOpsStore`（map + `sync.RWMutex` 进程内单例），进程重启即丢 memory operation 审计记录（pin / deprecate / soft_delete 的 append-only audit log）；task-5.1 §10 判定 v1.0 deferred 合规（migration 0003 schema + interface + 编译期断言 + 自报「切 pgxMemoryOpsStore 留 v1.x」，迁移路径明确）。本 task 兑现 **ADR-003 D3**（memory operation record 持久化到 PostgreSQL；重启可查审计历史；多副本 console-api 共享状态）。

task-3.4（jobs-pgx）已 ship JobsStore 的 PG 切换，建好可复用的基础设施：`store.OpenPool`（lib/pq pool + Ping）、`store.migration.MigrationsFS`（生产侧 `//go:embed`）、`SelectJobsStore`（env opt-in + 独立 migDB 跑 migration + 独立 store pool + cleanup + fail-fast）。task-1.6 修了 0001 占位 `eval_runs` 与 0004 同名的 collision，使全量 `migration.Up`（0001→latest）在真 PG 干净。故本 task 是**纯 add-only 第二/第三 store 复用既有基础设施**，无新基建。

**范围限定（用户决策 2026-05-30）**：只做 **memory_ops**（eval_runs 是独立 task-6.2，独立 PR）。

**默认姿态（用户决策 2026-05-30）**：**per-store env opt-in，默认仍 InMemory** —— 新增 `CONSOLE_API_MEMORY_OPS_STORE`（独立于 jobs 的 `CONSOLE_API_JOBS_STORE`，精确镜像 jobs 既定模式，不引入统一开关）；不破 out-of-box（`go run` / phase-5 mock smoke / 本地零 PG 开发仍能跑）；production 设 `CONSOLE_API_MEMORY_OPS_STORE=pg` + `DATABASE_URL` 才用 PG 得持久化。

## 2. Goal

新增 `store.PgMemoryOpsStore`（基于 `*sql.DB` + lib/pq driver，1:1 实现 `MemoryOpsStore` 3 方法 Record/List/GetByID，落 migration 0003_memory_ops schema，含 `metadata` JSONB 列的 marshal/unmarshal）+ `SelectMemoryOpsStore` 启动期 env 选择（默认 InMemory，`CONSOLE_API_MEMORY_OPS_STORE=pg` 切 Pg + 独立 migDB 跑 migration + 独立 store pool + fail-fast）+ main.go 接线（替换硬编码 `NewInMemoryMemoryOpsStore`）；切 PG 后 memory operation 审计记录跨进程重启持久化。

## 3. Scope

### In Scope

- **`console-api/internal/store`（PG memory ops store + select）**：

  | 改动 | 文件 | 内容 |
  |---|---|---|
  | PG memory ops store | 新 `store/pg_memory_ops.go` | `PgMemoryOpsStore` 实现 `MemoryOpsStore` 全 3 方法 over `*sql.DB`，SQL **枚举 0003_memory_ops 全列**（id / memory_id / op_type / actor / created_at / schema_version / metadata）；`metadata` JSONB 列经 `json.Marshal`（写）/ `json.Unmarshal`（读 `[]byte`）；`Record` 套用与 InMemory 等价的 Go 侧防御默认（CreatedAt 零值→`time.Now()`、Metadata nil→`{}`、SchemaVersion ""→`"v1"`），PK 冲突返 error；`List` 动态 WHERE [memory_id][op_type][created_at≥since][created_at<until 半开] + ORDER BY created_at DESC + LIMIT（默认 50 / 上限 200，**无 total count** —— `MemoryOpsStore.List` 签名无分页 total，区别于 jobs）；`GetByID` 无行返 `ErrMemoryOpNotFound`；编译期断言 `var _ MemoryOpsStore = (*PgMemoryOpsStore)(nil)` |
  | store 选择 | 新 `store/select_memory_ops.go` | `SelectMemoryOpsStore(ctx, backend, dsn) (MemoryOpsStore, func(), error)` 精确镜像 `SelectJobsStore`：`backend "pg"` → 独立 migDB `OpenPool`+`migration.Up`+close + 独立 store pool `OpenPool` + `NewPgMemoryOpsStore`；任一失败返 error（fail-fast）；默认 / 非 `pg` → `NewInMemoryMemoryOpsStore` + no-op cleanup |
  | 集成测试 | 新 `store/pg_memory_ops_integration_test.go` | `//go:build integration` + `INTEGRATION_TEST=1` 门 + 连真 PG（`DATABASE_URL` 或 fallback DSN）→ 应用 migration → 3 方法 round-trip（**全字段一致**，含 metadata JSONB round-trip）+ List 过滤/排序/limit + 重启持久化语义（新 store 实例读同库旧 record 仍在） |
  | 选择逻辑单测 | 新 `store/select_memory_ops_test.go` | CI 可跑（无需 PG）：默认 / 未知值 → InMemory；`=pg` + 不可达 DSN → ping 失败返 error（fail-fast） |

- **`console-api/cmd/console-api/main.go`（store 选择 + lifecycle）**：`memOpsStore := store.NewInMemoryMemoryOpsStore()`（现 L142）改为经 `CONSOLE_API_MEMORY_OPS_STORE` env 选 backend —— `store.SelectMemoryOpsStore(ctx, os.Getenv("CONSOLE_API_MEMORY_OPS_STORE"), os.Getenv("DATABASE_URL"))` + `defer memOpsStoreCleanup()`；`=pg` 但 PG 不可达 → **fatal error 退出**（用户显式 opt-in 即不静默回退 InMemory）。

### Out Of Scope

- ❌ **eval_runs 的 PG 切换** —— 那是 task-6.2，独立 PR（同款复用基础设施）。
- ❌ **改 `MemoryOpsStore` 接口 / `MemoryOpRecord` / `MemoryOpsFilter` / memory `service`** —— 接口稳定，`PgMemoryOpsStore` 是 add-only 第二实现；service 经依赖注入 `MemoryOpsStore` 接口零感切换。
- ❌ **统一 env 开关**（单个 `CONSOLE_API_STORE_BACKEND` 驱动三 store）—— 用户决策 per-store（2026-05-30），精确镜像 jobs `CONSOLE_API_JOBS_STORE`，不引入第二套约定 / 不 retrofit jobs。
- ❌ **pgx 原生 / pgxpool** —— 用既有 lib/pq（task-3.4 §8 R-arch）；不引入 pgx。
- ❌ **改 migration 0003 schema / 加新 migration** —— 0003_memory_ops 已就位且 task-1.6 后全量 `Up` 干净；本 task 仅消费既有 schema。
- ❌ **把集成测试塞进 CI** —— 既定惯例 `//go:build integration` + `INTEGRATION_TEST=1`，CI（无 PG service）默认不跑。
- ❌ **共享单 pool / 跨 store 协调** —— per-store 独立 pool（镜像 jobs），v1.x 单副本足够。

## 4. Users / Actors

- **运维 / 部署者**：production 设 `CONSOLE_API_MEMORY_OPS_STORE=pg` + `DATABASE_URL` → console-api 重启 / 多副本下 memory operation 审计记录不丢、可查、共享。
- **本地开发者**：默认（不设 env）仍 InMemory，`go run` / phase-5 mock smoke 零 PG 跑通（out-of-box 不破）。
- **memory service（task-5.1）**：经注入的 `MemoryOpsStore` 接口消费，对 InMemory vs Pg 实现零感（D1 依赖注入）。

## 5. Behavior Contract

`PgMemoryOpsStore` 1:1 实现 `MemoryOpsStore` 3 方法 over `*sql.DB`（lib/pq），落 0003_memory_ops schema，语义与 `InMemoryMemoryOpsStore` 等价（`ErrMemoryOpNotFound` / created_at DESC / 半开时间窗 / limit 默认 50 上限 200 / Record 防御默认 / metadata JSONB round-trip）；main.go 经 `CONSOLE_API_MEMORY_OPS_STORE` env 选 backend（默认 InMemory，`=pg` 切 Pg 且 PG 不可达 fail-fast）；切 PG 后审计记录跨重启持久化。**out-of-box 默认行为逐字节不变**。

### 5.1 Required Reading

- 上游 spec：`docs/specs/tasks/task-3.4-jobs-pgx.md`（**精确镜像对象** —— PG store + OpenPool + Select + 集成测试惯例 + §8 R-arch driver 选型 + lib/pq）+ `docs/specs/tasks/task-5.1-memory.md`（`MemoryOpsStore` 接口语义 + InMemory 对照 + §10「切 pgx 后置 v1.x」）+ `docs/specs/tasks/task-1.6-migration-init-fix.md`（0001 collision 修复 → 全量 `Up` 干净的前置）+ `docs/specs/tasks/task-1.4-store.md`（migration runner 选型）
- ADR：`docs/decisions/adr-003-postgres-redis-persistence.md`（D3 持久化 + schema_version）+ `docs/decisions/adr-005-secure-by-default.md`（env 显式 opt-in）
- 代码对照（**只读**）：
  - `console-api/internal/store/memory_ops.go`（`MemoryOpsStore` 3 方法 + `MemoryOpRecord` + `MemoryOpsFilter` + `ErrMemoryOpNotFound` + `InMemoryMemoryOpsStore` 全实现 —— **语义金标准**：Record 防御默认 / List 半开时间窗 + limit 50/200 + created_at DESC / GetByID）
  - `console-api/internal/store/pg_jobs.go`（**实现模板** —— `scanXxxRecord(rowScanner)` + nullable 处理 + 动态 WHERE + `var _ JobsStore` 断言；本 task 照此结构但去掉 total count、加 JSONB marshal）
  - `console-api/internal/store/select.go`（`SelectJobsStore` —— **镜像模板**：独立 migDB / store pool 双开 + fail-fast + cleanup）
  - `console-api/internal/store/pool.go`（`OpenPool` 直接复用）+ `console-api/internal/store/migration/embed.go`（`MigrationsFS` 直接复用）
  - `console-api/internal/store/migration/migrations/0003_memory_ops.up.sql`（schema 全列 + CHECK 约束 + JSONB 默认）
  - `console-api/internal/store/pg_jobs_integration_test.go`（**集成测试模板**：`dsnOrSkip` / `openMigratedDB` / round-trip + 重启持久化）+ `console-api/internal/store/select_test.go`（选择逻辑单测模板）
  - `console-api/cmd/console-api/main.go`（L140-143 memory 装配 + `memory.NewService(adapter, memOpsStore, hub)` 注入点）

### 5.2 Imports

- **Go 标准库**：`context`、`database/sql`、`encoding/json`（metadata JSONB）、`errors`、`fmt`、`strings`、`time`
- **已在 go.mod / go.sum（本 task 不新增模块 — R7 不触发，无 go.sum delta）**：
  - `github.com/lib/pq`（v1.10.9，task-3.4 已提为 direct dep；本 task 复用 `_ "github.com/lib/pq"` 注册的 `postgres` driver；**metadata 是 JSONB 不需 `pq.Array`**，标量参数化即可）
  - `github.com/golang-migrate/migrate/v4`（migration runner 经 `store/migration` 已封装，本 task 经 `migration.Up` + `migration.MigrationsFS` 间接用）
- **严禁新增第三方依赖**：❌ pgx；❌ testcontainers / sqlmock（R7 禁动 go.sum）。

> 本 task **不新增模块、不改 go.sum**：lib/pq 已是 direct dep（task-3.4 `go mod tidy` 提升）。`encoding/json` 是标准库。无 `go mod tidy` 触发。如真需新模块 → 写 `NEEDS-DEP-task-5.2.md` 走 R7。

### 5.3 函数签名

**精确签名由实施 worker 在 RED 阶段按本骨架落地**（`<module-path>` = `github.com/tajiaoyezi/ContextForge-Console`）。

```go
package store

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

// ────────── PgMemoryOpsStore (store/pg_memory_ops.go) ──────────

// PgMemoryOpsStore 是 MemoryOpsStore 的 PostgreSQL 实现（v1.x；over *sql.DB / lib/pq）。
// 语义与 InMemoryMemoryOpsStore 等价（ErrMemoryOpNotFound / created_at DESC / 半开时间窗 /
// limit 默认 50 上限 200 / Record 防御默认 / metadata JSONB round-trip）。
type PgMemoryOpsStore struct {
    db *sql.DB
}

var _ MemoryOpsStore = (*PgMemoryOpsStore)(nil) // 编译期断言（与 InMemory 同接口）

// NewPgMemoryOpsStore 建 store（db 由 caller OpenPool + migration.Up 后注入）。
func NewPgMemoryOpsStore(db *sql.DB) *PgMemoryOpsStore

// 3 方法 1:1 实现 MemoryOpsStore（SQL 枚举 0003_memory_ops 全列，位置参数化防注入）：
//   Record   套用 InMemory 等价 Go 侧默认（CreatedAt 零→time.Now()；Metadata nil→{}；
//            SchemaVersion ""→"v1"）后 INSERT 全列（metadata 经 json.Marshal → JSONB 参数）；
//            PK 冲突返 error（仅镜像"返 error"行为，PG 实为 pq unique_violation；不要求 message 文本一致）
//   List     SELECT 全列 WHERE [memory_id=$][op_type=$][created_at>=$since][created_at<$until 半开)
//            ORDER BY created_at DESC LIMIT $limit（limit 默认 50 / 上限 200）；metadata 经
//            json.Unmarshal 回 map；无 total count
//   GetByID  SELECT 全列 WHERE id=$1；无行返 ErrMemoryOpNotFound；metadata 经 json.Unmarshal
func (s *PgMemoryOpsStore) Record(ctx context.Context, rec MemoryOpRecord) error
func (s *PgMemoryOpsStore) List(ctx context.Context, filter MemoryOpsFilter) ([]MemoryOpRecord, error)
func (s *PgMemoryOpsStore) GetByID(ctx context.Context, id string) (MemoryOpRecord, error)

// scanMemoryOpRecord 把一行扫成 MemoryOpRecord（metadata []byte → json.Unmarshal）。
// 复用 pg_jobs.go 的 rowScanner interface（*sql.Row 与 *sql.Rows 共用）。
func scanMemoryOpRecord(sc rowScanner) (MemoryOpRecord, error)

// ────────── SelectMemoryOpsStore (store/select_memory_ops.go) ──────────

// SelectMemoryOpsStore 按 backend 选 MemoryOpsStore（精确镜像 SelectJobsStore）：
//   - backend "pg" → 独立 migDB OpenPool + migration.Up + close + 独立 store pool OpenPool +
//                    NewPgMemoryOpsStore；任一失败返 error（fail-fast）
//   - 默认 / 非 "pg" → NewInMemoryMemoryOpsStore + no-op cleanup
func SelectMemoryOpsStore(ctx context.Context, backend, dsn string) (MemoryOpsStore, func(), error)
```

**main.go 装配（store 选择 + lifecycle）**（替换现 L142 硬编码）：

```go
// task-5.2：MemoryOpsStore backend 经 CONSOLE_API_MEMORY_OPS_STORE env 选 —— 默认 InMemory
// （out-of-box 零 PG，不破 phase-5 mock smoke）；=pg 切 PgMemoryOpsStore（DATABASE_URL + 全量
// migration.Up）；PG 不可达 fail-fast（显式 opt-in 不静默回退）。
memOpsStore, memOpsStoreCleanup, err := store.SelectMemoryOpsStore(ctx, os.Getenv("CONSOLE_API_MEMORY_OPS_STORE"), os.Getenv("DATABASE_URL"))
if err != nil {
    log.Fatalf("store.SelectMemoryOpsStore: %v", err)
}
defer memOpsStoreCleanup()
memSvc := memory.NewService(adapter, memOpsStore, hub)
```

> **DSN env**：与 jobs 同款用 `DATABASE_URL`（docker-compose.yml 已接线）。fallback / 集成测试 DSN：`postgres://console:console@localhost:5432/contextforge_console?sslmode=disable`（docker-compose postgres creds）。

## 6. Acceptance Criteria

<!-- 模式 A：已基于 ADR-003 D3 + task-5.1 §10 + 2026-05-30 审计 + task-3.4 镜像模式推导完整写出。review 发现偏差直接改内容，勿删本注释，勿混合 <TBD> 写法。 -->

- [ ] **AC1** (ADR-003 D3 持久化 / 3 方法 round-trip): `PgMemoryOpsStore` 1:1 实现 `MemoryOpsStore` 3 方法 over `*sql.DB`(lib/pq)，集成测试（真 PG）下 3 方法 round-trip 正确：`Record`→`GetByID` 取回**全字段一致**（含 memory_id / op_type / actor / schema_version / **metadata JSONB round-trip** 非空 map）；`List` 按 memory_id / op_type / since / until（半开）过滤 + created_at DESC 排序 + limit（默认 50 上限 200）；`GetByID` 不存在返 `ErrMemoryOpNotFound`；`var _ MemoryOpsStore = (*PgMemoryOpsStore)(nil)` 编译期断言不破。
- [ ] **AC2** (重启持久化 / 核心价值): 集成测试中，`Record` 后用**新 `PgMemoryOpsStore` 实例**（同库，模拟进程重启）`GetByID` / `List` 仍取回该 record（InMemory 做不到）。
- [ ] **AC3** (env opt-in 选择 / 默认不变): `SelectMemoryOpsStore` —— `CONSOLE_API_MEMORY_OPS_STORE` 未设 / 非 `pg` → 返 `InMemoryMemoryOpsStore`（默认，不碰 DB）；`=pg` → 走 PG 路径。单测覆盖默认 + 未知值分支返 InMemory（无需 PG）。
- [ ] **AC4** (pg 模式 fail-fast): `=pg` 但 PG 不可达（坏 / 不可达 DSN）→ `OpenPool` ping 返 error → `SelectMemoryOpsStore` 返 error（**不静默回退 InMemory**，因用户显式 opt-in）；store 为 nil。单测覆盖坏 DSN → error。
- [ ] **AC5** (out-of-box 不破 / 零新模块 / R7): 默认（不设 env）`go run` + phase-5 §6 mock smoke 零 PG 跑通不回归；`go vet ./...` + `go build` 过；**不新增第三方模块、go.sum 不变**（lib/pq 已是 direct dep，`encoding/json` 标准库）；集成测试 `//go:build integration` + `INTEGRATION_TEST=1` 门，CI 默认不跑。

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-5.2.1 | - | TEST-5.2.1 (integration) | runtime-smoke | Done |
| AC2 | SCEN-5.2.1 | - | TEST-5.2.2 (integration) | runtime-smoke | Done |
| AC3 | SCEN-5.2.2 | TEST-5.2.3 | - | unit-test | Done |
| AC4 | SCEN-5.2.2 | TEST-5.2.4 | - | unit-test | Done |
| AC5 | - | - | phase-5 §6 smoke + go vet | typecheck + runtime-smoke | Done |

## 8. Risks

- **R-jsonb**（metadata JSONB round-trip，本 task 特有 delta vs jobs）：`metadata map[string]any` 落 JSONB 列须 `json.Marshal`→`[]byte` 传参（lib/pq 对 JSONB 列接受 `[]byte` / `string`），读回 `Scan(&[]byte)` 后 `json.Unmarshal`。**注意 nil/空 map 一致性**：InMemory Record 把 nil Metadata 默认成 `{}`（非 nil），PG 须同款（Marshal `{}` → JSONB `{}`，读回 `json.Unmarshal` 得非 nil 空 map）；集成测试断言 round-trip 后 Metadata 非 nil。
- **R-default**（破 out-of-box，已缓解）：默认切 PG 会破 `go run` / phase-5 mock smoke / dev 零 PG。**缓解（用户决策）**：env opt-in，默认 InMemory；AC5 守门"默认行为不回归"。
- **R-list-semantics**（List 语义须逐字节贴 InMemory，已定位）：① 半开时间窗 `[Since, Until)` —— `created_at >= since AND created_at < until`（等于 until 排除）；② limit 默认 50 / 上限 200（`filter.Limit <= 0` → 50；`> 200` → 200）；③ created_at DESC；④ **无 total count**（签名 `([]MemoryOpRecord, error)`，不照搬 jobs.List 的 COUNT(*)）。集成测试覆盖各 filter 分支。
- **R-pool-reuse**（基础设施复用，已定位）：复用 task-3.4 的 `OpenPool` / `migration.MigrationsFS` / `SelectJobsStore` 镜像 —— `SelectMemoryOpsStore` 须同款"独立 migDB 跑 migration + close + 独立 store pool"（golang-migrate `m.Close()` 会关传入 db，不能复用为 store pool）。per-store 独立 pool（不与 jobs 共享），`=pg` 时 memory_ops 与 jobs 各自 `migration.Up`（幂等，2nd 起 no-op 无害）。
- **R-dsn-port**（compose postgres 无 host port，task-3.4 已实证）：`docker-compose.yml` postgres service 未发布 host port。集成测试 / runtime-smoke 须独立 `docker run -p 5432:5432 -e POSTGRES_DB=contextforge_console -e POSTGRES_USER=console -e POSTGRES_PASSWORD=console postgres:16-alpine`（或临时给 compose 加 port，不提交）。§9 runtime-smoke 注明。
- **R-dirty**（golang-migrate dirty-state，中）：若上次 `migration.Up` 半应用留 `schema_migrations.dirty=true` → `ErrDirty` → startup fatal。**缓解**：runtime-smoke 用全新库 / `docker run` 一次性容器。v1.x 单次运行可接受（同 task-3.4 R-dirty）。
- **R-op-type-check**（CHECK 约束，已定位）：0003 schema `op_type CHECK (op_type IN ('pin','deprecate','soft_delete'))`。集成测试 Record 须用合法 op_type（非法值 PG 拒绝返 error，与 InMemory 无 CHECK 的差异属 PG 更严，不破契约 —— InMemory caller 本就只传这三种）。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh  <!-- AC5：go vet + tsc -->
- **Unit**: bash tools/s2v-unit-test.sh  <!-- AC3/AC4 选择逻辑（无需 PG）-->
- **Runtime smoke**: 需 docker PG（见 R-dsn-port，独立 `docker run -p 5432:5432 postgres:16-alpine`）：① `INTEGRATION_TEST=1 DATABASE_URL=<DSN> go test -tags=integration ./internal/store/...`（AC1/AC2，3 方法 round-trip + metadata JSONB + List 过滤 + 重启持久化）；② server `CONSOLE_API_MEMORY_OPS_STORE=pg DATABASE_URL=<DSN>` 起 → 触发 memory 治理操作（pin/deprecate）→ 重启 → `GET /api/v1/memory-ops/history` 仍含该记录（持久化端到端）  <!-- AC1/AC2；主 Agent 手动跑留证据 -->

> §9 仅列 adapter 已填实命令字段（install/typecheck/unit）；Runtime smoke 为本 task 特有验证项（adapter §Commands 对应槽位 N/A），由本 spec §9 直列、主 Agent 手动跑留证据（同 task-3.4 runtime-smoke 模式）。集成测试 `//go:build integration` 经此 runtime-smoke 步执行（CI 默认不跑）。

## 10. Completion Notes

- **完成日期**：2026-05-30
- **改动文件**：
  - `console-api/internal/store/pg_memory_ops.go`（新增：`PgMemoryOpsStore` 3 方法 over `*sql.DB` + `scanMemoryOpRecord`（复用 pg_jobs.go `rowScanner`）+ metadata JSONB marshal/unmarshal + 编译期断言）
  - `console-api/internal/store/select_memory_ops.go`（新增：`SelectMemoryOpsStore` env 选择 —— 默认 InMemory / `=pg` 切 Pg + 独立 migDB 跑 migration + fail-fast；镜像 `SelectJobsStore`）
  - `console-api/internal/store/select_memory_ops_test.go`（新增：TEST-5.2.3/3b/4 选择逻辑单测，CI 跑）
  - `console-api/internal/store/pg_memory_ops_integration_test.go`（新增：TEST-5.2.1/1b/1c/2 `//go:build integration` 真 PG 测试）
  - `console-api/cmd/console-api/main.go`（修改：memory 装配改 `store.SelectMemoryOpsStore(ctx, env, dsn)` + `defer cleanup`）
- **commit 列表**：
  - `5b2c937` test(store): 加 TEST-5.2.1~5.2.4 RED 测试 + PgMemoryOpsStore/SelectMemoryOpsStore 骨架
  - `067dabe` feat(store): 实现 PgMemoryOpsStore 3 方法 + SelectMemoryOpsStore + main.go env 选择
  - `b3d96a0` refactor(store): List 返非 nil 空 slice 对齐 InMemory 契约（code review nit）
- **§9 Verification 结果**：
  - install: ✅（bash tools/s2v-install.sh — go mod download + pnpm install 4s 全过；**go.sum 零改**，lib/pq 复用既有 direct dep）
  - typecheck: ✅（bash tools/s2v-typecheck.sh — go vet ./...（AC5 无新模块）+ console-web tsc --noEmit，exit 0）
  - unit-test: ✅ console-api go test ./... 全包 ok / 0 failed（含 TEST-5.2.3/3b/4 选择逻辑；集成测试 `//go:build integration` 被默认 go test 排除）+ console-web vitest 107 passed / 24 文件
  - runtime-smoke: ✅ 真 docker PG（`postgres:16-alpine` -p 5432:5432）实测 —— ① 集成测试 `INTEGRATION_TEST=1 DATABASE_URL=... go test -tags=integration ./internal/store/`：TEST-5.2.1 Record→GetByID 全字段一致 + metadata JSONB round-trip + ErrMemoryOpNotFound + TEST-5.2.1b Record 防御默认（v1 / 非 nil map / created_at）+ PK 冲突返 error + TEST-5.2.1c List 过滤(memory_id/op_type/半开窗) + created_at DESC + limit + **TEST-5.2.2 新实例读同库旧 record（重启持久化）全 PASS**；② **服务重启端到端**：`CONSOLE_API_MEMORY_OPS_STORE=pg` 起 server → POST /api/v1/memory/:id/pin (200) → kill → 重启 → GET /api/v1/memory-ops/history **仍含 5 条记录**（PG 持久化，InMemory 重启会丢为 0）
- **剩余风险 / 未做项**：eval_runs 仍 InMemory（独立 task-6.2，可复用本 task 同款 OpenPool/migration/Select 基础设施）；R-dirty：migrate 中断留 dirty-state → startup fatal，缓解用一次性库 / 手动 force（v1.x 单次运行可接受，同 task-3.4）；`.env.example` 未补 `CONSOLE_API_MEMORY_OPS_STORE` 示例行（默认 InMemory 不需要，production 用 pg 时由运维设 env）
- **下游 task 影响**：无（add-only 第二 `MemoryOpsStore` 实现，不改接口 / `MemoryOpRecord` / memory service；service 经依赖注入零感切换）。task-6.2（eval_runs pg）可复用本 task 的 pool/migration/select 基础设施
