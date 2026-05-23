# Task `3.1`: `jobs`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-23（主 agent 推 Draft→Ready；§3/§4/§5.2/§5.3 基于 PRD §Technical Approach Contract v1 must-have 字段 + §Implementation Phases · Phase 3 验收 + 关键模块边界推导落地，与 owner 协商裁决）。

**Priority**: P0
**Owner**: `tajiaoyezi`（实施 agent：待派工时定，候选 `claude-work-1`（优先）/ `codex` / `agy` / `droid`）
**Related Phase**: Phase 3 (`docs/specs/phases/phase-3-workspace-index.md`)
**Dependencies**: Phase 2（task-2.1 security——`/api/v1/jobs/*` 受 Auth/Readonly/Confirm middleware 保护；task-2.2 observability——任务进度经 `Hub.Publish` SSE 推送）；task-1.4 store（IndexJob metadata 持久化经 PostgreSQL + migration）

## 1. Background

索引任务编排是"索引排障"场景核心，且 `IndexJob.trigger_source` 是次要指标"本地索引任务经 Console 触发占比 ≥ 80%"的统计依据。本 task 实现 `internal/jobs` 状态机，经 `coreadapter` Contract v1（可先用 Mock/CLI Adapter）触发与监控索引任务。

## 2. Goal

`console-api/internal/jobs` 提供索引任务状态机：创建/取消/进度跟踪/失败重试，记录 `trigger_source`，经 SSE 推送 parse/chunk/embed/index 阶段进度与失败文件/错误明细。

## 3. Scope

### In Scope

- `console-api/internal/jobs/` 新建包，含 5 个职责模块（同包，不同文件）：

  | 模块 | 文件 | 职责 |
  |---|---|---|
  | state machine | `state_machine.go` | `IndexJobState` 5 个状态 (queued / running / succeeded / failed / cancelled) + `CanTransition(from, to)` 合法转移规则（queued → running/cancelled；running → succeeded/failed/cancelled；终态不可再转）|
  | service | `service.go` | `Service` 编排核心：`CreateIndexJob` / `CancelIndexJob` / `RetryIndexJob` / `ListIndexJobs` / `GetIndexJob`；`trigger_source` 落库（Console 创建 → `"console"`，reconcile 发现的外部任务 → `"core"` 等区分）|
  | progress publisher | `progress.go` | 经 `observability.Hub.Publish` 推 parse/chunk/embed/index 阶段进度 + 失败文件 + 错误明细，事件结构对齐 `contractv1.ObservabilityEvent` must-have 字段（`event_type` ∈ {job_created, job_progress, job_failed, job_succeeded, job_cancelled, job_stale}）|
  | reconciler | `reconcile.go` | 后台 reconcile loop（R5 缓解）：每 30s（env 可调）调 `adapter.ListActiveIndexJobs()` 对账 store 与 Core 差异；心跳超过 TTL（默认 60s）的 running 任务标记 `stale` → publish 事件；处理 Core 重启后任务状态恢复 |
  | handler | `handler.go` | Gin handler 注册：`POST /api/v1/jobs`（创建）/ `POST /api/v1/jobs/:id/cancel`（取消，挂 `ConfirmMiddleware` 双因子）/ `POST /api/v1/jobs/:id/retry`（重试）/ `GET /api/v1/jobs`（列表，filter by workspace_id / status / page / size）/ `GET /api/v1/jobs/:id`（详情）|

- `console-api/internal/store/jobs.go` 新建：IndexJob metadata 持久化经 PostgreSQL（schema 含 `trigger_source` 列；migration 文件 `migrations/00X_jobs.sql`；repository pattern `JobsStore` interface + `pgxJobsStore` impl）

- **装配点改动**：
  - `internal/httpapi/router.go` `NewRouter()` 加 `jobsSvc *jobs.Service` 参数（在 task-2.1/2.2 改造的 `(adapter, secCfg, token, hub, probe)` 基础上扩 `jobsSvc`）；`api.Use(security.ConfirmMiddleware(secCfg))` 在 cancel 路由分组挂；其余 jobs 路由经 Auth/Readonly middleware 链
  - `cmd/console-api/main.go` 启动序：`jobsStore := store.NewJobsStore(db)` → `jobsSvc := jobs.NewService(adapter, jobsStore, hub, cfg)` → `reconciler := jobs.NewReconciler(jobsSvc)` → `go reconciler.Run(ctx)`

- 配置：env 为主（`CONSOLE_API_JOBS_*`）；jobs config 默认值：`ReconcileInterval=30s`、`HeartbeatTTL=60s`

- Go 单测（`go test ./...`，经 `tools/s2v-unit-test.sh` 的 console-api 腿）覆盖 §6 AC1-AC6

### Out Of Scope

- console-web Index Jobs 页 UI 实装 — 由 task-3.2 一并交付（PRD §Implementation Phases 验收的 UI 部分；phase-3 §6 smoke 收尾跑通时兑现）
- workspace 连接 / Workspaces 页 UI / `Workspace` BFF endpoint — 见 task-3.2
- 真实 HTTP / gRPC Core Adapter 实施 — Phase 7 task-7.1；本 task 经 Mock Adapter（task-1.2）跑
- 跨 5 链路（jobs/search/memory/eval/agent）状态/错误日志/指标聚合 — task-7.2
- 索引算法 / 分块策略 / embedding 模型选型 — Core 范畴，Console 只编排不重实现（反指标）
- 复杂任务编排（DAG / 依赖任务 / fan-out）— v1.x；v1.0 单 workspace 单 index job 串行触发
- 任务历史长期归档 / cold storage — v1.x；v1.0 store 保留全量 metadata + Redis 缓存最近活跃任务
- 多用户队列 / 任务配额 / 限流 — v1.x 团队场景

## 4. Users / Actors

- **本地开发者 / 平台工程师**（PRD 主要用户）：经 console-web Workspaces 页（task-3.2）选 workspace → 点"开始索引"→ jobs handler `POST /api/v1/jobs` 触发 `Service.CreateIndexJob`（`trigger_source="console"`）→ console-web Index Jobs 页（task-3.2）经 SSE 实时看 parse/chunk/embed/index 阶段进度 → 失败时点"重试"（`POST /jobs/:id/retry`）或"取消"（`POST /jobs/:id/cancel`，需 `X-Confirm: yes` header + `?confirm=true` query 双因子）
- **后续 feature 模块**（task-7.2 跨链路聚合）：消费 `Service.ListIndexJobs(filter)` + `trigger_source` 埋点统计 Console 触发占比（次要指标 ≥80%）+ reconciler 状态对账
- **运维 / health 探针**：Core 不可达时 jobs handler 立即返 503（不挂起请求），reconcile loop 在 Core 恢复后自动对账 + 标记 stale 任务

## 5. Behavior Contract

Job 状态机 `queued → running → succeeded / failed / cancelled`（终态不可再转）；进度/失败事件经 SSE 推送（结构对齐 `ObservabilityEvent` must-have 字段）；以 Core 为权威源 + reconcile/心跳/TTL（R5）；`trigger_source` 落库支撑次要指标统计。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Implementation Phases Phase 3 验收 + §Technical Approach（`IndexJob` must-have 字段 13 项 + 关键模块边界）+ §Success Metrics（trigger_source 触发率次要指标）+ §Technical Risks R5
- `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）+ `docs/decisions/adr-008-contract-v1-adapters.md`（D8）+ `docs/decisions/adr-003-postgres-redis-persistence.md`（D3）
- 上游 spec：`docs/specs/tasks/task-1.2-coreadapter.md`（Contract v1 + IndexJob struct + adapter.{Trigger,Cancel,Get,List}Index 方法集）+ `docs/specs/tasks/task-1.4-store.md`（store / migration / pgx）+ `docs/specs/tasks/task-2.1-security.md`（Auth/Readonly/Confirm middleware）+ `docs/specs/tasks/task-2.2-observability.md`（`Hub.Publish` SSE 通道）
- 对应 BDD：`test/features/jobs.feature`

### 5.2 Imports

- **Go 标准库**：`context`、`database/sql`、`encoding/json`、`errors`、`fmt`、`net/http`、`sync`、`time`
- **已有第三方**（task-1.3/1.4 R7 加入，本 task **不新增**）：`github.com/gin-gonic/gin`、`github.com/jackc/pgx/v5`（依 task-1.4 实际选型；如 task-1.4 用 `lib/pq` / `database/sql` 标准库则随之）
- **Console 内部**：
  - `internal/coreadapter`（经 `adapter.TriggerIndex(ctx, workspaceID)` / `adapter.CancelIndex(ctx, jobID)` / `adapter.GetIndexJob(ctx, jobID)` / `adapter.ListActiveIndexJobs(ctx)` — 方法集由 task-1.2 contractv1 提供 / 未提供则本 task 经 R7 协议补 Mock Adapter）
  - `internal/coreadapter/contractv1`（`IndexJob` struct + `ObservabilityEvent` struct）
  - `internal/observability`（`Hub.Publish` 推阶段进度事件）
  - `internal/security`（jobs handler 受 `AuthMiddleware` / `ReadonlyMiddleware` 保护；cancel 路由额外挂 `ConfirmMiddleware`）
  - `internal/store`（`JobsStore` interface 经 task-1.4 store layer 实现）
- **不引入**：
  - 任何外部 job queue lib（`machinery` / `asynq` / `river` 等）— v1.0 单进程 + Redis 轻量队列（task-1.4）足够；引入新 lib 触发 R7
  - state machine DSL lib（`looplab/fsm` 等）— 5 状态机手写 `CanTransition()` 更可控、零依赖

> 本 task 无新第三方依赖；如发现需新增 → 写 `NEEDS-DEP-task-3.1.md` 走 R7。

### 5.3 函数签名

**包内核心类型 + 12 个函数 / 方法**（精确签名由实施 agent 在 RED 阶段按本骨架落地）。

```go
package jobs

import (
    "context"
    "time"

    "github.com/gin-gonic/gin"

    "<module-path>/console-api/internal/coreadapter"
    "<module-path>/console-api/internal/coreadapter/contractv1"
    "<module-path>/console-api/internal/observability"
    "<module-path>/console-api/internal/security"
    "<module-path>/console-api/internal/store"
)

// ────────── State Machine ──────────

// IndexJobState 任务状态枚举（PRD §Implementation Phases · Phase 3 验收 5 个值）
type IndexJobState string

const (
    StateQueued    IndexJobState = "queued"
    StateRunning   IndexJobState = "running"
    StateSucceeded IndexJobState = "succeeded"
    StateFailed    IndexJobState = "failed"
    StateCancelled IndexJobState = "cancelled"
)

// CanTransition 合法转移规则
//   - queued → running / cancelled
//   - running → succeeded / failed / cancelled
//   - 终态 (succeeded / failed / cancelled) 不可再转
func CanTransition(from, to IndexJobState) bool

// ────────── Service ──────────

// Config jobs 服务配置（env 加载）
type Config struct {
    ReconcileInterval time.Duration // 默认 30s；env CONSOLE_API_JOBS_RECONCILE_INTERVAL
    HeartbeatTTL      time.Duration // 默认 60s 无心跳视为 stale (R5)；env CONSOLE_API_JOBS_HEARTBEAT_TTL
}

// LoadConfig 从 env 加载 jobs 配置（带默认值）
func LoadConfig() (*Config, error)

// Service jobs 编排服务
type Service struct {
    adapter coreadapter.CoreAdapter
    store   store.JobsStore
    hub     *observability.Hub
    cfg     *Config
}

// NewService 建服务（注入 adapter / store / hub / cfg）
func NewService(adapter coreadapter.CoreAdapter, jobsStore store.JobsStore, hub *observability.Hub, cfg *Config) *Service

// CreateIndexJob 创建索引任务
//   - 经 adapter.TriggerIndex(ctx, workspaceID) 触发 Core 入口
//   - trigger_source 由 caller 注入（handler 注入 "console"，reconciler 发现外部任务时填 "core"）
//   - 落 store：status="queued" + 完整 metadata
//   - publish ObservabilityEvent (event_type="job_created", source="jobs", job_id=新 jobID)
func (s *Service) CreateIndexJob(ctx context.Context, workspaceID, triggerSource string) (contractv1.IndexJob, error)

// CancelIndexJob 取消任务
//   - 校验 CanTransition(current.Status, StateCancelled)
//   - 经 adapter.CancelIndex(ctx, jobID)
//   - 落 store：status="cancelled"
//   - publish ObservabilityEvent (event_type="job_cancelled")
func (s *Service) CancelIndexJob(ctx context.Context, jobID string) error

// RetryIndexJob 重试失败任务
//   - 校验原任务 status==failed
//   - 新建 jobID（trigger_source="console-retry"，关联 retry_of=原 jobID 字段在 metadata 落库）
//   - 调 adapter.TriggerIndex + 落 store + publish
func (s *Service) RetryIndexJob(ctx context.Context, failedJobID string) (contractv1.IndexJob, error)

// ListFilter 列表过滤
type ListFilter struct {
    WorkspaceID string
    Status      string
    Page        int // 1-based；0 视为 1
    Size        int // 默认 20；上限 100
}

// ListIndexJobs 列表（经 store 读 metadata，含完整 IndexJob must-have 字段）
func (s *Service) ListIndexJobs(ctx context.Context, filter ListFilter) ([]contractv1.IndexJob, error)

// GetIndexJob 详情
//   - 经 store 读 + 经 adapter.GetIndexJob() 拉最新 Core 状态合并（Core 权威源 + store 缓存）
//   - 合并优先级：Core 字段覆盖 store 字段（除 trigger_source / created_at 等不可变字段）
func (s *Service) GetIndexJob(ctx context.Context, jobID string) (contractv1.IndexJob, error)

// ────────── Reconciler ──────────

// Reconciler 后台 reconcile loop (R5 缓解：Core 权威源 + 心跳/TTL 检测)
type Reconciler struct {
    svc *Service
}

// NewReconciler 建 reconciler
func NewReconciler(svc *Service) *Reconciler

// Run 启动 reconcile 主循环（阻塞，由 main.go 在 goroutine 起；ctx Done 时退出）
//   - 每 cfg.ReconcileInterval 调 adapter.ListActiveIndexJobs() 对账 store 与 Core 差异
//   - 心跳超过 cfg.HeartbeatTTL 的 running 任务 → 落 store last_heartbeat_at 不变 + publish job_stale
//   - 处理 Core 重启后的状态恢复：Core 已结束但 store 仍 running 的任务 → 同步终态 + publish
func (r *Reconciler) Run(ctx context.Context)

// ────────── Handlers ──────────

// RegisterRoutes 路由注册（router.go 在 /api/v1 group 调用）
//   - 进 group：已挂 AuthMiddleware + ReadonlyMiddleware（task-2.1）
//   - 本函数额外在 cancel 路由挂 ConfirmMiddleware（双因子 header+query 412）
//   - POST /api/v1/jobs           CreateIndexJob handler（trigger_source 注入 "console"）
//   - POST /api/v1/jobs/:id/cancel CancelIndexJob handler (+ ConfirmMiddleware)
//   - POST /api/v1/jobs/:id/retry RetryIndexJob handler
//   - GET  /api/v1/jobs           ListIndexJobs handler（query: workspace_id / status / page / size）
//   - GET  /api/v1/jobs/:id       GetIndexJob handler
func RegisterRoutes(rg *gin.RouterGroup, svc *Service, secCfg *security.Config)
```

**装配点改动**（修改 task-2.1/2.2 已挂载的 `internal/httpapi/router.go`）：

```go
// 改前（task-2.2）:
//   func NewRouter(adapter coreadapter.CoreAdapter, secCfg *security.Config, token string, hub *observability.Hub, probe *observability.HealthProbe) *gin.Engine

// 改后（task-3.1）:
func NewRouter(
    adapter coreadapter.CoreAdapter,
    secCfg *security.Config,
    token string,
    hub *observability.Hub,
    probe *observability.HealthProbe,
    jobsSvc *jobs.Service,
) *gin.Engine {
    // ...task-2.1/2.2 同款 middleware 链 + 端点...
    api := r.Group("/api/v1")
    api.Use(security.AuthMiddleware(secCfg, token))
    api.Use(security.ReadonlyMiddleware(secCfg))

    api.GET("/events", observability.SSEHandler(hub))
    api.GET("/health/core", observability.HealthHandler(probe))

    jobs.RegisterRoutes(api, jobsSvc, secCfg)  // 新增

    return r
}
```

`cmd/console-api/main.go` 同步：在 task-2.2 `hub/probe` 启动后加 `jobs.LoadConfig()` → `store.NewJobsStore(db)` → `jobs.NewService(...)` → `jobs.NewReconciler(svc)` → `go reconciler.Run(ctx)` → `NewRouter(..., jobsSvc)`。

> **R5 边界注**：本节扩展 `NewRouter` 签名同 task-2.1/2.2 同款理由（task-1.3 §10 明确"Phase 2-3+ 在骨架上挂载"），合规。

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Implementation Phases · Phase 3 验收): UI 可触发 index job；Job 状态支持 queued/running/succeeded/failed/cancelled
- [ ] **AC2** (PRD §Success Metrics 次要指标 / Phase 3 验收): 每个 index job 记录 `trigger_source`（区分 Console 触发 vs 其他），可用于统计 Console 触发占比
- [ ] **AC3** (PRD §Implementation Phases · Phase 3 验收 / §User Flow 异常流): 可经 SSE 展示 parse/chunk/embed/index 阶段进度；任务失败时展示失败阶段、失败文件与 Core 错误明细
- [ ] **AC4** (PRD §Implementation Phases · Phase 3 验收): 支持取消或重试任务
- [ ] **AC5** (PRD §Technical Risks R5): 以 Core 为权威源；任务状态带心跳/TTL + reconcile 对账；UI 可见"最后同步时间"
- [ ] **AC6** (PRD §Decisions Log D1): jobs 经 `coreadapter` Contract v1 调用（可先用 Mock/CLI Adapter），不绕过 adapter 直连 Core

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-3.1.1 | TEST-3.1.1 | - | unit-test | Done |
| AC2 | SCEN-3.1.2 | TEST-3.1.2 | - | unit-test | Done |
| AC3 | SCEN-3.1.3 | TEST-3.1.3 | - | unit-test | Done |
| AC4 | SCEN-3.1.4 | TEST-3.1.4 | - | unit-test | Done |
| AC5 | SCEN-3.1.5 | TEST-3.1.5 | - | unit-test | Done |
| AC6 | SCEN-3.1.6 | TEST-3.1.6 | - | unit-test | Done |

## 8. Risks

- **R5**（任务编排与状态一致性，中·中）：本 task 核心风险——Core 权威源 + reconcile + 心跳/TTL。
- **R1 / R4 / R7**：经 Contract v1；Mock 贴 `IndexJob` must-have 字段；阶段进度/失败字段缺失须优雅降级。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。

## 10. Completion Notes

- **完成日期**：2026-05-23
- **改动文件**：
  - 新增 `console-api/internal/jobs/state_machine.go`（IndexJobState 5 常量 + CanTransition switch-based 状态机）
  - 新增 `console-api/internal/jobs/service.go`（Config / LoadConfig env 加载默认 30s/60s / Service / NewService / CreateIndexJob / CancelIndexJob / RetryIndexJob / ListIndexJobs / GetIndexJob 合并 Core+store + Core 不可达 StaleSync 软降级）
  - 新增 `console-api/internal/jobs/progress.go`（6 个 Publish helpers Created/Progress/Failed/Succeeded/Cancelled/Stale + buildEvent 对齐 contractv1.ObservabilityEvent must-have）
  - 新增 `console-api/internal/jobs/reconcile.go`（Reconciler / NewReconciler / Run / Tick + WithTickInterval Test API；对账 A=store 已结束同步终态 + 对账 B=Core 新发现 trigger_source=core + 心跳 TTL job_stale）
  - 新增 `console-api/internal/jobs/handler.go`（RegisterRoutes 5 端点 + cancel 子 group 挂 ConfirmMiddleware 双因子 + error → HTTP code mapping 404/409/502/500）
  - 新增 `console-api/internal/jobs/jobs_test.go`（6 个 TEST-3.1.X 覆盖 AC1-AC6 + sequentialHealthAdapter / callCounterAdapter / stubGetAdapter test 助手）
  - 新增 `console-api/internal/store/jobs.go`（JobsStore interface + JobRecord + JobsListFilter + ErrJobNotFound + InMemoryJobsStore 完整 CRUD impl；ToIndexJob/FromIndexJob 转换 helper）
  - 新增 `console-api/internal/store/migration/migrations/0002_jobs.up.sql`（CREATE TABLE jobs 16 字段含 trigger_source/retry_of/last_sync_error/last_synced_at/metadata jsonb + 2 索引 workspace+status / status+heartbeat partial WHERE active）
  - 新增 `console-api/internal/store/migration/migrations/0002_jobs.down.sql`（反向 DROP）
  - 修改 `console-api/internal/httpapi/router.go` `NewRouter(adapter, secCfg, token, hub, probe)` → `NewRouter(adapter, secCfg, token, hub, probe, jobsSvc)`（第三次扩签名，spec §5.3 R5 边界注 task-3.1 §3 装配点修改授权）；调 `jobs.RegisterRoutes(api, jobsSvc, secCfg)`
  - 修改 `console-api/cmd/console-api/main.go` 在 task-2.2 启动序后加 task-3.1 装配序：`jobs.LoadConfig` → `store.NewInMemoryJobsStore` → `jobs.NewService` → `jobs.NewReconciler` → `go reconciler.Run(ctx)`；保留 `listening on <bind addr>` stdout 日志（phase-2/3 §6 smoke 依赖）
  - 修改 `console-api/internal/httpapi/router_test.go` 适配新装配（newTestRouter 内建 jobsStore/jobsCfg/jobsSvc；TEST-1.3.4 路由数 4 → 9）
- **commit 列表**：
  - `2b5199e` test(jobs): 加 TEST-3.1.1~3.1.6 RED 覆盖 AC1-AC6 + §5.3 12 函数签名骨架
  - `e2ab8af` feat(jobs): 实现 §5.3 12 函数 + 5 模块 覆盖 AC1-AC6 全绿
  - `5ac3a53` refactor(httpapi,main): NewRouter 第三次扩 jobsSvc + main.go 装配 jobs.Service + Reconciler goroutine
- **§9 Verification 结果**：
  - install: ✅（bash tools/s2v-install.sh — console-api go mod download + console-web pnpm install 全过；无新依赖）
  - typecheck: ✅（bash tools/s2v-typecheck.sh — go vet ./... + tsc --noEmit 全过）
  - unit-test: ✅ 30 top-level passed / 0 failed（bash tools/s2v-unit-test.sh — console-api 8 包 30 top-level Tests + console-web 4 文件 7 tests + tooling self-test 10；task-1.x + task-2.1 + task-2.2 单测无回归）
- **剩余风险 / 未做项**：
  - console-web Index Jobs 页 UI 实装后置 task-3.2（消费 5 个 BFF endpoint + SSE event_type job_* 渲染进度）
  - 真实 HTTP/gRPC Core Adapter 实施后置 task-7.1（本 task 经 Mock Adapter 跑测；contractv1.IndexJob must-have 字段已对齐）
  - JobsStore 切真 PG 后置 v1.x（v1.0 用 InMemoryJobsStore 进程内单例；migration 0002_jobs.{up,down}.sql 已就位；task-1.4 PG pool 暴露后切 pgxJobsStore 即可）
  - 跨链路聚合 / metrics 端点后置 task-7.2 / v1.x
  - DAG / fan-out / 任务依赖 / 配额 / 限流 / 任务历史归档后置 v1.x（单 workspace 单 index job 串行已够 v1.0）
  - SSE 客户端重连/断点续传协议后置 v1.x（v1.0 客户端断开重连即重新订阅，丢中间 event 可接受）
- **下游 task 影响**：
  - task-3.2 console-web Index Jobs 页 UI 实装：消费 `POST /api/v1/jobs` / `GET /api/v1/jobs` / `GET /api/v1/jobs/:id` / `POST /api/v1/jobs/:id/cancel`（双因子 X-Confirm header + ?confirm query）/ `POST /api/v1/jobs/:id/retry` 5 个 BFF 端点 + SSE `event_type:job_created/job_progress/job_failed/job_succeeded/job_cancelled/job_stale` 渲染进度
  - task-7.2 跨链路聚合消费 `Service.ListIndexJobs(filter).TriggerSource` 字段统计次要指标"Console 触发占比 ≥80%"
  - task-7.1 真实 HTTP/gRPC/CLI Adapter 替换 Mock：jobs.Service 经依赖注入 `coreadapter.CoreAdapter` 接口探 Core（D1 唯一边界），自动适配，无需改 jobs / store 代码
  - phase-3 §6 端到端 smoke：AC-P3-1..7（含 trigger_source=console 落库 + SSE job_progress + cancel 双因子 412/200 + retry 新 jobID）由 task-3.1 + task-3.2 共同兑现；本 task 提供 backend BFF endpoint + SSE 推送，主 agent 在 task-3.2 merge 时跑全套 smoke
