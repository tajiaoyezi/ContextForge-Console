# Task `6.1`: `eval`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-23（主 agent 推 Draft→Ready；§3/§4/§5.2/§5.3 基于 PRD §Implementation Phases · Phase 6 验收 + §Technical Approach EvalRun must-have + §Decisions Log D3 schema_version + 同款 task pattern (5.1 memory) 推导落地；PRD §Open Questions "Eval 指标口径" 已收口 = Console v1.0 不强约束 metric 名集，直接渲染 Core 返的 `metrics map[string]float64`；N 默认 5 / 上限 50 经 env 配；case-level diff 用 case_id 作 key，比较 score / passed / actual_chunks——见 PRD §Open Questions；adapter v5 prereq TriggerEvalRun 采"独立 chore PR 同 v2/v3 模式"路径）。

**Priority**: P0
**Owner**: `tajiaoyezi`（实施 agent：待派工时定，候选 `claude-work-1`（优先）/ `codex` / `agy` / `droid`）
**Related Phase**: Phase 6 (`docs/specs/phases/phase-6-eval-reports.md`)
**Dependencies**: Phase 2（task-2.1 security——`/api/v1/eval-runs/*` 受 Auth/Readonly middleware 保护；task-2.2 observability——eval run 进度经 `Hub.Publish` SSE 推送 `eval_run_started` / `eval_run_progress` / `eval_run_completed`）；task-1.4 store（eval_runs 持久化经 PostgreSQL + migration `0004_eval_runs`）；task-1.5（console-web Next.js / RHF / Zod / TanStack / Tailwind 装配）；task-3.2（复用 `_fetch.ts` apiFetch + Zod fail-closed pattern + RHF 表单 pattern）；**上游 prereq**：task-1.2 coreadapter v5 增量（1 新方法 `TriggerEvalRun` + `EvalRunCreate` contractv1 type — 走独立 chore PR 同 task-3.1 时 task-1.2 v2 / task-5.1 时 v3 模式；亦可由本 task worker 一并做）

## 1. Background

Eval 回归对比兑现次要指标"保留/打开/对比最近 ≥ 5 次 eval run + 查看指标变化和用例级 diff"，是检索质量迭代的量化闭环。本 task 实现 `internal/eval` + `console-web/features/eval`。

## 2. Goal

可触发 eval run、持久化 eval run metadata 和 case result（带 `schema_version`）、展示 recall@k/precision 或 Core Eval 定义的指标、默认保留并对比最近 5 次 run（N 可配置）、展示用例级 diff 和失败 query。

## 3. Scope

### In Scope

- `console-api/internal/eval/` 新建包，含 4 个职责模块（同包，不同文件）：

  | 模块 | 文件 | 职责 |
  |---|---|---|
  | service | `service.go` | `Service` 编排核心：`TriggerEvalRun(req)` / `GetEvalRun(id)` / `ListRecentEvalRuns(N)` / `CompareEvalRuns(runIDs)` / `ListCaseResults(runID)`；trigger 时经 `adapter.TriggerEvalRun(ctx, req)` → 拿 `EvalRunID` → 落 `EvalRunsStore.Record(run)`（`schema_version="v1"`）→ publish `eval_run_started`；进度阶段经 `adapter.GetEvalRun(ctx, id)` 轮询拿 metrics/case_results 更新 store + publish `eval_run_progress` / `eval_run_completed`；CompareEvalRuns 拿 N≤5 runs 算 metrics delta + case-level diff（caseID 相同 → 比较 score/passed/expected_chunks）|
  | comparison | `comparison.go` | `MetricsDelta` 结构 + `BuildComparison(runs []EvalRun) Comparison`（含 metric diff: recall@k_v1 vs v2 升降 + case-level diff: pass→fail 视为 regression，fail→pass 视为 fix，同 pass/fail 不展示；输出 `regressions []CaseDiff` + `fixes []CaseDiff` + `metric_changes []MetricChange`）；`ListFailedCases(run) []CaseResult`（filter passed=false） |
  | handler | `handler.go` | Gin handler 注册：`POST /api/v1/eval-runs`（触发；不挂 ConfirmMiddleware — 创建非破坏性）/ `GET /api/v1/eval-runs`（最近 N 列表，query: N default 5 上限 50 / workspace_id 可选 filter）/ `GET /api/v1/eval-runs/:id`（详情含 metrics + case_results）/ `GET /api/v1/eval-runs/compare`（query: `run_ids=a,b,c` ≤5 个 → 返 Comparison 结构） |
  | config | `config.go` | `Config` 含 `DefaultRecentN=5` / `MaxRecentN=50` / `ProgressPollInterval=5s`；`LoadConfig()` 从 env `CONSOLE_API_EVAL_*` 加载 |

- `console-api/internal/store/eval_runs.go` 新建：`EvalRunsStore` interface + `EvalRunRecord` struct + `ErrEvalRunNotFound` + `InMemoryEvalRunsStore` impl（v1.0 fallback；migration `0004_eval_runs.{up,down}.sql` ready；切 pgx 留 v1.x issue 跟同 task-3.1/5.1 InMemory 模式）

- **migration**: `console-api/internal/store/migration/migrations/0004_eval_runs.up.sql` 含 `CREATE TABLE eval_runs` 字段 `eval_run_id / workspace_id / status / config_snapshot jsonb / metrics jsonb / case_results jsonb / started_at / finished_at / schema_version / created_at` + 索引 `workspace_id+started_at desc` / `status+started_at`；对应 `0004_eval_runs.down.sql` 反向 DROP

- `console-web/src/features/eval/` 新建 feature 模块：
  - 3 页面：`EvalRunsPage` (`/eval`) 列表 + 触发表单 / `EvalRunDetailPage` (`/eval/[id]`) 单 run 详情含 metrics + case_results / `EvalCompareView` (`/eval/compare?run_ids=a,b,c`) 最近 N 对比
  - 共享组件：`<TriggerEvalForm>`（RHF + Zod 表单：workspace_id + config_snapshot json 输入）/ `<MetricsTable>`（recall@k / precision 数值表）/ `<MetricsDeltaChart>`（多 run metrics 折线对比）/ `<CaseResultsList>`（case_id / score / passed badge / 失败 query 高亮）/ `<CaseDiffTable>`（regression vs fix 双列）/ `<FailedQueryList>`（聚合所有 case_results 中 passed=false 的 query）
  - API 客户端：`lib/api/eval.ts`（复用 task-3.2 `_fetch.ts` + Zod schema fail-closed for EvalRun + Comparison）
  - 路由 wrapper：`app/eval/page.tsx` / `app/eval/[id]/page.tsx` / `app/eval/compare/page.tsx`（task-1.5 已有 `/eval` placeholder → 本 task 覆盖）

- **装配点改动**：
  - `internal/httpapi/router.go` `NewRouter()` 加 `evalSvc *eval.Service` 参数（在 task-5.1 第五次扩 `(adapter, secCfg, token, hub, probe, jobsSvc, memSvc)` 基础上扩 `evalSvc`，**第六次扩**）；所有 eval 路由走 Auth/Readonly middleware 链，**不**挂 ConfirmMiddleware（trigger 是创建语义非破坏性；compare/list/get 是只读）
  - `cmd/console-api/main.go` 启动序：`evalCfg := eval.LoadConfig()` → `evalRunsStore := store.NewInMemoryEvalRunsStore()` → `evalSvc := eval.NewService(adapter, evalRunsStore, hub, evalCfg)` → `NewRouter(..., evalSvc)`
  - `components/layout/sidebar.tsx` Sidebar 加 "Eval Reports" nav item（task-5.1 后导航 9 → task-4.1 加 search-lab → 10 → 本 task 加 eval → 11 项）

- 配置：env 为主（`CONSOLE_API_EVAL_*`）；默认值：`DefaultRecentN=5` / `MaxRecentN=50` / `ProgressPollInterval=5s`

- Go 单测 + console-web Vitest 覆盖 §6 AC1-AC6

### Out Of Scope

- **Core Eval 算法本身**（recall@k / precision / 自定义 metric 计算实现）— 由 Core 提供，本 task 经 adapter.GetEvalRun 拿 metrics 字段渲染；Console **不**重算 metric（违反 D1，eval 算法属 Core 范畴）
- **eval dataset 上传 / 管理 UI**（query/expected 用例集）— v1.x；v1.0 假设 dataset 已在 Core 侧配置；本 task 触发时仅传 `config_snapshot`（含 dataset 引用 + retrieval params），不上传 dataset 内容
- **真实 HTTP / gRPC Core Adapter** — Phase 7 task-7.1；本 task 经 Mock Adapter 跑（v5 prereq 在 Mock 添加 TriggerEvalRun + 多 run 确定性数据供对比测）
- **eval run 长期归档 / 跨 workspace 聚合**（v1.x；v1.0 InMemory + N≤50 滑窗）
- **eval CI/CD 集成**（定时 cron 触发 / GitHub Action）— v1.x
- **手动 case 标注 / 反馈循环**（在 UI 给 case_result 加人工标注）— v1.x
- **trace level diff**（case_result 内 retrieval_trace 跨 run diff）— v1.x；v1.0 case-level diff 仅比较 score / passed / expected_chunks
- **trigger 时进度 SSE 强订阅**（v1.0 本 task publish 端 + 简单 poll 轮询 5s；前端 SSE 订阅由 task-7.2 跨链路聚合统一做）
- **console-web i18n** — v1.x

## 4. Users / Actors

- **本地开发者 / 平台工程师**（PRD 主要用户，Eval 回归对比场景 / 场景 5）：
  1. 调参（e.g. 调 hybrid 检索权重）后 → 打开 Eval Reports 页 → 点 "Trigger Eval Run" → `<TriggerEvalForm>` 填 workspace_id + config_snapshot（json）→ POST `/api/v1/eval-runs`
  2. 后端 `Service.TriggerEvalRun()` → `adapter.TriggerEvalRun()` → 落 store + publish `eval_run_started` → 前端跳 `/eval/:id` 详情页 → 轮询 5s 拉 GET `/eval-runs/:id` 更新 metrics 字段
  3. 完成后 → 自动跳 / 点 "Compare to Recent 5" → `/eval/compare?run_ids=新id,上次id,...` → `<MetricsDeltaChart>` 展示 recall@k 升降 + `<CaseDiffTable>` 展示 regression(pass→fail) 与 fix(fail→pass)
  4. 点某 case → 跳 case detail（v1.0 兜底 anchor / 详情面板）→ 看 case_id / query / expected_chunks / actual_results / score / passed
  5. `<FailedQueryList>` 聚合所有 case_results.passed=false 的 query 列表 → 用户用作下次调参输入
  6. 终态：用户兑现次要指标"保留/打开/对比最近 ≥ 5 次 eval run + 查看指标变化和用例级 diff"
- **次要指标统计**（PRD §Success Metrics "可保留、打开并对比最近 ≥ 5 次 eval run"）：经 `Service.ListRecentEvalRuns(5)` 直接兑现；本 task 落 store 是兑现核心
- **安全 / 审计**：eval_runs 表所有 record 不删（即使 workspace soft-delete）+ 含 `schema_version='v1'` 字段，为未来 schema 演进 / 审计追溯预留；trigger 非破坏（不挂 ConfirmMiddleware）但 readonly mode 下仍被 ReadonlyMiddleware 拦截 403（PRD §Constraints 安全 / task-2.1 AC3）
- **运维 / health 探针**：Core 不可达时 `/api/v1/eval-runs` POST 立即返 503（不挂起请求；同 task-3.1 / 5.1 策略）；进行中 run 在 Core 重启后由 progress poll 拿到 status=failed/cancelled 同步 store

## 5. Behavior Contract

eval run 触发→持久化（`EvalRun` must-have 字段 + `schema_version`）；最近 N（默认 5，可配置）对比；指标变化 + 用例级 diff + 失败 query 展示契约。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Implementation Phases Phase 6 验收 + §Technical Approach（`EvalRun` must-have 字段 / 页面 IA Eval Reports）+ §Open Questions（Eval 指标口径）+ §Success Metrics 次要指标
- `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）+ `docs/decisions/adr-003-postgres-redis-persistence.md`（D3：schema_version / 保留对比历史）+ `docs/decisions/adr-008-contract-v1-adapters.md`（D8）
- 上游 spec：`docs/specs/tasks/task-1.2-coreadapter.md`（`adapter.GetEvalRun()` 已就位 + v5 prereq 扩 `TriggerEvalRun`）+ `docs/specs/tasks/task-1.4-store.md`（store / migration / InMemory fallback）+ `docs/specs/tasks/task-2.1-security.md`（Auth/Readonly middleware）+ `docs/specs/tasks/task-2.2-observability.md`（`Hub.Publish` SSE）+ `docs/specs/tasks/task-5.1-memory.md`（同款 service/store/handler 模式 + InMemoryStore fallback / schema_version pattern）
- 对应 BDD：`test/features/eval.feature`

### 5.2 Imports

- **后端 Go 标准库**：`context` / `database/sql` / `encoding/json` / `errors` / `fmt` / `net/http` / `sort` / `sync` / `time`
- **后端已有第三方**（task-1.3/1.4 R7 加入，本 task **不新增**）：`github.com/gin-gonic/gin` / `github.com/jackc/pgx/v5`（依 task-1.4 实际选型）
- **后端 Console 内部**：
  - `internal/coreadapter`（经 `adapter.TriggerEvalRun(ctx, req)` + `adapter.GetEvalRun(ctx, id)` — TriggerEvalRun 由 task-1.2 v5 prereq 提供 / 未提供则本 task worker 同 task-3.1/5.1 模式 R7 协议补）
  - `internal/coreadapter/contractv1`（`EvalRun` struct 已存在 + 新增 `EvalRunCreate` struct — `workspace_id / config_snapshot / dataset_ref`）
  - `internal/observability`（`Hub.Publish` 推 `eval_run_started` / `eval_run_progress` / `eval_run_completed` 事件）
  - `internal/security`（eval handler 受 `AuthMiddleware` / `ReadonlyMiddleware` 保护；不挂 `ConfirmMiddleware` — trigger 非破坏性）
  - `internal/store`（`EvalRunsStore` interface 经 task-1.4 store layer 实现 — v1.0 InMemory fallback）
- **前端已有第三方**（task-1.5 / 3.2 R7 加入，本 task **不新增**）：`next` / `react` / `react-dom` / `@tanstack/react-query` / `react-hook-form` / `zod` / `@hookform/resolvers/zod` / `tailwindcss` / Vitest + `@testing-library/react`
- **前端 console-web 内部**：
  - `lib/api/_fetch.ts`（task-3.2 已建：apiFetch + Zod fail-closed）
  - `features/workspace/components/confirm-dialog`（task-3.2 已建，本 task 不必用 — eval trigger 非破坏）
  - 复用 task-1.5 / 3.2 已建 Layout / Header / Sidebar
- **不引入**：
  - 任何 charting / dashboard 库（v1.0 `<MetricsDeltaChart>` 用 Tailwind grid + SVG line 自绘足够；Recharts/ECharts 留 task-7.3 跨链路 dashboard 或 v1.x）
  - 任何 state mgmt lib（Redux / Zustand）— TanStack Query cache 已够
  - 任何 form lib（已 RHF + Zod）
  - `@tanstack/react-virtual`（case_results 数量 v1.0 假设 ≤ 200 / 普通渲染 ；> 200 时启用虚拟滚动留 v1.x）
  - i18n 库（v1.x）

> 本 task 无新第三方依赖；如发现需新增 → 写 `NEEDS-DEP-task-6.1.md` 走 R7。
> adapter v5 1 新方法若 task-1.2 v5 prereq chore PR 未先 merge → worker 同 task-3.1/5.1 时模式：写 `SPEC-DRIFT-task-6.1.md` 或直接合入本 task PR 由 worker 一并做（推荐前者 — 边界清晰）。

### 5.3 函数签名

**包内核心类型 + 8 个函数 / 方法**（service 5 含 NewService / TriggerEvalRun / GetEvalRun / ListRecentEvalRuns / CompareEvalRuns / ListCaseResults + comparison 1 BuildComparison + handler RegisterRoutes 1 + config LoadConfig 1）。精确签名由实施 agent 在 RED 阶段按本骨架落地。

```go
package eval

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

// ────────── Config ──────────

type Config struct {
    DefaultRecentN       int           // 默认 5；env CONSOLE_API_EVAL_DEFAULT_RECENT_N
    MaxRecentN           int           // 默认 50（上限）；env CONSOLE_API_EVAL_MAX_RECENT_N
    ProgressPollInterval time.Duration // 默认 5s；env CONSOLE_API_EVAL_PROGRESS_POLL_INTERVAL
}

// LoadConfig 从 env 加载 eval 配置（带默认值）
func LoadConfig() (*Config, error)

// ────────── Service ──────────

type Service struct {
    adapter coreadapter.CoreAdapter
    store   store.EvalRunsStore
    hub     *observability.Hub
    cfg     *Config
}

// NewService 建服务（注入 adapter / store / hub / cfg）
func NewService(adapter coreadapter.CoreAdapter, evalStore store.EvalRunsStore, hub *observability.Hub, cfg *Config) *Service

// TriggerEvalRun 触发 eval run
//   - 经 adapter.TriggerEvalRun(ctx, req) 拿新 EvalRun（status="running"）
//   - 落 store：含 schema_version="v1"（D3 / AC2 / AC5）
//   - publish ObservabilityEvent (event_type="eval_run_started", source="eval")
//   - 后台 goroutine 起 progress poll：每 cfg.ProgressPollInterval 调 adapter.GetEvalRun()
//     直到 status="succeeded"/"failed"/"cancelled" → 更新 store + publish eval_run_completed
//     （v1.0 简单 poll；流式 SSE 进度推送由 task-7.2 跨链路聚合接）
func (s *Service) TriggerEvalRun(ctx context.Context, req contractv1.EvalRunCreate) (contractv1.EvalRun, error)

// GetEvalRun 详情（含 metrics + case_results 全集）
//   - 经 store 读 + 经 adapter.GetEvalRun() 拉最新 Core 状态合并（Core 权威源 + store 缓存）
//   - 合并优先级：Core 字段覆盖 store 字段（除 schema_version / created_at 等不可变字段）
func (s *Service) GetEvalRun(ctx context.Context, runID string) (contractv1.EvalRun, error)

// ListFilter 列表过滤
type ListFilter struct {
    WorkspaceID string
    N           int // 默认 cfg.DefaultRecentN (5)；上限 cfg.MaxRecentN (50)；按 started_at desc 取 N 条
}

// ListRecentEvalRuns 列最近 N runs（默认 5；按 started_at desc）
//   - 经 store 读 + 不调 adapter（store 是单一事实源；trigger 时落 + progress 时更新已确保鲜度）
func (s *Service) ListRecentEvalRuns(ctx context.Context, filter ListFilter) ([]contractv1.EvalRun, error)

// CompareEvalRuns 对比 ≤5 runs（AC4 / 次要指标）
//   - runIDs 顺序作 comparison axis（runIDs[0] = baseline，其余为 compare 列）
//   - 经 store 拿各 run → 经 BuildComparison 算 metric delta + case-level diff
func (s *Service) CompareEvalRuns(ctx context.Context, runIDs []string) (Comparison, error)

// ListCaseResults 单 run 的 case_results（含 failed query 聚合）
//   - 经 store 拿；filter onlyFailed=true 时只返 passed=false 的 case
func (s *Service) ListCaseResults(ctx context.Context, runID string, onlyFailed bool) ([]contractv1.CaseResult, error)

// ────────── Comparison ──────────

// MetricChange 单 metric 跨 run delta（AC5）
type MetricChange struct {
    Metric    string    // "recall@k=10" / "precision" / 由 Core metrics 字段定
    Values    []float64 // 长度等于 runIDs 长度；按顺序对应 baseline + compare runs
    Delta     []float64 // 长度 len(Values)-1；Values[i+1] - Values[0]（vs baseline）
}

// CaseDiff 单 case 跨 run 状态变化（AC5）
type CaseDiff struct {
    CaseID       string
    Query        string  // case query 字符串（PRD §User Flow 失败 query）
    Statuses     []string // 长度等于 runIDs 长度；"passed" / "failed" / "missing"
    Kind         string  // "regression"（baseline pass → compare fail）/ "fix"（baseline fail → compare pass）/ "stable"
}

// Comparison 比较结果
type Comparison struct {
    RunIDs         []string         // baseline + compare runs
    MetricChanges  []MetricChange
    Regressions    []CaseDiff       // baseline pass → compare fail
    Fixes          []CaseDiff       // baseline fail → compare pass
    StableCount    int              // 不变（pass→pass 或 fail→fail）case 数（不列详情，列计数）
}

// BuildComparison 给定 N runs 算 Comparison（comparison.go 实现）
//   - case_id 用作 matching key（caseID 缺失视为 "missing"）
//   - metrics key 用作 matching key（metric 缺失某 run 视为 NaN，Delta 计算时跳过）
func BuildComparison(runs []contractv1.EvalRun) Comparison

// ────────── Handlers ──────────

// RegisterRoutes 路由注册（router.go 在 /api/v1 group 调用）
//   - 进 group：已挂 AuthMiddleware + ReadonlyMiddleware（task-2.1）
//     ↳ ReadonlyMiddleware 拦 POST /eval-runs → 403 当 Readonly=true（trigger 是写操作）
//   - 本函数**不**挂 ConfirmMiddleware（PRD §Decisions Log D5：trigger 非破坏；compare/list/get 只读）
//   - POST /api/v1/eval-runs                triggerHandler  body: EvalRunCreate
//   - GET  /api/v1/eval-runs                listHandler     query: n / workspace_id
//   - GET  /api/v1/eval-runs/:id            getHandler
//   - GET  /api/v1/eval-runs/compare        compareHandler  query: run_ids=a,b,c (≤5 个)
//   - GET  /api/v1/eval-runs/:id/cases      listCasesHandler  query: only_failed=true|false
func RegisterRoutes(rg *gin.RouterGroup, svc *Service)
```

**Store 接口签名**（`console-api/internal/store/eval_runs.go`，同 task-3.1 / 5.1 InMemory 模式）：

```go
package store

import (
    "context"
    "errors"
    "sync"
    "time"

    "<module-path>/console-api/internal/coreadapter/contractv1"
)

var ErrEvalRunNotFound = errors.New("eval run not found")

// EvalRunRecord 内部表示（API 层经 contractv1.EvalRun 暴露）
type EvalRunRecord struct {
    EvalRunID      string
    WorkspaceID    string
    Status         string  // running / succeeded / failed / cancelled
    ConfigSnapshot map[string]any  // PRD EvalRun.config_snapshot
    Metrics        map[string]float64  // PRD EvalRun.metrics
    CaseResults    []contractv1.CaseResult  // PRD EvalRun.case_results
    StartedAt      time.Time
    FinishedAt     *time.Time
    SchemaVersion  string  // v1.0 固定 "v1"（AC2 / D3）
    CreatedAt      time.Time
}

type EvalRunsStore interface {
    Record(ctx context.Context, rec EvalRunRecord) error
    Update(ctx context.Context, rec EvalRunRecord) error  // progress poll 时更新
    GetByID(ctx context.Context, id string) (EvalRunRecord, error)
    ListRecent(ctx context.Context, filter EvalRunsListFilter) ([]EvalRunRecord, error)
}

type EvalRunsListFilter struct {
    WorkspaceID string
    N           int // 上限 50
}

// InMemoryEvalRunsStore v1.0 fallback（同 task-3.1 InMemoryJobsStore / 5.1 InMemoryMemoryOpsStore 模式；
// v1.x 切 pgxEvalRunsStore 见 issue 跟踪）
type InMemoryEvalRunsStore struct {
    mu      sync.RWMutex
    records map[string]EvalRunRecord  // by EvalRunID
}

func NewInMemoryEvalRunsStore() *InMemoryEvalRunsStore
```

**adapter v5 prereq 增量**（`console-api/internal/coreadapter/coreadapter.go` — 同 v2/v3/v4 模式 走独立 chore PR）：

```go
// Eval 操作（Phase 6 task-6.1 eval 调；v5 prereq）
//
// TriggerEvalRun 触发新 eval run（status="running"；Core 接受后返回，progress 经 GetEvalRun 轮询）
//   - req 含 workspace_id / config_snapshot / 可选 dataset_ref
//   - 返新建的 EvalRun 完整对象（must-have 字段全；metrics / case_results 此时为空 map / 空 slice）
TriggerEvalRun(ctx context.Context, req contractv1.EvalRunCreate) (contractv1.EvalRun, error)
```

新增 contractv1 类型：

```go
// EvalRunCreate —— TriggerEvalRun 入参（Phase 6 prereq v5 / SPEC-DRIFT D2 同 WorkspaceCreate / MemoryOperation 模式）
type EvalRunCreate struct {
    WorkspaceID    string         `json:"workspace_id"`
    ConfigSnapshot map[string]any `json:"config_snapshot"`
    DatasetRef     string         `json:"dataset_ref,omitempty"`  // optional Core 侧 dataset 引用
}

// CaseResult —— EvalRun.case_results 元素（PRD §Technical Approach EvalRun must-have 字段下层）
// v1.0 由 Core 提供；Console 渲染层只用必需子集
type CaseResult struct {
    CaseID         string   `json:"case_id"`
    Query          string   `json:"query"`
    ExpectedChunks []string `json:"expected_chunks"`  // 期望召回的 chunk_id 列表
    ActualChunks   []string `json:"actual_chunks"`    // 实际召回
    Score          float64  `json:"score"`
    Passed         bool     `json:"passed"`           // PRD §User Flow 失败诊断 case-level pass/fail
}
```

**装配点改动**（修改 task-5.1 后已挂载的 `internal/httpapi/router.go`，**第六次扩签名**）：

```go
// 改前（task-5.1）:
//   func NewRouter(adapter, secCfg, token, hub, probe, jobsSvc, memSvc) *gin.Engine

// 改后（task-6.1，第六次扩）:
func NewRouter(
    adapter coreadapter.CoreAdapter,
    secCfg *security.Config,
    token string,
    hub *observability.Hub,
    probe *observability.HealthProbe,
    jobsSvc *jobs.Service,
    memSvc *memory.Service,
    evalSvc *eval.Service,  // 新增
) *gin.Engine {
    // ...task-2.1/2.2/3.1/3.2/5.1 同款 middleware 链 + 端点...
    eval.RegisterRoutes(api, evalSvc)  // 新增
    return r
}
```

`cmd/console-api/main.go` 同步：在 task-5.1 memory 装配后加 `evalCfg := eval.LoadConfig()` → `evalRunsStore := store.NewInMemoryEvalRunsStore()` → `evalSvc := eval.NewService(adapter, evalRunsStore, hub, evalCfg)` → `NewRouter(..., evalSvc)`。

> **R5 边界注**：本节扩展 `NewRouter` 签名同 task-2.1/2.2/3.1/5.1 同款理由（task-1.3 §10 明确"Phase 2-6+ 在骨架上挂载"），合规。

---

**前端 TypeScript：`console-web/src/lib/api/eval.ts`**：

```typescript
import { z } from 'zod';
import { apiFetch } from './_fetch';

export const CaseResultSchema = z.object({
    case_id: z.string(),
    query: z.string(),
    expected_chunks: z.array(z.string()),
    actual_chunks: z.array(z.string()),
    score: z.number(),
    passed: z.boolean(),
});
export type CaseResult = z.infer<typeof CaseResultSchema>;

// EvalRunSchema 镜像 contractv1.EvalRun must-have 字段
export const EvalRunSchema = z.object({
    eval_run_id: z.string(),
    workspace_id: z.string(),
    status: z.enum(['running', 'succeeded', 'failed', 'cancelled']),
    config_snapshot: z.record(z.unknown()),
    started_at: z.string().datetime(),
    finished_at: z.string().datetime().nullable(),
    metrics: z.record(z.number()),  // {recall@k=10: 0.8, precision: 0.75, ...} 由 Core 定
    case_results: z.array(CaseResultSchema),
    schema_version: z.literal('v1'),  // AC2 / D3
});
export type EvalRun = z.infer<typeof EvalRunSchema>;

export const EvalRunCreateSchema = z.object({
    workspace_id: z.string().min(1),
    config_snapshot: z.record(z.unknown()).default({}),
    dataset_ref: z.string().optional(),
});
export type EvalRunCreate = z.infer<typeof EvalRunCreateSchema>;

// Comparison schemas
export const MetricChangeSchema = z.object({
    metric: z.string(),
    values: z.array(z.number()),
    delta: z.array(z.number()),
});

export const CaseDiffSchema = z.object({
    case_id: z.string(),
    query: z.string(),
    statuses: z.array(z.enum(['passed', 'failed', 'missing'])),
    kind: z.enum(['regression', 'fix', 'stable']),
});

export const ComparisonSchema = z.object({
    run_ids: z.array(z.string()).min(2).max(5),
    metric_changes: z.array(MetricChangeSchema),
    regressions: z.array(CaseDiffSchema),
    fixes: z.array(CaseDiffSchema),
    stable_count: z.number().int().nonnegative(),
});
export type Comparison = z.infer<typeof ComparisonSchema>;

// API
export async function triggerEvalRun(req: EvalRunCreate): Promise<EvalRun>;
export async function listRecentEvalRuns(workspaceID?: string, n?: number): Promise<EvalRun[]>;
export async function getEvalRun(id: string): Promise<EvalRun>;
export async function compareEvalRuns(runIDs: string[]): Promise<Comparison>;
export async function listCaseResults(runID: string, onlyFailed: boolean): Promise<CaseResult[]>;
```

**前端 React：`console-web/src/features/eval/`** —— 3 页面 + 6 组件：

```typescript
// ────────── eval-runs-page.tsx ──────────
export default function EvalRunsPage(): JSX.Element;
//   - 左侧 <TriggerEvalForm onSubmit={triggerEvalRun} />
//   - 右侧最近 5 runs 列表（点 → /eval/:id）+ "Compare Selected" 按钮（多选 ≤5 → /eval/compare?run_ids=...）

// ────────── eval-run-detail-page.tsx ──────────
export interface EvalRunDetailPageProps { params: { id: string }; }
export default function EvalRunDetailPage(props: EvalRunDetailPageProps): JSX.Element;
//   - useQuery({ queryKey: ['eval-run', id], queryFn: () => getEvalRun(id),
//     refetchInterval: (data) => data?.status === 'running' ? 5000 : false })
//   - <MetricsTable metrics={run.metrics} />
//   - <CaseResultsList cases={run.case_results} onCaseClick={...} />
//   - <FailedQueryList cases={run.case_results.filter(c => !c.passed)} />

// ────────── eval-compare-view.tsx ──────────
export default function EvalCompareView(): JSX.Element;
//   - useSearchParams → run_ids → useQuery(compareEvalRuns)
//   - <MetricsDeltaChart changes={comp.metric_changes} runIDs={comp.run_ids} />
//   - <CaseDiffTable regressions={comp.regressions} fixes={comp.fixes} stableCount={comp.stable_count} />

// ────────── components/trigger-eval-form.tsx ──────────
export interface TriggerEvalFormProps {
    onSubmit: (req: EvalRunCreate) => void | Promise<void>;
}
export function TriggerEvalForm(props: TriggerEvalFormProps): JSX.Element;
//   - RHF + Zod EvalRunCreateSchema；workspace_id input + config_snapshot json textarea（JSON 校验由 Zod 走 z.preprocess JSON.parse）

// ────────── components/metrics-table.tsx ──────────
export interface MetricsTableProps { metrics: Record<string, number>; }
export function MetricsTable(props: MetricsTableProps): JSX.Element;
//   - <table> name | value，按 key 排序

// ────────── components/metrics-delta-chart.tsx ──────────
export interface MetricsDeltaChartProps {
    changes: MetricChange[];
    runIDs: string[];
}
export function MetricsDeltaChart(props: MetricsDeltaChartProps): JSX.Element;
//   - Tailwind grid + SVG line chart 自绘（不引 Recharts/ECharts，v1.0 极简）；x 轴 runIDs / y 轴 metric 数值

// ────────── components/case-results-list.tsx ──────────
export interface CaseResultsListProps {
    cases: CaseResult[];
    onCaseClick?: (c: CaseResult) => void;
}
export function CaseResultsList(props: CaseResultsListProps): JSX.Element;
//   - 列表 case_id / query / score badge / passed badge (绿/红)；点击 trigger onCaseClick

// ────────── components/case-diff-table.tsx ──────────
export interface CaseDiffTableProps {
    regressions: CaseDiff[];
    fixes: CaseDiff[];
    stableCount: number;
}
export function CaseDiffTable(props: CaseDiffTableProps): JSX.Element;
//   - 双列 regression vs fix；底部 "stable: N" 计数

// ────────── components/failed-query-list.tsx ──────────
export interface FailedQueryListProps { cases: CaseResult[]; }
export function FailedQueryList(props: FailedQueryListProps): JSX.Element;
//   - 聚合 passed=false 的 query 列表（去重）
```

> **R5 边界注**：本节扩展 `NewRouter` 签名（第六次扩）+ `console-api/internal/eval/` 新建包属 D1 边界内（经 adapter 不直连 Core）；前端新增 feature 模块在 task-1.5 §10 下游影响"Phase 6+ feature 在骨架上挂载"授权范围。

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [x] **AC1** (PRD §Implementation Phases · Phase 6 验收): 可触发 eval run
- [x] **AC2** (PRD §Implementation Phases · Phase 6 验收 / §Decisions Log D3): 可持久化 eval run metadata 和 case result，记录带 `schema_version`
- [x] **AC3** (PRD §Implementation Phases · Phase 6 验收): 可展示 recall@k / precision 或 Core Eval 定义的指标
- [x] **AC4** (PRD §Implementation Phases · Phase 6 验收 / §Success Metrics 次要指标): 默认可保留并对比最近 5 次 run（N 值可配置，默认 5）
- [x] **AC5** (PRD §Implementation Phases · Phase 6 验收): 可展示用例级 diff 和失败 query
- [x] **AC6** (PRD §Decisions Log D1): eval 经 `coreadapter` Contract v1（可先用 Mock/CLI Adapter），不绕过 adapter

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-6.1.1 | TEST-6.1.1 | - | unit-test | Done |
| AC2 | SCEN-6.1.2 | TEST-6.1.2 | - | unit-test | Done |
| AC3 | SCEN-6.1.3 | TEST-6.1.3 | - | unit-test | Done |
| AC4 | SCEN-6.1.4 | TEST-6.1.4 | - | unit-test | Done |
| AC5 | SCEN-6.1.5 | TEST-6.1.5 | - | unit-test | Done |
| AC6 | SCEN-6.1.6 | TEST-6.1.6 | - | unit-test | Done |

## 8. Risks

- **关联 Open Question**（Eval 指标口径）：recall@k/precision/自定义由 Core Eval 定义，N 值（默认 5）与用例级 diff 粒度——Ready 前与 Core owner 确认。
- **R1 / R4 / R7**：经 Contract v1；Mock 须产出可对比多 run；`EvalRun` 字段缺失优雅降级。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。

## 10. Completion Notes

- **完成日期**：2026-05-24
- **改动文件**：
  - console-api/internal/coreadapter/coreadapter.go（修改 — CoreAdapter interface 加 TriggerEvalRun，v5 prereq）
  - console-api/internal/coreadapter/contractv1/contractv1.go（修改 — EvalRun.Status 字段 + CaseResults [] typed slice + 新 EvalRunCreate + CaseResult types）
  - console-api/internal/coreadapter/mock.go（修改 — TriggerEvalRun (atomic seq id) + GetEvalRun 返 3 case (2 pass / 1 fail) 演示 + Status 字段）
  - console-api/internal/coreadapter/coreadapter_test.go（修改 — EvalRun must-have 字段加 'status'）
  - console-api/internal/eval/config.go（新增 — Config + LoadConfig env 解析）
  - console-api/internal/eval/comparison.go（新增 — BuildComparison metric delta + case diff 算法 + ListFailedCases）
  - console-api/internal/eval/service.go（新增 — Service 5 方法 + GetEvalRun 合并 store/Core + publish events）
  - console-api/internal/eval/handler.go（新增 — RegisterRoutes 5 endpoints）
  - console-api/internal/eval/eval_test.go（新增 — TEST-6.1.1~6.1.6 共 6 case 覆盖 AC1-AC6）
  - console-api/internal/store/eval_runs.go（新增 — EvalRunsStore interface + InMemoryEvalRunsStore + EvalRunRecord + EvalRunsListFilter + ErrEvalRunNotFound）
  - console-api/internal/store/migration/migrations/0004_eval_runs.{up,down}.sql（新增 — PG migration）
  - console-api/internal/httpapi/router.go（修改 — 第六次扩 NewRouter 签名加 evalSvc + 路由注册）
  - console-api/internal/httpapi/router_test.go（修改 — helper 同步注入 evalSvc）
  - console-api/cmd/console-api/main.go（修改 — 装配 evalCfg / evalRunsStore / evalSvc）
  - console-web/src/lib/api/eval.ts（新增 — 6 Zod schemas + 5 API 函数 fail-closed）
  - console-web/src/lib/api/eval.test.ts（新增 — 9 case schema_version=v1/status enum/run_ids≥2/kind enum 全 fail-closed）
  - console-web/src/features/eval/{eval-runs-page,eval-run-detail-page,eval-compare-view}.tsx（新增 — 3 页面）
  - console-web/src/features/eval/components/{trigger-eval-form,metrics-table,case-results-list,failed-query-list,case-diff-table,metrics-delta-chart}.tsx（新增 — 6 组件）
  - console-web/src/app/eval-reports/page.tsx（修改 — /eval-reports 路由覆盖 task-1.5 placeholder）
  - console-web/src/app/eval-reports/[id]/page.tsx（新增 — Next.js 15 async + await params）
  - console-web/src/app/eval-reports/compare/page.tsx（新增）
- **commit 列表**：
  - 2f60545 feat(eval): 实现 Eval Reports — service + comparison + store + migration + handler + 7 前端文件 覆盖 AC1-AC6
  - 86f64d3 drift(eval): 闭环 SPEC-DRIFT-task-6.1.md — adapter v5 prereq + EvalRun typed 化 自决变通 B 已落地
- **§9 Verification 结果**：
  - install: ✅（bash tools/s2v-install.sh — 无新第三方依赖）
  - typecheck: ✅（bash tools/s2v-typecheck.sh — go vet 0 issue + tsc 0 error）
  - unit-test: 83 passed / 0 failed（console-web vitest 20 files 83 case，含 lib/api/eval.test.ts 9 case）+ console-api go test ./... 全包 ok（含 internal/eval/ 6 case + coreadapter EvalRun must-have status 校验）
- **剩余风险 / 未做项**：
  - SPEC-DRIFT 自决变通 B：adapter v5 prereq + EvalRun typed 化 合入本 task feat PR 而非独立 chore PR（详 commit 86f64d3）
  - v1.0 GetEvalRun 在调用时合并 store + Core 最新数据 + 自动 publish eval_run_completed；spec §5.3 提到的"后台 goroutine 起 progress poll" 简化为前端 useQuery refetchInterval=5s（避免 service 内部隐式 goroutine 生命周期复杂度）；语义等价 + 前端可见进度
  - mock GetEvalRun 始终返 succeeded + 3 固定 case；真 Core (task-7.1) ErrNotFound 路径未在 v1.0 覆盖（mock 不区分 id）
  - InMemoryEvalRunsStore 进程重启丢数据；切 pgxEvalRunsStore 留 v1.x（migration 0004 已 ready）
- **下游 task 影响**：
  - task-7.1 conformance suite 须覆盖 TriggerEvalRun + GetEvalRun + EvalRun.Status/CaseResults typed (task-7.1 §3 已含"interface 全部方法")
  - task-7.2 跨链路聚合订阅 eval_run_started / eval_run_completed 事件
  - task-7.3 phase-6 §6 smoke 5 curl 已可跑（mock 模式）；docker compose 全栈跑由 task-7.3 启
  - 后续 phase-6 Status: Draft → Done 走独立 chore PR（per memory feedback-phase-status-promotion-via-chore-pr）— phase-6 单 task，本 task 合入后立即可跑 phase-6 §6 smoke
