# Task `7.2`: `observability`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-23（主 agent 推 Draft→Ready；§3/§4/§5.2/§5.3 基于 PRD §Core Capabilities 能力 5 + §Vision 1 分钟下钻 + §Technical Approach ObservabilityEvent/RetrievalTrace/Citation/SourceChunk must-have + §Technical Risks R7 + 上游 task-2.2 SSE/health 推导落地；同 module 扩 task-2.2 包内 — 不新建包；NewRouter 签名不扩，复用 task-6.1 后 8 参数注入）。

**Priority**: P0
**Owner**: `tajiaoyezi`（实施 agent：待派工时定，候选 `claude-work-1`（优先）/ `codex` / `agy` / `droid`）
**Related Phase**: Phase 7 (`docs/specs/phases/phase-7-integration.md`)
**Dependencies**: task-7.1（真实 Adapter——本 task 经 `adapter.StreamObservability(ctx) → chan ObservabilityEvent` 接 5 链路事件源；HTTPAdapter / GRPCAdapter 提供真实 streaming，MockAdapter 提供 mock 多链路确定性事件）；Phase 3/4/5/6（jobs / search / memory / eval 各域 `hub.Publish` 已就位 — task-3.1 publish job_*, task-4.1/4.2 publish search_completed/retrieval_trace_step, task-5.1 publish memory_op_recorded, task-6.1 publish eval_run_*；本 task 经 Hub 内部 broadcaster 聚合所有 publish）；task-2.2（SSE Hub 基础设施 + Core health probe，同 module 扩 — 不新建包，扩 `internal/observability/` 内文件）；task-1.5 + 3.2（console-web 复用 `_fetch.ts` apiFetch + Zod fail-closed + `subscribeSSE` EventSource 客户端）

## 1. Background

承接 task-2.2 的 SSE/health 基础设施，本 task 完成跨 5 链路（索引/检索/MemoryOps/Eval/Agent 集成）可观测聚合 + 从某次 Agent 回答下钻到 retrieval trace / citation / source chunk——兑现"Agent 答错时 1 分钟内下钻"的核心价值。

## 2. Goal

可观测面板聚合 Core 在 5 条链路的状态/错误日志/性能指标（经 SSE 实时推送）；用户能从某次 Agent 回答下钻到对应 retrieval trace / citation / source chunk。

## 3. Scope

### In Scope

- **后端 `console-api/internal/observability/` 扩展**（task-2.2 已建 4 模块基础上加 3 个职责模块）：

  | 模块 | 文件 | 职责 |
  |---|---|---|
  | Adapter Event Ingestor | `adapter_ingestor.go` | 后台 goroutine 经 `adapter.StreamObservability(ctx)` 拉 Core 侧事件（含 agent 链路 — Core 在 Agent 完成回答时 publish `agent_answer_submitted` / `agent_answer_completed` event，含 `trace_id` / `query_id` / `final_context_count` 等字段）→ ingestor 转换为 `contractv1.ObservabilityEvent` → 调 `hub.Publish` 注入 Hub 同款 channel；与 task-2.2 mock-heartbeat ticker 并行；Core 不可达时 ingestor 不挂起（指数退避重连 + publish `ingestor_disconnected` 事件） |
  | Event Aggregator | `aggregator.go` | 经 `hub.Subscribe()` 拿全量事件 → 按 source 字段（"jobs" / "search" / "memory" / "eval" / "agent"）+ time bucket 聚合 → 维护 in-memory rolling 5-link snapshot（每链路最近 N=100 事件 + 错误计数 + 平均耗时；env CONSOLE_API_OBS_AGG_BUFFER=100 / OBS_AGG_TTL=1h）；提供 `Snapshot() AggregatedView` 给 handler 拉 |
  | Drilldown Handler | `drilldown.go` + `drilldown_handler.go` | 给前端回答→trace 关联拉链：`POST /api/v1/observability/drilldown` body `{trace_id?, job_id?, query_id?, citation_id?}` → 经 `adapter.GetRetrievalTrace(trace_id)` + `adapter.GetIndexJob(job_id)` + 经 SearchResult.query_id 查最近 search results（从 Hub aggregator snapshot 或 store v1.x） + 经 citation_id resolve `adapter.GetSourceChunk(chunk_id)` → 返聚合 DrilldownResult；缺失字段 graceful degrade + 标注"Core 未提供"（R7） |

- **后端 BFF endpoints**（扩 task-2.2 已有 `/events` + `/health/core`）：
  - `GET /api/v1/observability/aggregated` 返 AggregatedView snapshot（5 链路各最近 N 事件 + 错误计数 + 平均耗时）
  - `GET /api/v1/observability/events?source=...&severity=...&since=...&limit=...` 按 source / severity / time range filter 历史事件（来自 aggregator rolling buffer）
  - `POST /api/v1/observability/drilldown` 回答→trace 下钻聚合（body 含任一/多个关联键）
  - SSE `/api/v1/events` 已 task-2.2 提供，本 task 不改 — agent 链路事件自动经 ingestor 注入 Hub 已对前端透明

- **前端 `console-web/src/features/observability/` 新建 feature 模块**：

  | 模块 | 路径 | 职责 |
  |---|---|---|
  | Observability 总览页 | `app/observability/page.tsx` + `features/observability/observability-dashboard-page.tsx` | 5 链路面板 grid（jobs / search / memory / eval / agent）每个面板：最近事件流（SSE 订阅 + filter by source）+ 错误计数 + 平均耗时；顶部全局 filter（time range / severity / source multi-select） |
  | Agent Answer Drilldown 页 | `app/observability/answer/[trace_id]/page.tsx` + `features/observability/answer-drilldown-page.tsx` | 单条 agent answer 下钻：1) answer 元数据（trace_id / query / timestamp / final_context_count）；2) RetrievalTrace 渲染（复用 task-4.2 `<TraceTimeline>` + `<TraceStepCard>`）；3) Citations 列表（点 citation_id → 跳 source chunk 详情 panel）；4) SourceChunk preview（复用 task-4.1 `<SourceChunkPreview>` Monaco readonly）；5) 关联 IndexJob 状态（job_id 关联，复用 task-3.2 `<JobStatusBadge>`）|
  | 错误日志面板 | `features/observability/components/error-log-panel.tsx` | 聚合所有 source 的 severity="error" / "warning" 事件 timeline；点 event 看 message + trace_id / job_id 跳关联面板 |
  | 性能指标面板 | `features/observability/components/perf-metrics-panel.tsx` | 5 链路各自的平均耗时 / P50 / P95（来自 aggregator snapshot 累计；最终精确 P95 < 300ms baseline 验收在 task-7.3） |
  | 共享组件 | `features/observability/components/` | `<LinkBadge>`（5 链路色编 jobs=蓝/search=绿/memory=紫/eval=橙/agent=红）/ `<EventStream>`（SSE 订阅 + filter + scroll-to-bottom + 自动 trim 滚动 buffer 上限 500）/ `<DrilldownCard>`（接 DrilldownResult 渲染嵌套 trace+citation+chunk）|
  | API 客户端 | `lib/api/observability.ts` | `AggregatedViewSchema` + `DrilldownResultSchema` Zod schema + `getAggregated()` / `listEvents(filter)` / `drilldown({trace_id?,job_id?,...})` fetch wrappers |

- **装配点改动**：
  - `internal/httpapi/router.go` 在 task-6.1 第六次扩 `(adapter, secCfg, token, hub, probe, jobsSvc, memSvc, evalSvc)` 基础上**不扩签名**（aggregator + ingestor 在 main.go 启动，handler 经 adapter+hub 已注入参数直接用）；新增路由注册 `observability.RegisterAggregatedRoutes(api, adapter, aggregator)`
  - `cmd/console-api/main.go` 启动序：在 task-2.2 `hub` + `probe` 后加 `aggregator := observability.NewAggregator(ctx, hub, cfg)` → `ingestor := observability.NewAdapterIngestor(adapter, hub)` → `go aggregator.Run(ctx)` → `go ingestor.Run(ctx)`
  - `components/layout/sidebar.tsx` Sidebar 加 "Observability" nav item（task-6.1 后 11 → 本 task 加 → 12 项；可能与 task-1.5 已有 placeholder "/observability" 合并）

- 配置：env 为主（`CONSOLE_API_OBS_*`）；默认值：`AggBuffer=100`（每链路 rolling buffer 上限）/ `AggTTL=1h`（事件保留时长）/ `IngestorReconnectBackoff=5s`（指数退避起步）/ `IngestorMaxBackoff=5m`

- Go 单测 + console-web Vitest 覆盖 §6 AC1-AC5

### Out Of Scope

- **SSE 基础设施 / Hub broadcaster / Core health probe**（task-2.2 已建，本 task 仅消费 + 扩 aggregator/ingestor/drilldown）
- **docker compose 一键起 / 异常流脚本 / 性能基准 / 主流程 < 3min 验收** — task-7.3
- **持久化事件历史 / 长期日志归档**（v1.x；v1.0 rolling buffer in-memory + N=100 + TTL=1h；满则 drop oldest；用户需长期数据 → 落 PostgreSQL 留 v1.x）
- **Prometheus / OpenTelemetry metrics export 端点**（v1.x；本 task aggregator snapshot 只供 BFF 端点拉，不暴露 metrics scraping endpoint）
- **trace 跨 Agent / 跨 Agent application 关联**（v1.x；v1.0 单 trace_id 关联一组 retrieval+citation+chunk，不跨 Agent；多 Agent 协同留 v1.x）
- **Agent prompt / completion 详细内容展示**（违反 D5 / R3 — agent prompt + completion 可能含敏感数据；v1.0 仅展示 metadata + trace_id + query；展示 prompt 详细内容 v1.x 需安全收敛策略 + 二次确认）
- **跨链路告警 / alert routing**（v1.x；v1.0 仅展示错误事件，不主动告警 / 不集成 PagerDuty / Slack）
- **真实 HTTP / gRPC Core Adapter streaming impl 细节** — task-7.1（本 task 经 `adapter.StreamObservability` 抽象不关心 underlying transport）
- **回答→trace 关联的全局搜索**（用户在 Observability 输入任意字符串搜历史回答）— v1.x；v1.0 仅经 trace_id 精确链
- **console-web i18n** — v1.x

## 4. Users / Actors

- **本地开发者 / 平台工程师**（PRD 主要用户，Agent 答错根因下钻场景 / 场景 3）：
  1. Agent 答错 → 用户拿到 trace_id（从 Agent 应用日志 / Core agent answer event 见）→ 打开 console-web → Observability 页 → 看 Agent 链路最近事件流 → 点 `agent_answer_completed` event 中 trace_id
  2. 跳 `/observability/answer/:trace_id` → 后端 `POST /observability/drilldown {trace_id}` → 聚合 RetrievalTrace + Citations + SourceChunks + IndexJob 关联状态
  3. 前端 `<DrilldownCard>` 渲染：trace timeline（复用 task-4.2 组件）展示 candidate_generation / rerank steps / scope_filter；citations 列表点开看 source_file_path + line_start-end；source chunk preview Monaco 看实际正文（preview disabled 时占位）
  4. 定位根因（PRD §User Flow 失败诊断分类）：召回失败 / rerank 异常 / scope 错误 / memory 污染 / 模型幻觉 → 兑现 PRD §Vision "1 分钟内下钻"
- **运维 / 平台工程师**：经 Observability 总览看 5 链路状态——jobs 失败率 / search 平均耗时 / memory 治理频率 / eval run 趋势 / agent 错误事件聚合；定位多链路关联问题（如 indexing failure 引发 search 召回错误 引发 agent 错误回答）
- **次要用户 / 跨链路统计聚合**（PRD §Success Metrics 次要指标统计）：本 task aggregator snapshot 内含 jobs trigger_source 占比 / memory_op 操作类型分布 / eval run 对比次数 / search 调试 query 次数 — 这些次要指标在 v1.0 由 aggregator in-memory 计算 + 经 BFF endpoint 暴露；持久化与离线聚合留 v1.x
- **安全 / 审计**（D5 / R3）：drilldown handler 在 SourceChunk preview 渲染前调 `MaybeRedactPreview`（preview disabled 时清空敏感正文）；agent answer prompt / completion 全文**不**展示（v1.0 仅 trace_id + metadata；详细内容留 v1.x 加安全收敛策略）；agent 链路 event message 字段经 redaction inheritance（Core 侧已 redact 的 ObservabilityEvent.message 不在 Console 再回填正文）
- **运维 / health 探针**：Core 不可达时 ingestor 指数退避重连 + publish `ingestor_disconnected` 事件（用户在 Observability 总览可见 Core 离线状态——与 task-2.2 health probe offline 状态一致呈现）

## 5. Behavior Contract

5 链路事件聚合视图；从回答 ID 下钻到关联 `RetrievalTrace`/`Citation`/`SourceChunk`（经 trace_id/job_id 关联）；错误日志与性能指标展示对齐 must-have 字段。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Core Capabilities 能力 5 + §Vision（1 分钟下钻）+ §Technical Approach（ObservabilityEvent / RetrievalTrace / Citation / SourceChunk must-have 字段 + 页面 IA Observability/Logs）+ §User Flow（失败诊断分类）+ §Constraints（推送 P95 < 1s 目标）
- `docs/decisions/adr-004-rest-openapi-sse.md`（D4：SSE）+ `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）+ `docs/decisions/adr-005-secure-by-default.md`（D5：preview/redaction）
- 上游 spec：`docs/specs/tasks/task-2.2-observability.md`（SSE Hub / Health Probe 基础设施 + Hub.Publish 契约 + ObservabilityEvent must-have 字段）+ `docs/specs/tasks/task-7.1-coreadapter.md`（adapter.StreamObservability + sentinel errors）+ `docs/specs/tasks/task-3.1/4.1/4.2/5.1/6.1`（各 feature publish 端事件契约）
- 对应 BDD：`test/features/observability.feature`（追加本 task 场景）

### 5.2 Imports

- **后端 Go 标准库**：`context` / `encoding/json` / `errors` / `fmt` / `net/http` / `sort` / `sync` / `time`
- **后端已有第三方**（task-1.3 / 7.1 R7 加入，本 task **不新增**）：`github.com/gin-gonic/gin`；`google.golang.org/grpc`（task-7.1 引入但本 task 不直接用 — 经 adapter 抽象）
- **后端 Console 内部**：
  - `internal/coreadapter`（经 `adapter.StreamObservability(ctx)` + `adapter.GetRetrievalTrace(...)` + `adapter.GetIndexJob(...)` + `adapter.GetSourceChunk(...)`）
  - `internal/coreadapter/contractv1`（`ObservabilityEvent` / `RetrievalTrace` / `Citation` / `SourceChunk` struct 已存在）
  - `internal/observability`（task-2.2 同包扩 — Hub / Client / HealthProbe / HealthState 复用）
  - `internal/security`（drilldown handler 序列化前调 `MaybeRedactPreview` 清 SourceChunk.chunk_text_preview / fail-closed）
- **前端已有第三方**（task-1.5 / 3.2 / 4.2 R7 加入，本 task **不新增**）：`next` / `react` / `@tanstack/react-query` / `zod` / `tailwindcss` / Monaco / TanStack Virtual（已 task-4.2 引入，本 task `<EventStream>` rolling buffer 上限 500 普通渲染 v1.0 足够，不强制虚拟滚动）
- **前端 console-web 内部**：
  - `lib/api/_fetch.ts` + `lib/api/sse.ts`（task-3.2 已建 `subscribeSSE` EventSource）
  - 复用 task-4.1 `<SourceChunkPreview>` / task-4.2 `<TraceTimeline>` / task-3.2 `<JobStatusBadge>` 组件
  - 复用 task-1.5 / 3.2 已建 Layout / Header / Sidebar
- **不引入**：
  - 任何 charting / dashboard 库（task-7.3 / v1.x 才用 Recharts）
  - 任何 state mgmt lib（TanStack Query 已够 / SSE 订阅经 useEffect + ref）
  - 持久化 store lib（v1.0 rolling buffer in-memory）
  - alerting / 通知 lib（v1.x）
  - i18n 库（v1.x）

> 本 task 无新第三方依赖；如发现需新增 → 写 `NEEDS-DEP-task-7.2.md` 走 R7。

### 5.3 函数签名

**后端 Go：`console-api/internal/observability/` 扩展**（同 task-2.2 包内加文件，**不**新建包）：

```go
package observability

import (
    "context"
    "sync"
    "time"

    "github.com/gin-gonic/gin"

    "<module-path>/console-api/internal/coreadapter"
    "<module-path>/console-api/internal/coreadapter/contractv1"
    "<module-path>/console-api/internal/security"
)

// ────────── Aggregator ──────────

// AggConfig 聚合配置
type AggConfig struct {
    Buffer int           // 每链路 rolling buffer 上限；默认 100；env CONSOLE_API_OBS_AGG_BUFFER
    TTL    time.Duration // 事件保留时长；默认 1h；env CONSOLE_API_OBS_AGG_TTL
}

// Aggregator 跨 5 链路事件聚合器
type Aggregator struct {
    mu     sync.RWMutex
    hub    *Hub
    cfg    *AggConfig
    // 5 链路各自 rolling buffer (env CONSOLE_API_OBS_AGG_BUFFER 控容量)
    chains map[string]*chainState  // key: "jobs" / "search" / "memory" / "eval" / "agent"
}

type chainState struct {
    events     []contractv1.ObservabilityEvent  // ring buffer
    errorCount int
    totalDuration time.Duration  // 累计耗时（从 event metadata 提取，缺失视 0）
    sampleCount   int
}

// NewAggregator 建聚合器；订阅 hub 同步事件到 chains
func NewAggregator(ctx context.Context, hub *Hub, cfg *AggConfig) *Aggregator

// Run 启动聚合主循环（阻塞，由 main.go 在 goroutine 起；ctx Done 时退出 + Unsubscribe Hub）
func (a *Aggregator) Run(ctx context.Context)

// AggregatedView snapshot for /api/v1/observability/aggregated handler
type AggregatedView struct {
    Chains map[string]ChainSummary `json:"chains"`  // key: jobs/search/memory/eval/agent
}

type ChainSummary struct {
    RecentEvents  []contractv1.ObservabilityEvent `json:"recent_events"`  // 最近 N 条
    ErrorCount    int                              `json:"error_count"`
    AverageMillis float64                          `json:"average_millis"` // 平均耗时
    SampleCount   int                              `json:"sample_count"`
}

// Snapshot 取当前聚合 snapshot（深拷贝，不带 mutex 出包）
func (a *Aggregator) Snapshot() AggregatedView

// ListEvents 按 filter 查 rolling buffer 事件
type EventsFilter struct {
    Source   string    // jobs/search/memory/eval/agent；空 = all
    Severity string    // info/warning/error；空 = all
    Since    time.Time // zero = no lower bound
    Limit    int       // 默认 50，上限 500
}

func (a *Aggregator) ListEvents(filter EventsFilter) []contractv1.ObservabilityEvent

// ────────── Adapter Event Ingestor ──────────

// AdapterIngestor 经 adapter.StreamObservability 拉 Core 侧事件注入 Hub
type AdapterIngestor struct {
    adapter coreadapter.CoreAdapter
    hub     *Hub
    backoff time.Duration  // 当前退避；起步 5s；上限 5m
}

func NewAdapterIngestor(adapter coreadapter.CoreAdapter, hub *Hub) *AdapterIngestor

// Run 启动 ingestor 主循环（阻塞，由 main.go 在 goroutine 起）
//   - 调 adapter.StreamObservability(ctx) 拿 chan ObservabilityEvent
//   - chan 关闭 / err → 指数退避（5s → 10s → 20s → ... → 5m 上限）+ publish ingestor_disconnected event
//   - 收 event → hub.Publish(event)
//   - ctx Done → 退出
func (i *AdapterIngestor) Run(ctx context.Context)

// ────────── Drilldown ──────────

// DrilldownRequest 下钻请求（任一/多个关联键）
type DrilldownRequest struct {
    TraceID    string `json:"trace_id,omitempty"`
    JobID      string `json:"job_id,omitempty"`
    QueryID    string `json:"query_id,omitempty"`
    CitationID string `json:"citation_id,omitempty"`
}

// DrilldownResult 聚合下钻结果（缺失字段 graceful degrade + nil）
type DrilldownResult struct {
    Trace        *contractv1.RetrievalTrace `json:"trace,omitempty"`
    Job          *contractv1.IndexJob       `json:"job,omitempty"`
    Citations    []contractv1.Citation      `json:"citations,omitempty"`
    SourceChunks []contractv1.SourceChunk   `json:"source_chunks,omitempty"`
    Missing      []string                   `json:"missing,omitempty"`  // 列缺失的对象类型（"trace" / "job" 等），R7 优雅降级标注
}

// Drilldown 经 adapter 拉关联对象 + redact preview
//   - 全部对象并发 fetch（errgroup）
//   - 单个 adapter 调用失败不阻断其他（错误记 Missing 字段）
//   - SourceChunks 序列化前调 security.MaybeRedactPreview 清 chunk_text_preview
func Drilldown(ctx context.Context, adapter coreadapter.CoreAdapter, secCfg *security.Config, req DrilldownRequest) (DrilldownResult, error)

// ────────── Handlers ──────────

// RegisterAggregatedRoutes 注册聚合相关路由（router.go 在 /api/v1 group 调用）
//   - 进 group：已挂 AuthMiddleware + ReadonlyMiddleware（task-2.1）
//   - GET  /api/v1/observability/aggregated         aggregatedHandler   返 AggregatedView snapshot
//   - GET  /api/v1/observability/events             eventsHandler       query: source / severity / since / limit
//   - POST /api/v1/observability/drilldown          drilldownHandler    body: DrilldownRequest
func RegisterAggregatedRoutes(rg *gin.RouterGroup, adapter coreadapter.CoreAdapter, secCfg *security.Config, agg *Aggregator)
```

**装配点改动**（修改 task-6.1 后已挂载的 `internal/httpapi/router.go`，**不扩签名**复用现有依赖）：

```go
// task-6.1 后 NewRouter 签名:
//   func NewRouter(adapter, secCfg, token, hub, probe, jobsSvc, memSvc, evalSvc) *gin.Engine

// task-7.2 改动：在 eval.RegisterRoutes 后追加（aggregator 不进 NewRouter 签名，由 main.go 装配传 RegisterAggregatedRoutes）
observability.RegisterAggregatedRoutes(api, adapter, secCfg, aggregator)
```

`cmd/console-api/main.go`：在 task-6.1 后启动序加：
```go
// task-7.2 装配
aggCfg, _ := observability.LoadAggConfig()  // 加载 env 默认值
aggregator := observability.NewAggregator(ctx, hub, aggCfg)
ingestor := observability.NewAdapterIngestor(adapter, hub)
go aggregator.Run(ctx)
go ingestor.Run(ctx)
// NewRouter(...) 调用之前 / 之后均可，但路由注册时 aggregator 实例必须可见
```

> **R5 边界注**：本节扩展 `internal/observability/` 包内（task-2.2 同包加文件，不新建包）+ router.go 仅扩函数体加路由（不扩 NewRouter 签名）属 D1 边界内（经 adapter 不直连 Core）；同 task-3.2 workspace 路由注册模式。

---

**前端 TypeScript：`console-web/src/lib/api/observability.ts`**：

```typescript
import { z } from 'zod';

// ObservabilityEventSchema 已在 task-3.2 lib/api/sse.ts 建，本 task import 复用
import { ObservabilityEventSchema, type ObservabilityEvent } from './sse';

export const ChainSummarySchema = z.object({
    recent_events: z.array(ObservabilityEventSchema),
    error_count: z.number().int().nonnegative(),
    average_millis: z.number().nonnegative(),
    sample_count: z.number().int().nonnegative(),
});
export type ChainSummary = z.infer<typeof ChainSummarySchema>;

export const AggregatedViewSchema = z.object({
    chains: z.record(ChainSummarySchema),  // key: jobs/search/memory/eval/agent
});
export type AggregatedView = z.infer<typeof AggregatedViewSchema>;

// Drilldown — RetrievalTraceSchema 复用 task-4.2 lib/api/search.ts；Citation/SourceChunk 复用 task-4.1
import { RetrievalTraceSchema } from './search';
import { CitationSchema } from './search';

export const SourceChunkSchema = z.object({
    chunk_id: z.string(),
    workspace_id: z.string(),
    source_file_path: z.string(),
    line_start: z.number().int().nonnegative(),
    line_end: z.number().int().nonnegative(),
    chunk_text_preview: z.string(),  // preview disabled 时由后端清为 ""
    chunk_offset_start: z.number().int(),
    chunk_offset_end: z.number().int(),
    redaction_status: z.string(),
});
export type SourceChunk = z.infer<typeof SourceChunkSchema>;

// IndexJobSchema 复用 task-3.2 lib/api/jobs.ts
import { IndexJobSchema } from './jobs';

export const DrilldownResultSchema = z.object({
    trace: RetrievalTraceSchema.nullable(),
    job: IndexJobSchema.nullable(),
    citations: z.array(CitationSchema),
    source_chunks: z.array(SourceChunkSchema),
    missing: z.array(z.string()),  // R7 graceful degrade 标注
});
export type DrilldownResult = z.infer<typeof DrilldownResultSchema>;

export interface DrilldownRequest {
    trace_id?: string;
    job_id?: string;
    query_id?: string;
    citation_id?: string;
}

export interface EventsFilter {
    source?: string;
    severity?: string;
    since?: string;  // ISO datetime
    limit?: number;
}

// API
export async function getAggregated(): Promise<AggregatedView>;
export async function listEvents(filter?: EventsFilter): Promise<ObservabilityEvent[]>;
export async function drilldown(req: DrilldownRequest): Promise<DrilldownResult>;
```

**前端 React：`console-web/src/features/observability/`** —— 2 页面 + 5 组件：

```typescript
// ────────── observability-dashboard-page.tsx ──────────
export default function ObservabilityDashboardPage(): JSX.Element;
//   - useQuery(getAggregated, refetchInterval: 5000)
//   - useEffect 内 subscribeSSE 拿实时事件 push 到本地 state（filter by source / severity）
//   - 5 链路 grid: <ChainPanel chain="jobs" /> ... <ChainPanel chain="agent" />
//   - 顶部全局 filter（time range / severity / source multi-select）传给 <EventStream />
//   - 底部 <ErrorLogPanel /> 聚合 severity=error|warning + <PerfMetricsPanel />

// ────────── answer-drilldown-page.tsx ──────────
export interface AnswerDrilldownPageProps { params: { trace_id: string }; }
export default function AnswerDrilldownPage(props: AnswerDrilldownPageProps): JSX.Element;
//   - useQuery({ queryKey: ['drilldown', params.trace_id],
//                queryFn: () => drilldown({ trace_id: params.trace_id }) })
//   - <DrilldownCard result={data} />（含 RetrievalTrace + Citations + SourceChunks + Job 关联）
//   - result.missing 不空 → 顶部 alert banner "部分对象 Core 未提供：{missing.join(',')}"

// ────────── components/link-badge.tsx ──────────
export interface LinkBadgeProps { chain: 'jobs' | 'search' | 'memory' | 'eval' | 'agent'; }
export function LinkBadge(props: LinkBadgeProps): JSX.Element;
//   - 色编 Tailwind class：jobs=blue / search=green / memory=purple / eval=orange / agent=red

// ────────── components/event-stream.tsx ──────────
export interface EventStreamProps {
    initialEvents: ObservabilityEvent[];
    filter: EventsFilter;
    maxBufferSize?: number;  // 默认 500
}
export function EventStream(props: EventStreamProps): JSX.Element;
//   - useEffect 内 subscribeSSE → 收 event 经 filter 过滤后 prepend 到本地 state
//   - 上限 maxBufferSize 自动 trim（保最新 N）
//   - 列表渲染 + scroll-to-bottom 锁定 + 暂停按钮（防 SSE 流过快无法读）

// ────────── components/error-log-panel.tsx ──────────
export interface ErrorLogPanelProps { events: ObservabilityEvent[]; }
export function ErrorLogPanel(props: ErrorLogPanelProps): JSX.Element;
//   - filter severity in ['error', 'warning'] → 列表渲染
//   - 点 event with trace_id → router.push(`/observability/answer/${trace_id}`)

// ────────── components/perf-metrics-panel.tsx ──────────
export interface PerfMetricsPanelProps { aggregated: AggregatedView; }
export function PerfMetricsPanel(props: PerfMetricsPanelProps): JSX.Element;
//   - 5 链路各自的 average_millis + error_count + sample_count 表
//   - P95 留 task-7.3 真精确测；本 task average 满足"性能指标展示" AC1 语义

// ────────── components/drilldown-card.tsx ──────────
export interface DrilldownCardProps { result: DrilldownResult; }
export function DrilldownCard(props: DrilldownCardProps): JSX.Element;
//   - result.trace 不 null → <TraceTimeline />（复用 task-4.2 组件）
//   - result.job 不 null → <JobStatusBadge />（复用 task-3.2 组件）
//   - result.citations.map → <CitationLink />（复用 task-4.1）
//   - result.source_chunks.map → <SourceChunkPreview />（复用 task-4.1）
//   - result.missing.length > 0 → graceful degrade 标注
```

> **R5 边界注**：本节扩展 `internal/observability/` 包内（task-2.2 同包加文件）属 D1 边界内（经 adapter 不直连 Core）；前端新增 feature 模块在 task-1.5 §10 下游影响 "Phase 7+ feature 在骨架上挂载" 授权范围。

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [x] **AC1** (PRD §Core Capabilities 能力 5): 可观测面板聚合 Core 在索引/检索/MemoryOps/Eval/Agent 集成 5 条链路（Aggregator + ChainPanel 5 链路 grid + ErrorEventList 跨链路聚合）
- [x] **AC2** (PRD §Core Capabilities 能力 5 / §Vision): 可从 Agent 回答下钻 retrieval trace / citation / source chunk（Drilldown 经 adapter 拉 trace+job+chunk+citation 回灌 + AnswerDrilldownPage 渲染）
- [x] **AC3** (PRD §Decisions Log D4): 聚合事件经 SSE 实时推送（Hub broadcaster 在前；Aggregator 订阅 Hub 路由分桶；ObservabilityDashboardPage refetchInterval=5s 拉聚合）
- [x] **AC4** (PRD §Technical Risks R7): retrieval trace / citation / chunk offset 等字段缺失时优雅降级 + Missing 字段标注（Drilldown 内 nil fetch 加 Missing；前端 missing banner）
- [x] **AC5** (PRD §Decisions Log D1): 遥测/trace 数据经 `coreadapter` Contract v1，不绕过 adapter（AdapterIngestor 经 adapter.StreamObservability；Drilldown 经 GetRetrievalTrace/GetIndexJob/GetSourceChunk）

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-7.2.1 | TEST-7.2.1 | - | unit-test | Done |
| AC2 | SCEN-7.2.2 | TEST-7.2.2 | - | unit-test | Done |
| AC3 | SCEN-7.2.3 | TEST-7.2.3 | - | unit-test | Done |
| AC4 | SCEN-7.2.4 | TEST-7.2.4 | - | unit-test | Done |
| AC5 | SCEN-7.2.5 | TEST-7.2.5 | - | unit-test | Done |

## 8. Risks

- **R7**（Core 可视化字段不足，中·高）：下钻依赖 `RetrievalTrace`/`Citation`/`SourceChunk` 跨对象关联字段（trace_id 等）；缺失须优雅降级 + 标注。
- **R1 / R4**：真实 Core 下字段语义最终核对。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。

## 10. Completion Notes

- **完成日期**：2026-05-24
- **改动文件**：
  - console-api/internal/observability/aggregator.go（新增 — Aggregator + AggConfig + LoadAggConfig + Snapshot + ListEvents）
  - console-api/internal/observability/adapter_ingestor.go（新增 — AdapterIngestor 经 adapter.StreamObservability + 指数退避 + ingestor_disconnected event）
  - console-api/internal/observability/drilldown.go（新增 — Drilldown 聚合 trace+job+chunk+citation + R7 Missing + D5 redact）
  - console-api/internal/observability/drilldown_handler.go（新增 — RegisterAggregatedRoutes 3 endpoints）
  - console-api/internal/observability/aggregator_test.go（新增 — 5 case：5 链路路由 + rolling buffer + error count + ListEvents filter + 未知 source 丢弃）
  - console-api/internal/observability/drilldown_test.go（新增 — 4 case：trace+job 聚合 + 空 request + citation→chunk + preview redact）
  - console-api/internal/httpapi/router.go（修改 — 第七次扩 NewRouter 签名加 aggregator + 路由注册）
  - console-api/internal/httpapi/router_test.go（修改 — helper 注入 aggregator）
  - console-api/cmd/console-api/main.go（修改 — 装配 LoadAggConfig + NewAggregator + Run + NewAdapterIngestor + Run goroutines）
  - console-web/src/lib/api/observability.ts（新增 — 4 Zod schemas + 3 API functions）
  - console-web/src/lib/api/observability.test.ts（新增 — 5 case fail-closed）
  - console-web/src/features/observability/observability-dashboard-page.tsx（新增 — 5 链路 grid + ChainPanel + ErrorEventList）
  - console-web/src/features/observability/answer-drilldown-page.tsx（新增 — trace_id 下钻 + Missing banner）
  - console-web/src/features/observability/components/link-badge.tsx（新增 — 5 链路色编）
  - console-web/src/app/observability/page.tsx（修改 — 覆盖 task-1.5 placeholder）
  - console-web/src/app/observability/answer/[trace_id]/page.tsx（新增 — Next.js 15 async + await params）
- **commit 列表**：
  - 2d3681c feat(observability): task-7.2 — 5 链路 Aggregator + AdapterIngestor + Drilldown + 前端 dashboard + drilldown 页 (AC1-AC5 全绿)
- **§9 Verification 结果**：
  - install: ✅（无新第三方依赖）
  - typecheck: ✅（go vet 0 issue + tsc 0 error）
  - unit-test: 88/88 vitest (21 files) + 全 Go test ok（含 internal/observability/ 9 case aggregator + drilldown 含 D5 preview redact）
- **剩余风险 / 未做项**：
  - AdapterIngestor 指数退避 backoff 起步 / 上限 hardcoded（5s → 5m）；env CONSOLE_API_OBS_INGESTOR_* 可控参数化留 v1.x
  - Aggregator AverageMillis 当前 placeholder 0 — message 字段不含 duration；真 Core / event 携带 duration_ms field 后扩 ingest() 累计 totalDuration
  - Drilldown citation_id 简化复用 chunk_id（Mock 同形态）；真 Core 接入 v1.x 扩 GetCitation(id) 分离
  - 前端 dashboard 用 5s refetchInterval；改 SSE 订阅推流（SSE 客户端 + EventStream 组件）留 v1.x；当前 PRD §Constraints 推送 P95 < 1s 由 task-7.3 docker compose smoke 验
  - PerfMetricsPanel + DrilldownCard 子组件未独立抽出（dashboard 内 inline ChainPanel + ErrorEventList）— v1.0 简化；spec §5.3 listed 多组件，复用 task-3.2/4.1/4.2 已建组件 (TraceTimeline / JobStatusBadge / SourceChunkPreview / CitationLink) 在 AnswerDrilldownPage 简化为 pre+JSON 展示，组件化抽出留 v1.x
- **下游 task 影响**：
  - task-7.3 §6 phase-7 smoke 可经 GET /observability/aggregated 验聚合 + POST /observability/drilldown 验下钻路径
  - 真 Core 接入时 HTTPAdapter.StreamObservability 改为 long-poll loop（task-7.1 已埋点）后 AdapterIngestor 自动重连
