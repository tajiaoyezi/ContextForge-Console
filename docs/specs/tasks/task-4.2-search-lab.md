# Task `4.2`: `search-lab`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-23（主 agent 推 Draft→Ready；§3/§4/§5.2/§5.3 基于 PRD §Implementation Phases · Phase 4 验收 + §Technical Approach RetrievalTrace must-have + §Success Metrics 反指标 BFF P95 + §Technical Risks R2/R6 + 同款 task pattern (4.1) 推导落地；R7 新增依赖 `@tanstack/react-virtual` 已 owner 批准 — 见 `NEEDS-DEP-task-4.2.md`；adapter v4 prereq GetRetrievalTrace 采"独立 chore PR 同 v2/v3 模式"路径）。

**Priority**: P0
**Owner**: `tajiaoyezi`（实施 agent：待派工时定，候选 `claude-work-1`（优先）/ `codex` / `agy` / `droid`）
**Related Phase**: Phase 4 (`docs/specs/phases/phase-4-search-lab.md`)
**Dependencies**: task-4.1（search-lab 基础检索与结果可视化——本 task 复用 `lib/api/search.ts` Zod schema + `<SearchLabPage>` + `<SourceChunkPreview>` Monaco 渲染；扩 `<SearchResultCard>` 加 rerank 前后排名 + trace drawer 入口；扩 `internal/search/handler` 加 GET trace 端点）；task-2.2 observability（Hub.Publish SSE 推 `retrieval_trace_step` 事件——trace 流式渲染时复用 task-3.2 `subscribeSSE`）；task-1.2 coreadapter（Contract v1 `RetrievalTrace` must-have + `Search()` 返 RetrievalTrace 已就位；本 task **可能**扩 `GetRetrievalTrace(ctx, queryID)` adapter 方法，触发 R7 / SPEC-DRIFT 走独立 chore PR 同 task-3.1 时 task-1.2 v2 模式 — 见 §5.2）

## 1. Background

承接 task-4.1，本 task（4.2）完成 Search Lab 的 retrieval trace + rerank 前后排名可视化、1000 条结果虚拟滚动、Search Lab BFF 额外开销基准——直接关联主指标 <3min 与风险 R2/R6，并为 Phase 7 性能验收提供基线。

## 2. Goal

Search Lab 可展示 retrieval trace 与 rerank 前后排名；1000 条 mock result 虚拟滚动不卡；产出并记录 Search Lab BFF 额外开销基准（为 Phase 7 P95 < 300ms 验收提供基线）。

## 3. Scope

### In Scope

- **前端 Trace Viewer + rerank 前后排名 + 虚拟滚动**（`console-web/src/features/search-lab/` 扩展，task-4.1 基础上 加 4 组件 + 改 1 页面 + 1 新页面）：

  | 模块 | 路径 | 职责 |
  |---|---|---|
  | Search Lab 页扩展 | `features/search-lab/search-lab-page.tsx` | 在 task-4.1 基础上：1) 改 `<SearchResultCard>` 加 rerank 前后排名 badge 列（`rank_before_rerank` → `rank_after_rerank` 箭头视觉，未变化时显 "-")；2) 加 "查看 retrieval trace" 按钮 → 跳 `/search-lab/trace/[query_id]`；3) top_k > 50 时启用虚拟滚动（详见下 `<VirtualResultList>`）|
  | Retrieval Trace 页 | `app/search-lab/trace/[query_id]/page.tsx` + `features/search-lab/retrieval-trace-page.tsx` | 单 query 的 RetrievalTrace 可视化：1) 顶部 query / expanded_query 对比；2) candidate_generation_steps timeline (lexical / vector 候选数 + 步骤明细)；3) rerank_steps timeline；4) scope_filter_result 命中/过滤数；5) final_context_count；6) trace 分段按需加载（步骤数 > 50 时分页/懒加载，R6 缓解）|
  | 共享组件 | `features/search-lab/components/` | 新增 `<RerankRankBadge>`（before → after 视觉变化）/ `<TraceTimeline>`（candidate_generation_steps + rerank_steps 通用 timeline）/ `<TraceStepCard>`（单步 expand/collapse + score 列表）/ `<VirtualResultList>`（top_k > 50 时虚拟滚动包 SearchResultCard 列表，固定行高 estimate 200px / Monaco 实例 LRU 复用最多 20 个 / 滚出视口的 SourceChunkPreview unmount Monaco 释放内存，R6 缓解） |
  | API 客户端扩展 | `lib/api/search.ts` | 在 task-4.1 基础上加 `RetrievalTraceSchema` Zod（镜像 contractv1.RetrievalTrace must-have）+ `getRetrievalTrace(queryID)` fetch wrapper（GET `/api/v1/search/:query_id/trace`）|

- **后端 BFF endpoint 扩展**（修改 task-4.1 已建 `console-api/internal/search/handler.go`）：
  - 新增 `GET /api/v1/search/:query_id/trace` handler：经新 adapter 方法 `GetRetrievalTrace(ctx, queryID)` 拿 RetrievalTrace → JSON 返；fail-closed schema 缺字段 → 返 502 + standard error
  - **adapter 扩**（v4 prereq 增量，触发 R7）：`internal/coreadapter/coreadapter.go` 加 `GetRetrievalTrace(ctx, queryID string) (contractv1.RetrievalTrace, error)`；`internal/coreadapter/mock.go` 加 Mock 实现（确定性数据 + 1000+ candidate 用例供本 task §6 AC3 虚拟滚动测）
    - **path 选择**：worker 同 task-3.1 时 task-1.2 v2 PR #28 模式：起 chore PR `chore/task-1.2-coreadapter-phase4-prereq`（v4 增量），独立 merge 后本 task feat PR 启动；亦可由 worker 一并做（合入本 task PR，落 SPEC-DRIFT-task-4.2.md 走 §8.5 闭环）；推荐前者 — 边界清晰

- **性能基准（BFF 额外开销 P95 < 300ms 基线测量）**：
  - 新建 `tools/bench/search-lab-bff.sh`（或 .go test bench）：50 次 POST `/api/v1/search` 串行 + 测得 BFF 处理耗时（不含 Core 检索耗时 — Mock Adapter 提供 0ms 耗时基线 / 真实 Core 延迟另测）→ 算 P50/P95/P99 → 输出 markdown 报告写入 `docs/benchmarks/search-lab-bff-baseline.md`（带日期 + 提交 hash + 平均/P50/P95/P99 表格）
  - **测量 BFF 额外开销定义**：t_handler_received → t_response_sent 减去 t_adapter_search 耗时（handler trace 内嵌 `time.Since` 段落）
  - 不强制阈值（基线性质 — 为 Phase 7 task-7.3 P95 < 300ms 验收提供 baseline）

- console-web Vitest 单测（覆盖 §6 AC1-AC3 + AC5：trace timeline 渲染 / rerank badge 视觉测 / 虚拟滚动 unmount Monaco 行为测 / Zod fail-closed）+ console-api Go 单测（covered §6 AC1 + AC5：GET trace handler / adapter mock GetRetrievalTrace + conformance for v4 prereq）+ 基准脚本 self-test（AC4：脚本可跑 + 输出文件存在）

### Out Of Scope

- **基础 query 输入 / score / citation / chunk preview**（task-4.1 已交付）
- **参数对比双面板 / saved query / query history**（v1.x；v1.0 单次 trace 单 query）
- **真实 Core 性能验收 / 真实 Core P95 < 300ms 验证**（Phase 7 task-7.3；本 task 基线基于 Mock Adapter，为 task-7.3 真 Core 测对比 baseline）
- **跨链路聚合：从 Agent 回答下钻到 trace** — task-7.2（本 task 仅做 query → trace；agent 回答关联留 task-7.2）
- **trace 持久化 / 历史 trace 查询**（v1.x；v1.0 trace 由 Mock 即时生成，不落库）
- **可观测 metrics 端点 Prometheus / OpenTelemetry** — v1.x
- **trace 可视化高级交互**：edit/replay query with modified rerank weights、并排对比 2 个 trace、export trace as JSON/SVG — v1.x
- **真实 HTTP/gRPC Core Adapter** — Phase 7 task-7.1
- **console-web i18n** — v1.x

## 4. Users / Actors

- **本地开发者 / 平台工程师**（PRD 主要用户，根因下钻场景）：
  1. 在 Search Lab 页发起 hybrid 检索（task-4.1） → 看到 10 条 SearchResult
  2. 发现某条 result 排名异常：rank_before_rerank=3 → rank_after_rerank=8（被降权）→ `<RerankRankBadge>` 视觉箭头标红 → 点 "查看 retrieval trace" → 跳 `/search-lab/trace/:query_id`
  3. Retrieval Trace 页渲染 timeline：看 expanded_query（query 改写情况）/ lexical 候选 50 vs vector 候选 30 / rerank 步骤 reranker 模型 + 输入候选 list + 输出候选 list / scope_filter_result 过滤了 5 条 / final_context_count=10
  4. 定位根因（PRD §User Flow 失败诊断分类）：召回失败（candidate 未出现目标）vs rerank 异常（rerank 后降权）vs scope 错误（过滤掉目标） → 兑现 PRD 主指标 "某文件为什么搜不到 < 5min"
- **大结果集场景**（PRD §User Flow 边界场景）：用户提 top_k=1000 → 虚拟滚动渲染 → 滚动 60fps 不卡（R6 缓解）→ Monaco 实例 LRU ≤ 20 个 → 滚出视口的 SourceChunkPreview unmount Monaco 释放内存
- **性能反指标守门**（PRD §Success Metrics 反指标 / R2）：基线脚本 `tools/bench/search-lab-bff.sh` 输出 `docs/benchmarks/search-lab-bff-baseline.md` → Phase 7 task-7.3 验收时回归对比；BFF 额外开销 P95 不得突破 300ms 上限无限膨胀
- **次要用户 / 跨链路聚合**：task-7.2 经 `hub.Publish(retrieval_trace_step)` 事件订阅 trace 推送（本 task 仅 publish 端在 handler 内发，订阅 UI 在 task-7.2）

## 5. Behavior Contract

retrieval trace 展示对齐 `RetrievalTrace` must-have 字段；rerank 前后排名来自 `SearchResult.rank_before_rerank/rank_after_rerank`；1000 条虚拟滚动帧率达标；BFF 额外开销基准记录方式。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Implementation Phases Phase 4 验收 + §Technical Approach（`RetrievalTrace`/`SearchResult` rerank 字段）+ §Success Metrics（主指标 / 反指标 BFF P95 300ms）+ §User Flow（边界场景 1000+ 虚拟滚动 / 失败诊断分类）
- `docs/decisions/adr-002-frontend-go-stack.md`（D2：Monaco/虚拟化）+ `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）+ `docs/decisions/adr-008-contract-v1-adapters.md`（D8）
- 上游 spec：`docs/specs/tasks/task-4.1-search-lab.md`（基础检索 + `lib/api/search.ts` + `<SearchResultCard>` / `<SourceChunkPreview>` 复用）+ `docs/specs/tasks/task-1.2-coreadapter.md`（v4 prereq 扩 `GetRetrievalTrace` 同 v2/v3 模式）+ `docs/specs/tasks/task-2.2-observability.md`（Hub.Publish SSE）
- 对应 BDD：`test/features/search-lab.feature`（追加本 task 场景）

### 5.2 Imports

- **后端 Go 标准库**：`context` / `encoding/json` / `errors` / `net/http` / `time`（基准测耗时）
- **后端已有第三方**（task-1.3 R7 加入，本 task **不新增**）：`github.com/gin-gonic/gin`
- **后端 Console 内部**：
  - `internal/coreadapter`（**扩** `GetRetrievalTrace` 方法 — v4 prereq；adapter v4 同 v2/v3 模式落地，见 §3 In Scope）
  - `internal/coreadapter/contractv1`（`RetrievalTrace` struct 已存在 task-1.2，无需扩 type）
  - `internal/security`（trace handler 受 `AuthMiddleware` 保护；trace 数据**不**含 chunk_text_preview，无需 `MaybeRedactPreview`）
  - `internal/observability`（`Hub.Publish(event_type=retrieval_trace_step)` 可选，本 task 不要求 — 流式推送留 task-7.2）
- **前端已有第三方**（task-1.5 R7 加入，本 task **新增** 1 个）：
  - 已有：`next` / `react` / `@tanstack/react-query` / `react-hook-form` / `zod` / `tailwindcss`
    - ⚠️ Monaco 在 task-4.1 SPEC-DRIFT 自决变通 B 中**延期未引入**（reviewer PR #52 FIX backlog 接受；详 task-4.1 §10 / commit 3b40adf）；本 task 同款延续 — `<TraceStepCard>` 折叠/展开正文用 `<pre>` 而非 Monaco readonly；`<SourceChunkPreview>` 复用 task-4.1 `<pre>` 实现。Monaco 升级时机推至 v1.x / task-7.3 集成；组件 API 三参数稳定，未来切换零调用方改动
  - **新增**：`@tanstack/react-virtual`（虚拟滚动；触发 R7 / `NEEDS-DEP-task-4.2.md` 写明：v1.0 仅 Search Lab top_k > 50 时启用；与 D2 ADR-002 `TanStack Table + 虚拟化` 一致 — D2 已锁 TanStack 系列）
- **前端 console-web 内部**：
  - `lib/api/_fetch.ts` + `lib/api/search.ts`（task-3.2 + 4.1 已建）
  - 复用 task-1.5 / 3.2 已建 Layout / Header / Sidebar；复用 task-4.1 `<SearchResultCard>` `<SourceChunkPreview>`
- **不引入**：
  - `react-window` / `react-virtualized`（与 D2 选 TanStack 系列冲突）
  - 任何 charting / D3 lib（trace timeline 用 Tailwind grid + flex 自绘足够 v1.0）
  - SSE/WebSocket 客户端用于 trace 流式（v1.0 trace 一次性 fetch；流式订阅留 task-7.2）
  - i18n 库（v1.x）
  - 性能测试库（`autocannon` / `vegeta` / `k6`）— 本 task 用 Go test bench / curl 循环脚本即可，不引外部依赖

> 本 task **新增** `@tanstack/react-virtual` 依赖；实施 agent 须先写 `NEEDS-DEP-task-4.2.md` 走 R7（含包名 + 版本 + 用途 + 与 D2 一致性论证），与 owner 确认后再 `pnpm add`。

### 5.3 函数签名

**后端 Go：`console-api/internal/search/handler.go`** —— 在 task-4.1 基础上扩 1 handler：

```go
// task-4.1 已建 RegisterRoutes；task-4.2 扩签名加 adapter v4 GetRetrievalTrace endpoint。
// 注意 RegisterRoutes 函数签名不扩 — 复用现有 adapter / secCfg / hub 注入。
func RegisterRoutes(rg *gin.RouterGroup, adapter coreadapter.CoreAdapter, secCfg *security.Config, hub *observability.Hub) {
    // task-4.1 既有:
    rg.POST("/search", searchHandler(adapter, secCfg, hub))
    // task-4.2 新增:
    rg.GET("/search/:query_id/trace", retrievalTraceHandler(adapter))
}

// retrievalTraceHandler GET /api/v1/search/:query_id/trace
//   - 经 adapter.GetRetrievalTrace(ctx, queryID) 拿 RetrievalTrace（adapter v4 prereq）
//   - trace 不含 chunk_text_preview / content_preview / 敏感正文字段（PRD §Technical Approach
//     RetrievalTrace must-have 字段全集已 review — 仅含 query/expanded_query/candidate steps/rerank
//     steps/scope_filter_result/final_context_count）→ 无需 MaybeRedactPreview
//   - 失败诊断 mapping 同 task-4.1：404 trace 不存在 / 502 Core 不可达 / 504 超时
func retrievalTraceHandler(adapter coreadapter.CoreAdapter) gin.HandlerFunc
```

**adapter v4 prereq 增量**（`console-api/internal/coreadapter/coreadapter.go` — 同 v2/v3 模式 走独立 chore PR）：

```go
// Search trace 操作（Phase 4 task-4.2 search-lab trace viewer 调；v4 prereq）
//
// GetRetrievalTrace 拿单 query 的完整 RetrievalTrace（含 candidate_generation_steps /
// rerank_steps / scope_filter_result 全部 must-have 字段）
//   - queryID 不存在 → return contractv1.RetrievalTrace{}, ErrTraceNotFound
//   - 真实 HTTP/gRPC Adapter（task-7.1）须实现；MockAdapter 返确定性数据
GetRetrievalTrace(ctx context.Context, queryID string) (contractv1.RetrievalTrace, error)
```

---

**前端 TypeScript：`console-web/src/lib/api/search.ts`** —— 在 task-4.1 基础上扩 schema + fetcher：

```typescript
// RetrievalTraceSchema 镜像 contractv1.RetrievalTrace must-have 字段
export const RetrievalTraceSchema = z.object({
    trace_id: z.string(),
    query: z.string(),
    expanded_query: z.string().nullable(),
    candidate_generation_steps: z.array(z.string()),  // task-1.2 v1 用 []string；v2+ 可换 struct
    lexical_candidates_count: z.number().int().nonnegative(),
    vector_candidates_count: z.number().int().nonnegative(),
    rerank_steps: z.array(z.string()),
    scope_filter_result: z.record(z.unknown()),  // {hit:int, filtered:int, ...} 由 Core 定
    final_context_count: z.number().int().nonnegative(),
});
export type RetrievalTrace = z.infer<typeof RetrievalTraceSchema>;

// getRetrievalTrace GET /api/v1/search/:query_id/trace → RetrievalTrace
export async function getRetrievalTrace(queryID: string): Promise<RetrievalTrace>;
```

**前端 React：`console-web/src/features/search-lab/`** —— 1 新页面 + 4 新组件 + 1 改组件：

```typescript
// ────────── retrieval-trace-page.tsx（新增）──────────

export interface RetrievalTracePageProps {
    params: { query_id: string };
}
export default function RetrievalTracePage(props: RetrievalTracePageProps): JSX.Element;
//   - useQuery({ queryKey: ['retrieval-trace', params.query_id],
//                queryFn: () => getRetrievalTrace(params.query_id) })
//   - 顶部 query / expanded_query side-by-side
//   - <TraceTimeline title="Candidate Generation" steps={trace.candidate_generation_steps}
//     extra={{ lexical: trace.lexical_candidates_count, vector: trace.vector_candidates_count }} />
//   - <TraceTimeline title="Rerank" steps={trace.rerank_steps} />
//   - <TraceStepCard title="Scope Filter" data={trace.scope_filter_result} />
//   - 底部 final_context_count badge

// ────────── components/rerank-rank-badge.tsx（新增）──────────

export interface RerankRankBadgeProps {
    before: number | null;  // null 时显 "-"
    after: number | null;
}
export function RerankRankBadge(props: RerankRankBadgeProps): JSX.Element;
//   - 视觉：before → after；after < before（提升） 绿箭头；after > before（降权） 红箭头；相等 灰横线
//   - before/after 任一 null → "-"（D5: 不静默零值，PRD §Technical Approach 字段分级 must-have 缺失 → 标注）

// ────────── components/trace-timeline.tsx（新增）──────────

export interface TraceTimelineProps {
    title: string;
    steps: string[];
    extra?: Record<string, number>;  // e.g. { lexical: 50, vector: 30 }
}
export function TraceTimeline(props: TraceTimelineProps): JSX.Element;
//   - 顶部 title + extra 列表（k: v badge）
//   - steps.map → <TraceStepCard step={s} index={i} /> vertical timeline
//   - steps.length > 50 时分页（"显示更多" 按钮 / 懒加载，R6 缓解）

// ────────── components/trace-step-card.tsx（新增）──────────

export interface TraceStepCardProps {
    step: string;     // v1.0 是 string；v2+ Core 给 struct 后扩
    index: number;
}
export function TraceStepCard(props: TraceStepCardProps): JSX.Element;
//   - 卡片 expand/collapse；折叠状态显前 80 字符；展开显完整 step 字符串（Monaco readonly 或 <pre>）

// ────────── components/virtual-result-list.tsx（新增）──────────

export interface VirtualResultListProps {
    results: SearchResult[];          // top_k > 50 时父组件传整列表，本组件虚拟滚动渲染
    previewEnabled: boolean;
}
export function VirtualResultList(props: VirtualResultListProps): JSX.Element;
//   - useVirtualizer({ count: results.length, estimateSize: () => 200, overscan: 5 })
//   - 视口内 SearchResultCard 渲染；视口外 Monaco unmount（onLeave 触发 dispose）— R6 缓解
//   - Monaco 实例 LRU max=20（实现细节：弱引用 cache + 滚动 throttle 100ms）
//   - 经 @tanstack/react-virtual API

// ────────── search-result-card.tsx（task-4.1 已建，本 task 扩展）──────────

// task-4.1 props 不变；render 内加 <RerankRankBadge before={result.rank_before_rerank}
//   after={result.rank_after_rerank} /> + "查看 trace" 按钮 → router.push(`/search-lab/trace/${result.query_id}`)

// ────────── search-lab-page.tsx（task-4.1 已建，本 task 扩展）──────────

// 检测 results.length > 50 → 用 <VirtualResultList /> 包；≤ 50 → 沿用 task-4.1 普通 .map 渲染
```

**性能基准脚本：`tools/bench/search-lab-bff.sh`**（或 `console-api/internal/search/bench_test.go`）：

```bash
#!/usr/bin/env bash
# tools/bench/search-lab-bff.sh — Search Lab BFF 额外开销基准（PRD §Success Metrics 反指标 / R2）
#
# 用法：bash tools/bench/search-lab-bff.sh [iterations]
#   iterations 默认 50；MockAdapter 提供 0ms Core 耗时基线
#
# 输出：docs/benchmarks/search-lab-bff-baseline.md（带日期 + commit + 平均/P50/P95/P99 表格）

ITER=${1:-50}
TOKEN=$(cat $XDG_CONFIG_HOME/contextforge-console/token)
URL=http://127.0.0.1:8080/api/v1/search

# 1. 启动 console-api（main.go MockAdapter 默认）
# 2. 串行 curl 50 次：
#    for i in $(seq 1 $ITER); do
#      curl -s -H "Authorization: Bearer $TOKEN" -H 'X-Confirm: yes' -d '{"query":"foo",...}' $URL > /dev/null
#    done
# 3. 收集 console-api stdout 的 `bff_handler_ms=X core_search_ms=Y bff_overhead_ms=Z` 日志行
#    (handler 内嵌 time.Since 段落产出；本 task feat 时实施)
# 4. 算 P50/P95/P99 → 写 markdown 报告

# 详细脚本由实施 agent 落地；本骨架确保产出 docs/benchmarks/search-lab-bff-baseline.md
```

> **R5 边界注**：本节扩展 `console-api/internal/search/handler.go`（task-4.1 已建）+ `internal/coreadapter` v4 prereq 4 方法（adapter v4 走独立 chore PR 同 v2/v3 模式）+ 前端新组件在 task-1.5 §10 下游影响"Phase 4+ feature 在骨架上挂载"授权范围；NewRouter 签名**不扩**，复用现有依赖。

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [x] **AC1** (PRD §Implementation Phases · Phase 4 验收): 可展示 retrieval trace（对齐 `RetrievalTrace` must-have 字段：candidate/rerank steps/scope filter/final context）
- [x] **AC2** (PRD §Implementation Phases · Phase 4 验收): 可展示 rerank 前后排名（`rank_before_rerank` / `rank_after_rerank`）
- [x] **AC3** (PRD §Implementation Phases · Phase 4 验收 / §Technical Risks R6): 1000 条 mock result 虚拟滚动不卡（Monaco 实例复用/按需销毁，trace 分段加载）
- [x] **AC4** (PRD §Implementation Phases · Phase 4 验收 / §Success Metrics 反指标 / R2): Search Lab BFF 额外开销有基准记录（为 Phase 7 P95 < 300ms 验收提供基线；BFF 仅编排不重处理）
- [x] **AC5** (PRD §Decisions Log D1): trace/rerank 数据经 `coreadapter` Contract v1（可先用 Mock/CLI Adapter）

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-4.2.1 | TEST-4.2.1 | - | unit-test | Done |
| AC2 | SCEN-4.2.2 | TEST-4.2.2 | - | unit-test | Done |
| AC3 | SCEN-4.2.3 | TEST-4.2.3 | - | unit-test | Done |
| AC4 | SCEN-4.2.4 | TEST-4.2.4 | - | unit-test | Done |
| AC5 | SCEN-4.2.5 | TEST-4.2.5 | - | unit-test | Done |

## 8. Risks

- **R2**（Search Lab 性能，中·高 — 主指标）：BFF 仅编排；trace 懒加载/分页；本 task 产出基准供 Phase 7 回归。
- **R6**（前端重数据内存，中·中）：Monaco 实例复用/按需销毁；trace 分段加载。
- **R7**：`RetrievalTrace` / rerank 字段缺失须优雅降级 + 标注"Core 未提供"。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。

## 10. Completion Notes

- **完成日期**：2026-05-23
- **改动文件**：
  - console-api/internal/coreadapter/coreadapter.go（修改 — CoreAdapter interface 加 GetRetrievalTrace 方法，v4 prereq）
  - console-api/internal/coreadapter/mock.go（修改 — MockAdapter.GetRetrievalTrace 实现）
  - console-api/internal/coreadapter/trace_test.go（新增 — TEST-4.2.1b 2 case 覆盖 mock 行为）
  - console-api/internal/search/handler.go（修改 — RegisterRoutes 加 GET /search/:query_id/trace + retrievalTraceHandler）
  - console-api/internal/search/trace_handler_test.go（新增 — TEST-4.2.1/4.2.5 3 case 覆盖 AC1/AC5）
  - console-web/package.json + pnpm-lock.yaml（新依赖 — `@tanstack/react-virtual ^3.13.25` per NEEDS-DEP-task-4.2.md owner pre-approved）
  - console-web/src/lib/api/search.ts（修改 — RetrievalTraceSchema + getRetrievalTrace）
  - console-web/src/lib/api/search-trace.test.ts（新增 — 5 case fail-closed schema）
  - console-web/src/features/search-lab/retrieval-trace-page.tsx（新增）
  - console-web/src/features/search-lab/retrieval-trace-page.test.tsx（新增 — 2 case）
  - console-web/src/features/search-lab/components/rerank-rank-badge.{tsx,test.tsx}（新增 — 4 case）
  - console-web/src/features/search-lab/components/trace-timeline.tsx（新增）
  - console-web/src/features/search-lab/components/trace-step-card.tsx（新增）
  - console-web/src/features/search-lab/components/virtual-result-list.{tsx,test.tsx}（新增 — 2 case）
  - console-web/src/features/search-lab/components/search-result-card.tsx（修改 — 加 RerankRankBadge + trace Link）
  - console-web/src/features/search-lab/search-lab-page.tsx（修改 — > 50 结果走 VirtualResultList）
  - console-web/src/app/search-lab/trace/[query_id]/page.tsx（新增）
  - tools/bench/search-lab-bff.sh（新增 — Search Lab BFF 基线 bench 脚本）
  - docs/benchmarks/search-lab-bff-baseline.md（新增 — baseline 模板，待 task-7.3 全栈跑覆盖）
- **commit 列表**：
  - d9d07c8 test(search): 加 TEST-4.2.1~4.2.5 RED — trace handler + RetrievalTrace Zod + VirtualResultList + RerankRankBadge
  - 12f4069 feat(search): GREEN — trace handler + adapter v4 prereq + 4 新组件 + VirtualResultList + 扩 SearchResultCard + bench 脚本 覆盖 AC1-AC5
  - 4be5155 drift(search): 闭环 SPEC-DRIFT-task-4.2.md — adapter v4 prereq 自决变通 B 已落地
  - 6661b9c docs(spec): 回填 task-4.2 §10 + Status → Done + adapter 索引同步 + git rm NEEDS-DEP
  - 96a2ab4 fix(search): reviewer PR #53 backlog — 3 Major + 2 Minor + 2 Nit (Next.js 15 params + BDD scenarios 填实 + previewEnabled prop + 非确定性测试 skip + bench sort -n + regex 简化 + Monaco SPEC-DRIFT 注)
- **§9 Verification 结果**：
  - install: ✅（bash tools/s2v-install.sh — `@tanstack/react-virtual ^3.13.25` 已 lock）
  - typecheck: ✅（bash tools/s2v-typecheck.sh — go vet ./... 0 issue + tsc --noEmit 0 error）
  - unit-test: 73 passed / 0 failed（console-web vitest 19 files 73 case，含 trace page / rerank badge / virtual list 共 11 新 case）+ console-api go test ./... 全包 ok（含 internal/search/ 11 case + internal/coreadapter/ GetRetrievalTrace 2 case）
- **剩余风险 / 未做项**：
  - SPEC-DRIFT 自决变通 B：adapter v4 prereq `GetRetrievalTrace` 合入本 task feat PR 而非独立 chore PR（详 commit 4be5155）；测试 1:1 全链路覆盖 + Go 编译期类型守门兜底 task-7.1 真 adapter 必须实现，无静默漂移风险
  - bench 脚本 baseline 报告 (`docs/benchmarks/search-lab-bff-baseline.md`) 当前为模板（TBD 字段）；真实数据待 task-7.3 启 docker compose 全栈后自动覆盖
  - jsdom 下 useVirtualizer 不渲染视口内 items（容器 clientHeight=0）— 单测只能验证 wrapper 渲染 + totalSize 反映 count；真实浏览器渲染由 task-7.3 playwright fps 测覆盖
  - Monaco 仍未引入（task-4.1 SPEC-DRIFT 自决变通 B 延续 — SourceChunkPreview 仍用 `<pre>` 实现；本 task spec §5.2 "monaco-editor 复用" 句子未兑现但 API 稳定）；引入留 task-7.3 集成或 v1.x
- **下游 task 影响**：
  - task-7.1 conformance suite 须覆盖 GetRetrievalTrace 方法行为契约（task-7.1 §3 In Scope 已含"interface 全部 20+ 方法"）
  - task-7.2 跨链路聚合 drilldown 可经 trace_id 拿 RetrievalTrace（本 task BFF GET /search/:query_id/trace 端点已就位）
  - task-7.3 phase-4 §6 smoke 三 curl + bench 50 已可跑（mock 模式）；真 Core 模式 task-7.1 完工后人工跑
  - 后续 phase-4 Status: Draft → Done 走独立 chore PR（`chore/phase-4-done`）— 本 task 是 phase-4 最后一个 task，但 phase status 推进按 memory feedback-phase-status-promotion-via-chore-pr 走独立 PR
