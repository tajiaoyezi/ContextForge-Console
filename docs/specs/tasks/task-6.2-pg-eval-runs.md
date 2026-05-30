# Task `6.2`: `pg-eval-runs`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-30（主 Agent 推 Draft→Ready —— ADR-003 D3 持久化三件套之 eval_runs 收口（jobs / memory_ops 已分别由 task-3.4 / task-5.2 ship）；AC 由 ADR-003 D3 持久化承诺 + PRD「保留最近 5 次 eval run」次要指标 + task-6.1 §10「切 pgxEvalRunsStore 留 v1.x」+ 2026-05-30 backlog 审计推导。落地路径**精确镜像已 ship 的 task-3.4 / task-5.2**：`database/sql` + lib/pq + `*sql.DB`（非 pgx），复用 `OpenPool` / `migration.MigrationsFS` / `SelectJobsStore` / `SelectMemoryOpsStore` 同款基础设施；范围 + 默认姿态经用户 2026-05-30 决策：**per-store env 开关**（`CONSOLE_API_EVAL_RUNS_STORE`，独立于 jobs / memory_ops）+ **env opt-in，默认仍 InMemory**）。

**Priority**: P2（v1.x deferred follow-up；ADR-003 D3 持久化三件套之 eval_runs，jobs / memory_ops 已 ship；不阻塞主线，phase-6 已 Done）
**Owner**: `tajiaoyezi`（实施 worker：solo-autonomous tier = 主 Agent 自身）
**Related Phase**: Phase 6 (`docs/specs/phases/phase-6-eval-reports.md`)
**Related Issue**: 无现成 GitHub issue —— AC 由 ADR-003 D3 + PRD「保留最近 5 次 eval run」+ task-6.1 §10 自报「切 pgxEvalRunsStore 留 v1.x」+ 2026-05-30 backlog 审计推导
**Dependencies**: task-1.4 store（migration runner + embed）；task-3.4 jobs-pgx（**复用** `OpenPool` + `migration.MigrationsFS` + `rowScanner` + `SelectJobsStore` 镜像模式 + lib/pq direct dep）；task-5.2 pg-memory-ops（**最近镜像** —— JSONB 列 marshal/unmarshal + `SelectXxxStore` 模式 + 集成测试 harness `dsnOrSkip`）；task-6.1 eval（`EvalRunsStore` 接口 4 方法 + `EvalRunRecord` + `InMemoryEvalRunsStore` 对照 + `ErrEvalRunNotFound` + migration 0004_eval_runs.{up,down}.sql）；task-1.6 migration-init-fix（0004 collision 已修 → 全量 `migration.Up` 干净）

> **命名说明**：task-6.1 §10 称未来「pgxEvalRunsStore」，但**实现用 `database/sql` + `lib/pq`**（非 pgx）—— 同 task-3.4 / task-5.2 理由。Store 类型命名 **`PgEvalRunsStore`**；task 文件名 `pg-eval-runs`。

## 1. Background

task-6.1 eval 的 `EvalRunsStore` v1.0 用 `InMemoryEvalRunsStore`（map + `sync.RWMutex` 进程内单例），进程重启即丢 eval run 对比历史；task-6.1 §10 判定 v1.0 deferred 合规（migration 0004 schema + interface + 编译期断言 + 自报「切 pgxEvalRunsStore 留 v1.x」）。本 task 兑现 **ADR-003 D3**（eval run metadata 持久化到 PostgreSQL；重启可查对比历史；支撑 PRD「保留最近 5 次 eval run」次要指标）。

task-3.4（jobs）/ task-5.2（memory_ops）已 ship 同款 PG 切换，建好并验证可复用基础设施：`store.OpenPool`、`store.migration.MigrationsFS`、`rowScanner`、`SelectJobsStore` / `SelectMemoryOpsStore` 镜像模式（独立 migDB 跑 migration + 独立 store pool + cleanup + fail-fast）。task-1.6 修了 0004 collision，全量 `migration.Up` 干净。故本 task 是**纯 add-only 第三 store 复用既有基础设施**，无新基建。

**范围限定（用户决策 2026-05-30）**：只做 **eval_runs**（jobs / memory_ops 已分别 ship）。

**默认姿态（用户决策 2026-05-30）**：**per-store env opt-in，默认仍 InMemory** —— 新增 `CONSOLE_API_EVAL_RUNS_STORE`（独立于 jobs / memory_ops env，精确镜像既定 per-store 模式）；不破 out-of-box；production 设 `CONSOLE_API_EVAL_RUNS_STORE=pg` + `DATABASE_URL` 才用 PG。

## 2. Goal

新增 `store.PgEvalRunsStore`（基于 `*sql.DB` + lib/pq driver，1:1 实现 `EvalRunsStore` 4 方法 Record/Update/GetByID/ListRecent，落 migration 0004_eval_runs schema，含 3 个 JSONB 列 config_snapshot/metrics/case_results 的 marshal/unmarshal + nullable finished_at）+ `SelectEvalRunsStore` 启动期 env 选择（默认 InMemory，`CONSOLE_API_EVAL_RUNS_STORE=pg` 切 Pg + fail-fast）+ main.go 接线（替换硬编码 `NewInMemoryEvalRunsStore`）；切 PG 后 eval run 对比历史跨进程重启持久化。

## 3. Scope

### In Scope

- **`console-api/internal/store`（PG eval runs store + select）**：

  | 改动 | 文件 | 内容 |
  |---|---|---|
  | PG eval runs store | 新 `store/pg_eval_runs.go` | `PgEvalRunsStore` 实现 `EvalRunsStore` 全 4 方法 over `*sql.DB`，SQL **枚举 0004_eval_runs 全列**（eval_run_id / workspace_id / status / config_snapshot / metrics / case_results / started_at / finished_at / schema_version / created_at）；**3 个 JSONB 列**（config_snapshot map / metrics map / case_results 结构 slice）经 `json.Marshal`（写）/ `json.Unmarshal`（读 `[]byte`）；**nullable finished_at** 经 `sql.NullTime` ↔ `*time.Time`；`Record` = **upsert**（`INSERT ... ON CONFLICT (eval_run_id) DO UPDATE SET 全列`，CreatedAt 零值→`time.Now()`，与 InMemory「无条件覆盖」等价）；`Update` = **必须存在**（`UPDATE ... WHERE eval_run_id`，0 行→`ErrEvalRunNotFound`；**不动 created_at**，保留旧值，与 InMemory 等价）；`GetByID` 无行返 `ErrEvalRunNotFound`；`ListRecent` 动态 WHERE [workspace_id] + ORDER BY **started_at DESC** + LIMIT N（N>0 时；N≤0 不限，与 InMemory 等价）；编译期断言 `var _ EvalRunsStore = (*PgEvalRunsStore)(nil)` |
  | store 选择 | 新 `store/select_eval_runs.go` | `SelectEvalRunsStore(ctx, backend, dsn) (EvalRunsStore, func(), error)` 精确镜像 `SelectMemoryOpsStore`：`=pg` → 独立 migDB `OpenPool`+`migration.Up`+close + 独立 store pool + `NewPgEvalRunsStore`；fail-fast；默认 → `NewInMemoryEvalRunsStore` + no-op cleanup |
  | 集成测试 | 新 `store/pg_eval_runs_integration_test.go` | `//go:build integration` + `INTEGRATION_TEST=1` 门 + 真 PG → 4 方法 round-trip（**全字段一致**，含 3 JSONB round-trip + nullable finished_at）+ Record upsert 覆盖 + Update preserve-created_at + Update missing→ErrEvalRunNotFound + ListRecent started_at DESC + N limit + 重启持久化 |
  | 选择逻辑单测 | 新 `store/select_eval_runs_test.go` | CI 可跑（无需 PG）：默认 / 未知值 → InMemory；`=pg` + 不可达 DSN → error（fail-fast） |

- **`console-api/cmd/console-api/main.go`（store 选择 + lifecycle）**：`evalRunsStore := store.NewInMemoryEvalRunsStore()`（按符号定位 —— task-5.2 后约 L158，勿信硬行号）改为经 `CONSOLE_API_EVAL_RUNS_STORE` env 选 backend —— `store.SelectEvalRunsStore(ctx, os.Getenv("CONSOLE_API_EVAL_RUNS_STORE"), os.Getenv("DATABASE_URL"))` + `defer evalRunsStoreCleanup()`；`=pg` 但 PG 不可达 → fatal 退出。

### Out Of Scope

- ❌ **jobs / memory_ops 的 PG 切换** —— 已分别由 task-3.4 / task-5.2 ship。
- ❌ **改 `EvalRunsStore` 接口 / `EvalRunRecord` / `EvalRunsListFilter` / eval `service`** —— 接口稳定，`PgEvalRunsStore` 是 add-only 第二实现；service 经依赖注入零感切换。
- ❌ **统一 env 开关** —— 用户决策 per-store（2026-05-30），镜像既定模式。
- ❌ **pgx 原生 / pgxpool**；❌ **改 migration 0004 schema / 加新 migration**（0004 已就位，task-1.6 后全量 `Up` 干净）；❌ **把集成测试塞 CI**；❌ **共享单 pool / 跨 store 协调**。

## 4. Users / Actors

- **运维 / 部署者**：production 设 `CONSOLE_API_EVAL_RUNS_STORE=pg` + `DATABASE_URL` → console-api 重启 / 多副本下 eval run 对比历史不丢、可查、共享（支撑「保留最近 5 次」次要指标）。
- **本地开发者**：默认（不设 env）仍 InMemory，`go run` / phase-6 mock smoke 零 PG 跑通。
- **eval service（task-6.1）**：经注入的 `EvalRunsStore` 接口消费，对 InMemory vs Pg 零感（D1 依赖注入）。

## 5. Behavior Contract

`PgEvalRunsStore` 1:1 实现 `EvalRunsStore` 4 方法 over `*sql.DB`（lib/pq），落 0004_eval_runs schema，语义与 `InMemoryEvalRunsStore` 等价（`ErrEvalRunNotFound` / Record upsert + CreatedAt 零→now / Update preserve-created_at + missing→err / ListRecent started_at DESC + N limit / 3 JSONB + nullable finished_at round-trip）；main.go 经 `CONSOLE_API_EVAL_RUNS_STORE` env 选 backend（默认 InMemory，`=pg` fail-fast）；切 PG 后跨重启持久化。**out-of-box 默认行为逐字节不变**。

### 5.1 Required Reading

- 上游 spec：`docs/specs/tasks/task-5.2-pg-memory-ops.md`（**最近镜像** —— JSONB marshal/unmarshal + SelectXxxStore + 集成测试 harness）+ `docs/specs/tasks/task-3.4-jobs-pgx.md`（PG store + OpenPool + §8 R-arch driver + 集成测试惯例）+ `docs/specs/tasks/task-6.1-eval.md`（`EvalRunsStore` 接口语义 + InMemory 对照 + §10「切 pgx 后置 v1.x」）+ `docs/specs/tasks/task-1.6-migration-init-fix.md`（0004 collision 修复前置）
- ADR：`docs/decisions/adr-003-postgres-redis-persistence.md`（D3）+ `docs/decisions/adr-005-secure-by-default.md`（env opt-in）
- 代码对照（**只读**）：
  - `console-api/internal/store/eval_runs.go`（`EvalRunsStore` 4 方法 + `EvalRunRecord`（含 `[]contractv1.CaseResult`）+ `EvalRunsListFilter` + `ErrEvalRunNotFound` + `InMemoryEvalRunsStore` 全实现 —— **语义金标准**：Record upsert / Update preserve-created_at + missing→err / ListRecent started_at DESC + N limit）
  - `console-api/internal/store/pg_memory_ops.go`（**最近实现模板** —— JSONB marshal/unmarshal + `scanXxxRecord(rowScanner)` + 动态 WHERE + 非 nil 空 slice + 编译期断言）
  - `console-api/internal/store/pg_jobs.go`（nullable 列 `sql.NullTime` ↔ `*time.Time` 处理模板 —— finished_at 照此）
  - `console-api/internal/store/select_memory_ops.go`（`SelectMemoryOpsStore` —— 镜像模板）
  - `console-api/internal/store/pool.go` / `migration/embed.go`（`OpenPool` / `MigrationsFS` 直接复用）
  - `console-api/internal/store/migration/migrations/0004_eval_runs.up.sql`（schema 全列）
  - `console-api/internal/coreadapter/contractv1`（`CaseResult` 结构 —— case_results JSONB round-trip 须 marshal 该 struct slice）
  - `console-api/internal/store/pg_memory_ops_integration_test.go`（集成测试模板：`dsnOrSkip` 复用 / round-trip + 重启持久化）+ `console-api/internal/store/select_memory_ops_test.go`（选择逻辑单测模板）
  - `console-api/cmd/console-api/main.go`（eval 装配段 —— `evalRunsStore := store.NewInMemoryEvalRunsStore()` + `eval.NewService(adapter, evalRunsStore, hub, evalCfg)` 注入点；按符号定位）

### 5.2 Imports

- **Go 标准库**：`context`、`database/sql`、`encoding/json`、`errors`、`fmt`、`strings`、`time`
- **已在 go.mod / go.sum（本 task 不新增模块）**：`github.com/lib/pq`（direct dep；3 JSONB 列均标量 `[]byte` 参数化，不需 `pq.Array`）；`github.com/golang-migrate/migrate/v4`（经 `migration.Up` 间接）；`<module-path>/console-api/internal/coreadapter/contractv1`（`CaseResult` 类型，read-only 复用）
- **严禁新增第三方依赖**：❌ pgx；❌ testcontainers / sqlmock。

> 本 task **不新增模块、不改 go.sum**（lib/pq 已 direct dep，encoding/json 标准库）。如真需新模块 → 写 `NEEDS-DEP-task-6.2.md` 走 R7。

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

    _ "github.com/lib/pq"
)

// ────────── PgEvalRunsStore (store/pg_eval_runs.go) ──────────

// PgEvalRunsStore 是 EvalRunsStore 的 PostgreSQL 实现（v1.x；over *sql.DB / lib/pq）。
// 语义与 InMemoryEvalRunsStore 等价（ErrEvalRunNotFound / Record upsert + CreatedAt 零→now /
// Update preserve-created_at + missing→err / ListRecent started_at DESC + N limit /
// 3 JSONB（config_snapshot/metrics/case_results）+ nullable finished_at round-trip）。
type PgEvalRunsStore struct {
    db *sql.DB
}

var _ EvalRunsStore = (*PgEvalRunsStore)(nil)

func NewPgEvalRunsStore(db *sql.DB) *PgEvalRunsStore

// 4 方法 1:1 实现 EvalRunsStore（SQL 枚举 0004_eval_runs 全列，位置参数化）：
//   Record      INSERT 全列 ON CONFLICT (eval_run_id) DO UPDATE SET 全列（含 created_at=excluded）；
//               CreatedAt 零值→time.Now()（与 InMemory 无条件覆盖等价）；3 JSONB 经 json.Marshal
//   Update      UPDATE 全列（**不含 created_at** —— 保留旧值）WHERE eval_run_id=$1；0 行→ErrEvalRunNotFound
//   GetByID     SELECT 全列 WHERE eval_run_id=$1；无行→ErrEvalRunNotFound；3 JSONB json.Unmarshal +
//               finished_at sql.NullTime→*time.Time
//   ListRecent  SELECT 全列 WHERE [workspace_id=$] ORDER BY started_at DESC [LIMIT $N（N>0 时）]
func (s *PgEvalRunsStore) Record(ctx context.Context, rec EvalRunRecord) error
func (s *PgEvalRunsStore) Update(ctx context.Context, rec EvalRunRecord) error
func (s *PgEvalRunsStore) GetByID(ctx context.Context, id string) (EvalRunRecord, error)
func (s *PgEvalRunsStore) ListRecent(ctx context.Context, filter EvalRunsListFilter) ([]EvalRunRecord, error)

// scanEvalRunRecord 把一行扫成 EvalRunRecord（3 JSONB []byte→json.Unmarshal；finished_at sql.NullTime→*time.Time）。
// 复用 pg_jobs.go 的 rowScanner。
func scanEvalRunRecord(sc rowScanner) (EvalRunRecord, error)

// ────────── SelectEvalRunsStore (store/select_eval_runs.go) ──────────

// SelectEvalRunsStore 按 backend 选 EvalRunsStore（精确镜像 SelectMemoryOpsStore）。
func SelectEvalRunsStore(ctx context.Context, backend, dsn string) (EvalRunsStore, func(), error)
```

**main.go 装配（替换 `NewInMemoryEvalRunsStore` 硬编码行，按符号定位）**：

```go
// task-6.2 (ADR-003 D3)：EvalRunsStore backend 经 CONSOLE_API_EVAL_RUNS_STORE env 选 ——
// 默认 InMemory（out-of-box 零 PG）；=pg 切 PgEvalRunsStore（DATABASE_URL + 全量 migration.Up）；
// PG 不可达 fail-fast。per-store env（独立于 jobs / memory_ops）。
evalRunsStore, evalRunsStoreCleanup, err := store.SelectEvalRunsStore(ctx, os.Getenv("CONSOLE_API_EVAL_RUNS_STORE"), os.Getenv("DATABASE_URL"))
if err != nil {
    log.Fatalf("store.SelectEvalRunsStore: %v", err)
}
defer evalRunsStoreCleanup()
evalSvc := eval.NewService(adapter, evalRunsStore, hub, evalCfg)
```

> **DSN env**：同款 `DATABASE_URL`。fallback / 集成测试 DSN：`postgres://console:console@localhost:5432/contextforge_console?sslmode=disable`。

## 6. Acceptance Criteria

<!-- 模式 A：已基于 ADR-003 D3 + task-6.1 §10 + PRD「最近 5 次」+ 2026-05-30 审计 + task-5.2 镜像推导完整写出。review 发现偏差直接改内容，勿删本注释，勿混合 <TBD> 写法。 -->

- [ ] **AC1** (ADR-003 D3 持久化 / 4 方法 round-trip): `PgEvalRunsStore` 1:1 实现 `EvalRunsStore` 4 方法 over `*sql.DB`(lib/pq)，集成测试（真 PG）下 round-trip 正确：`Record`→`GetByID` 取回**全字段一致**（含 workspace_id / status / **3 JSONB round-trip**（config_snapshot / metrics / case_results 含 `CaseResult` 结构）/ started_at / **nullable finished_at**（nil 与非 nil 两路）/ schema_version）；`Record` 同 id 二次调用 = upsert（覆盖）；`Update` 改后可读回且 **created_at 保留不变**；`Update` 不存在 id → `ErrEvalRunNotFound`；`ListRecent` 按 started_at DESC + workspace_id 过滤 + N limit；`GetByID` 不存在→`ErrEvalRunNotFound`；`var _ EvalRunsStore = (*PgEvalRunsStore)(nil)` 编译期断言不破。
- [ ] **AC2** (重启持久化 / 核心价值): 集成测试中，`Record` 后用**新 `PgEvalRunsStore` 实例**（同库，模拟进程重启）`GetByID` / `ListRecent` 仍取回该 record（InMemory 做不到）。
- [ ] **AC3** (env opt-in 选择 / 默认不变): `SelectEvalRunsStore` —— `CONSOLE_API_EVAL_RUNS_STORE` 未设 / 非 `pg` → 返 `InMemoryEvalRunsStore`（默认，不碰 DB）；`=pg` → 走 PG 路径。单测覆盖默认 + 未知值分支（无需 PG）。
- [ ] **AC4** (pg 模式 fail-fast): `=pg` 但 PG 不可达 → `SelectEvalRunsStore` 返 error（**不静默回退**）；store 为 nil。单测覆盖坏 DSN → error。
- [ ] **AC5** (out-of-box 不破 / 零新模块 / R7): 默认（不设 env）`go run` + phase-6 §6 mock smoke 零 PG 跑通不回归；`go vet ./...` + `go build` 过；**不新增第三方模块、go.sum 不变**；集成测试 `//go:build integration` + `INTEGRATION_TEST=1` 门，CI 默认不跑。

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-6.2.1 | - | TEST-6.2.1 (integration) | runtime-smoke | Done |
| AC2 | SCEN-6.2.1 | - | TEST-6.2.2 (integration) | runtime-smoke | Done |
| AC3 | SCEN-6.2.2 | TEST-6.2.3 | - | unit-test | Done |
| AC4 | SCEN-6.2.2 | TEST-6.2.4 | - | unit-test | Done |
| AC5 | - | - | phase-6 §6 smoke + go vet | typecheck + runtime-smoke | Done |

## 8. Risks

- **R-jsonb-x3**（3 个 JSONB 列 round-trip，本 task delta vs memory_ops 的单 JSONB）：config_snapshot `map[string]any` / metrics `map[string]float64` / case_results `[]contractv1.CaseResult` 三列均 `json.Marshal`→`[]byte` 传参、`Scan(&[]byte)`→`json.Unmarshal`。**`CaseResult` 结构 round-trip**：须确认 `contractv1.CaseResult` 字段有 json tag（marshal/unmarshal 不丢字段）；集成测试用非空 `[]CaseResult` 断言 round-trip。**JSON 数字**：config_snapshot 的数值 unmarshal 为 float64，metrics 本就 float64 —— 集成测试 sample 数值用 float64 便于 DeepEqual。**nil map/slice**：InMemory 不规整 nil（Record 仅默认 CreatedAt），故 PG 不强制 nil→空（`json.Marshal(nil)`=`"null"`→JSONB null→`Unmarshal`→nil，round-trip 一致；与 memory_ops 的 nil→{} 不同，因 EvalRuns InMemory 语义不同）。
- **R-upsert-vs-update**（Record/Update 语义差异，须逐字节贴 InMemory）：① `Record` = upsert 无条件覆盖（含 created_at 取新值；CreatedAt 零→now）；② `Update` = 必须存在（0 行 ErrEvalRunNotFound）+ **保留旧 created_at**（UPDATE 不含 created_at 列）。两者 created_at 处理相反，集成测试须分别覆盖（Record 二次覆盖 created_at 取新 / Update 保留旧）。
- **R-nullable-finished-at**（nullable 列，已定位）：finished_at（null=running）经 `sql.NullTime` ↔ `*time.Time`，照 pg_jobs.go 的 started_at/finished_at 模板；集成测试覆盖 nil 与非 nil 两路 round-trip。
- **R-listrecent-order**（ORDER BY started_at DESC 非 created_at）：`ListRecent` 按 **started_at** DESC（区别于 jobs/memory_ops 的 created_at DESC）；N≤0 不加 LIMIT（与 InMemory `if filter.N > 0` 等价）。集成测试用 distinct started_at 验序 + N limit。
- **R-default**（破 out-of-box，已缓解）：env opt-in，默认 InMemory；AC5 守门。
- **R-pool-reuse / R-dsn-port / R-dirty**（同 task-5.2，已定位）：复用 OpenPool/migration 镜像（独立 migDB close + 独立 store pool）；compose postgres 无 host port → 独立 `docker run -p 5432:5432`；dirty-state → 一次性库缓解。
- **R-status-no-check**（eval_runs.status 无 CHECK 约束）：0004 schema `status TEXT NOT NULL`（无 CHECK，区别于 memory_ops.op_type）；任意 status 字符串 PG 接受，与 InMemory 一致，无额外约束分歧。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh  <!-- AC5：go vet + tsc -->
- **Unit**: bash tools/s2v-unit-test.sh  <!-- AC3/AC4 选择逻辑（无需 PG）-->
- **Runtime smoke**: 需 docker PG（见 R-dsn-port，独立 `docker run -p 5432:5432 postgres:16-alpine`）：① `INTEGRATION_TEST=1 DATABASE_URL=<DSN> go test -tags=integration ./internal/store/...`（AC1/AC2，4 方法 round-trip + 3 JSONB + nullable finished_at + upsert/update + ListRecent + 重启持久化）；② server `CONSOLE_API_EVAL_RUNS_STORE=pg DATABASE_URL=<DSN>` 起 → 触发 eval run（POST trigger）→ 重启 → `GET /api/v1/eval-reports`（最近列表）仍含该 run（持久化端到端）  <!-- AC1/AC2；主 Agent 手动跑留证据 -->

> §9 仅列 adapter 已填实命令字段（install/typecheck/unit）；Runtime smoke 为本 task 特有验证项，由本 spec §9 直列、主 Agent 手动跑留证据（同 task-3.4 / task-5.2 模式）。集成测试 `//go:build integration` 经此 runtime-smoke 步执行（CI 默认不跑）。

## 10. Completion Notes

- **完成日期**：2026-05-30
- **改动文件**：
  - `console-api/internal/store/pg_eval_runs.go`（新增：`PgEvalRunsStore` 4 方法 over `*sql.DB` + `scanEvalRunRecord`（复用 pg_jobs.go `rowScanner`）+ `marshalEvalRunJSONB`（3 JSONB）+ nullable finished_at `sql.NullTime` + Record upsert / Update preserve-created_at + 编译期断言）
  - `console-api/internal/store/select_eval_runs.go`（新增：`SelectEvalRunsStore` env 选择 —— 默认 InMemory / `=pg` 切 Pg + 独立 migDB 跑 migration + fail-fast；镜像 `SelectMemoryOpsStore`）
  - `console-api/internal/store/select_eval_runs_test.go`（新增：TEST-6.2.3/3b/4 选择逻辑单测，CI 跑）
  - `console-api/internal/store/pg_eval_runs_integration_test.go`（新增：TEST-6.2.1/1b/1c/1d/2 `//go:build integration` 真 PG 测试）
  - `console-api/cmd/console-api/main.go`（修改：eval 装配改 `store.SelectEvalRunsStore(ctx, env, dsn)` + `defer cleanup`）
- **commit 列表**：
  - `6e3a2e0` test(store): 加 TEST-6.2.1~6.2.4 RED 测试 + PgEvalRunsStore/SelectEvalRunsStore 骨架
  - `cd4204d` feat(store): 实现 PgEvalRunsStore 4 方法 + SelectEvalRunsStore + main.go env 选择
- **§9 Verification 结果**：
  - install: ✅（bash tools/s2v-install.sh — go mod download + pnpm install 4s 全过；**go.sum 零改**，lib/pq 复用既有 direct dep）
  - typecheck: ✅（bash tools/s2v-typecheck.sh — go vet ./...（AC5 无新模块）+ console-web tsc --noEmit，exit 0）
  - unit-test: ✅ console-api go test ./... 全包 ok / 0 failed（含 TEST-6.2.3/3b/4 选择逻辑；集成测试 `//go:build integration` 被默认 go test 排除）+ console-web vitest 107 passed / 24 文件
  - runtime-smoke: ✅ 真 docker PG（`postgres:16-alpine` -p 5432:5432）实测 —— ① 集成测试 `INTEGRATION_TEST=1 DATABASE_URL=... go test -tags=integration ./internal/store/`：TEST-6.2.1 Record→GetByID 全字段一致 + 3 JSONB（config_snapshot/metrics/case_results 含 CaseResult 结构）round-trip + 非 nil finished_at + ErrEvalRunNotFound + TEST-6.2.1b Record upsert（created_at 取新）+ nil JSONB / running(nil finished_at) round-trip + TEST-6.2.1c Update 保留 created_at + missing→ErrEvalRunNotFound + TEST-6.2.1d ListRecent started_at DESC + workspace 过滤 + N limit(N≤0 不限) + **TEST-6.2.2 新实例读同库旧 record（重启持久化）全 PASS**；② **服务重启端到端**：`CONSOLE_API_EVAL_RUNS_STORE=pg` 起 server → POST /api/v1/eval-runs (200) → kill → 重启 → GET /api/v1/eval-runs **仍含 5 条 run**（PG 持久化，InMemory 重启会丢为 0）
- **剩余风险 / 未做项**：ADR-003 D3 持久化三件套（jobs / memory_ops / eval_runs）至此全部完成；R-dirty：migrate 中断留 dirty-state → startup fatal，缓解用一次性库 / 手动 force（v1.x 单次运行可接受，同 task-3.4/5.2）；`.env.example` 未补 `CONSOLE_API_EVAL_RUNS_STORE` 示例行（默认 InMemory 不需要）
- **下游 task 影响**：无（add-only 第二 `EvalRunsStore` 实现，不改接口 / `EvalRunRecord` / eval service；service 经依赖注入零感切换）。持久化三件套收口，无后续 store pg 切换 task
