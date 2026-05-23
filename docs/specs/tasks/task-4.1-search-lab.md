# Task `4.1`: `search-lab`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-23（主 agent 推 Draft→Ready；§3/§4/§5.2/§5.3 基于 PRD §Implementation Phases · Phase 4 验收 + §User Flow 主流程 + §Technical Approach SearchRequest/SearchResult/Citation must-have 字段 + 同款 task pattern (3.2 workspace) 推导落地）。

**Priority**: P0
**Owner**: `tajiaoyezi`（实施 agent：待派工时定，候选 `claude-work-1`（优先）/ `codex` / `agy` / `droid`）
**Related Phase**: Phase 4 (`docs/specs/phases/phase-4-search-lab.md`)
**Dependencies**: Phase 2（task-2.1 security——`/api/v1/search` 受 Auth/Readonly/Preview middleware 保护；`SearchResult.chunk_text_preview` 经 `MaybeRedactPreview` 清空 / fail-closed；task-2.2 observability——search 完成事件 `Hub.Publish` SSE 推送 `search_completed`）；task-1.5（console-web Next.js / pnpm / TanStack Query / RHF+Zod / Tailwind 装配）；task-3.2（复用 `_fetch.ts` apiFetch wrapper + Zod fail-closed pattern + RHF 表单 pattern）；task-1.2 coreadapter（Contract v1 `SearchRequest` / `SearchResult` / `Citation` must-have + `Search(ctx, req)` 方法已就位）

## 1. Background

Search Lab 是 v1.0 核心 happy path，直接兑现主指标"单 query 召回排查 < 3min"。本 task（4.1）负责检索输入与基础结果可视化：query 输入、vector/keyword/hybrid 参数、top-k/score/source file/source chunk preview/citation。trace/rerank/虚拟滚动/基准在 task-4.2。

## 2. Goal

`console-web/features/search-lab` 可输入 query、选 vector/keyword/hybrid 参数，经 `console-api` + `coreadapter` Contract v1（可先用 Mock/CLI Adapter）返回 top-k，并可视化 score / source file / source chunk preview / citation。

## 3. Scope

### In Scope

- `console-web/src/features/search-lab/` 新建 feature 模块，含 1 页面 + 共享组件 + API 客户端：

  | 模块 | 路径 | 职责 |
  |---|---|---|
  | Search Lab 页 | `app/search-lab/page.tsx` + `features/search-lab/search-lab-page.tsx` | 顶部 query 输入框（textarea，多行支持） + 参数面板（retrieval_method enum vector/keyword/hybrid + top_k number default 10 上限 50 + workspace_id 必填 + agent_scope 可选）+ "搜索"按钮（loading 态防重复 + RHF + Zod 校验）+ 结果列表区（map SearchResult，按 score 降序）+ 单条结果卡片（score badge + source_file_path 高亮 + chunk_text_preview Monaco 只读 + line_start/line_end 锚点 + citation 链 + 失败诊断 "Preview 已禁用"占位）|
  | 共享组件 | `features/search-lab/components/` | `<SearchQueryInput>`（RHF 表单 query + retrieval_method radio + top_k slider）/ `<SearchResultCard>`（单条 SearchResult 渲染）/ `<ScoreBadge>`（score 数值 + 视觉强度）/ `<SourceChunkPreview>`（chunk_text_preview Monaco diff-light readonly，preview disabled 时显 "Preview 已禁用，开启见 Settings"占位）/ `<CitationLink>`（citation_id → source_file_path:line_start-line_end 链） |
  | API 客户端 | `lib/api/search.ts` | `SearchRequestSchema` + `SearchResultSchema` + `CitationSchema` Zod schema（镜像 `contractv1.SearchRequest/SearchResult/Citation` must-have 字段，fail-closed schema 不匹配 → throw）+ `searchQuery(req)` fetch wrapper（POST `/api/v1/search`，复用 task-3.2 `_fetch.ts` apiFetch + Bearer token + JSON 序列化）|

- **BFF endpoint**（本 task 同期补，**task-4.1 内补齐**避免前后端拆 PR）：
  - `console-api/internal/search/` 新建包：`handler.go`（极薄 — POST `/api/v1/search` → 调 `adapter.Search(ctx, req)` 拿 SearchResult+RetrievalTrace → handler 仅返 SearchResult 序列化（RetrievalTrace 字段在 task-4.2 才用，本 task **不**返） + 序列化前调 `security.MaybeRedactPreview(secCfg, resp)` 清 `chunk_text_preview` / fail-closed 拒返）
  - 端点挂在 `/api/v1` group，受 task-2.1 Auth/Readonly middleware 保护（Readonly=true 时 POST /search → 403）；不挂 ConfirmMiddleware（search 非破坏性）
  - **装配点**：`internal/httpapi/router.go` 加 `search.RegisterRoutes(api, adapter, secCfg)`（**第六次扩**，沿用 task-5.1 后的 `NewRouter(adapter, secCfg, token, hub, probe, jobsSvc, memSvc)` 签名 — 不再扩签名，直接复用现有 `adapter` 注入 search handler，模式同 task-3.2 workspace 注册）

- **路由装配**：`console-web/src/app/search-lab/page.tsx` Next.js App Router 注册 `/search-lab` 路由；`components/layout/sidebar.tsx` Sidebar 加 "Search Lab" nav item（task-1.5 已 placeholder 则覆盖 / task-5.1 后导航 9 → 10 项）

- console-web Vitest 单测（覆盖 §6 AC1-AC5：query 提交触发 fetch / 三参数表单值正确序列化 / 结果列表按 score 渲染 / preview disabled 时占位渲染 / Zod schema fail-closed 行为）+ console-api Go 单测（covered §6 AC4-AC5：MaybeRedactPreview 清字段 + handler 经 adapter.Search 经唯一边界）

### Out Of Scope

- **retrieval trace 可视化**（`RetrievalTrace.candidate_generation_steps` / `rerank_steps` / `scope_filter_result` / `final_context_count` 渲染）— 见 task-4.2
- **rerank 前后排名展示**（`SearchResult.rank_before_rerank` / `rank_after_rerank` 字段渲染）— 见 task-4.2
- **1000+ 条虚拟滚动**（`@tanstack/react-virtual` 引入 + 性能基准）— 见 task-4.2；v1.0 本 task 默认 top_k ≤ 50 普通渲染足够
- **Search Lab BFF 额外开销基准记录**（P95 < 300ms 基线测量脚本）— 见 task-4.2
- **真实 HTTP/gRPC Core Adapter 接入**（本 task 经 Mock Adapter 跑测）— Phase 7 task-7.1
- **参数对比 / 双面板 diff**（同 query 切 vector vs hybrid 并排对比 UI）— v1.x；v1.0 单次搜索单结果集
- **历史 query / saved query / query 模板** — v1.x；v1.0 不持久化 query（每次输入新）
- **Search Lab BFF 端 store / 持久化 search trace**（落 PostgreSQL 见 task-7.2 跨链路聚合）— 本 task 不落库
- **`internal/search/` 包扩展 service / progress / reconciler 模块**（同 task-3.1 jobs 模式）— v1.x；v1.0 search 是同步 request/response，无任务状态机
- **console-web i18n** — v1.x

## 4. Users / Actors

- **本地开发者 / 平台工程师**（PRD 主要用户，主流程 happy path）：
  1. 打开 console-web → 进 Search Lab 页 → 选 workspace（task-3.2 已选）→ 输入 query "为什么 XXX 文件搜不到" → 选 retrieval_method=hybrid + top_k=10 → 点"搜索"
  2. RHF + Zod 校验 → `searchQuery(req)` POST `/api/v1/search` → 后端 `adapter.Search()` → 返 SearchResult 10 条
  3. 前端按 score 降序渲染 10 张 `<SearchResultCard>`：每张含 score badge / source_file_path 高亮 / chunk_text_preview Monaco readonly / line_start-end 锚点 / citation 链
  4. 用户点 citation → 跳到对应 source file 详情（v1.0 兜底跳同页 anchor；完整 source file 详情页 v1.x）
  5. preview disabled 场景（Settings 关闭 CONSOLE_API_PREVIEW=false）→ `<SourceChunkPreview>` 显 "Preview 已禁用，开启见 Settings"占位（不显敏感正文）
  6. 终态：用户在 < 3min 内定位"某 query 召回了什么 / 为什么没召回目标"，兑现 PRD 主指标
- **次要用户 / 次要指标统计**（PRD §Success Metrics "核心用户每工作日 Search Lab 调试 query 数 ≥ 5"）：经 `Hub.Publish(event_type=search_completed)` 事件落 task-7.2 跨链路聚合统计；本 task 落 publish 端，统计逻辑留 task-7.2
- **安全 / Redaction**（D5）：Settings 关闭 preview → BFF MaybeRedactPreview 清 `chunk_text_preview` 字段（不传到前端）+ fail-closed 拒返；前端 SourceChunkPreview 收到空字符串 → 占位"Preview 已禁用"
- **运维 / health 探针**：Core 不可达时 `/api/v1/search` 立即返 503（不挂起请求）；前端 `<SearchLabPage>` 经 task-3.2 已注入的 `<CoreHealthPanel>` 见 Core offline 状态

## 5. Behavior Contract

query + 参数 → SearchRequest；返回 SearchResult top-k（score/source_file_path/chunk_text_preview/citation）；source chunk preview 继承 redaction、受 preview 开关约束。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Implementation Phases Phase 4 验收 + §User Flow 主流程 + §Technical Approach（`SearchRequest`/`SearchResult`/`Citation` must-have 字段）+ §Success Metrics 主指标
- `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）+ `docs/decisions/adr-005-secure-by-default.md`（D5：preview/redaction）+ `docs/decisions/adr-002-frontend-go-stack.md`（D2：Monaco/RHF/Zod 栈）
- 上游 spec：`docs/specs/tasks/task-1.2-coreadapter.md`（`adapter.Search()` Contract v1）+ `docs/specs/tasks/task-2.1-security.md`（Auth/Readonly/PreviewMiddleware + `MaybeRedactPreview` helper）+ `docs/specs/tasks/task-1.5-console-web.md`（前端栈 + Sidebar）+ `docs/specs/tasks/task-3.2-workspace.md`（`_fetch.ts` apiFetch + Zod fail-closed pattern）
- 对应 BDD：`test/features/search-lab.feature`

### 5.2 Imports

- **后端 Go 标准库**：`context` / `encoding/json` / `errors` / `net/http`
- **后端已有第三方**（task-1.3/1.4 R7 加入，本 task **不新增**）：`github.com/gin-gonic/gin`
- **后端 Console 内部**：
  - `internal/coreadapter`（经 `adapter.Search(ctx, req)` 调 Core；方法已存在，本 task **不**扩 adapter 接口）
  - `internal/coreadapter/contractv1`（`SearchRequest` / `SearchResult` / `Citation` struct 已存在）
  - `internal/security`（search handler 受 `AuthMiddleware` / `ReadonlyMiddleware` 保护；序列化前调 `MaybeRedactPreview` clear `chunk_text_preview` / fail-closed）
  - `internal/observability`（`Hub.Publish(event_type=search_completed)` 推 SSE 事件）
- **前端已有第三方**（task-1.5/3.2 R7 加入，本 task **不新增**）：
  - `next` / `react` / `react-dom`
  - `@tanstack/react-query`（数据 fetcher）
  - `react-hook-form` + `zod` + `@hookform/resolvers/zod`（表单 + 校验）
  - `tailwindcss` + Vitest + `@testing-library/react`
  - Monaco Editor（本 task 首次实装：用于 `<SourceChunkPreview>` 只读渲染 chunk_text_preview；预期由 task-1.5 占位安装的 `@monaco-editor/react` 实际加载——若 task-1.5 仅装 placeholder 未实装 import，本 task worker 触发 R7 写 `NEEDS-DEP-task-4.1.md`，与 owner 确认是落 task-4.1 或回填 task-1.5 §10）
- **前端 console-web 内部**：
  - `lib/api/_fetch.ts`（task-3.2 已建：apiFetch + Zod fail-closed + 自动注入 Bearer token cookie）
  - 复用 task-1.5 / 3.2 已建 Layout / Header / Sidebar
- **不引入**：
  - 任何 state mgmt lib（Redux / Zustand）— TanStack Query cache 已够 v1.0
  - 任何 form lib（已 RHF + Zod）
  - `@tanstack/react-virtual`（1000+ 条虚拟滚动 v1.x / task-4.2，v1.0 本 task top_k ≤ 50 普通渲染）
  - 任何 charting / dashboard 库（task-7.3 / v1.x）
  - i18n 库（v1.x）
  - 任何 SSE / WebSocket 客户端（search 是同步 request/response，无需 SSE；task-4.2 才会订阅 retrieval trace 事件）

> 本 task **可能**新增 Monaco editor 依赖（若 task-1.5 未实装）；如发现需新增 → 写 `NEEDS-DEP-task-4.1.md` 走 R7。

### 5.3 函数签名

**后端 Go：`console-api/internal/search/`** —— 1 函数（极薄 handler 直接代理 adapter，同 task-3.2 `internal/workspace/` 模式）：

```go
package search

import (
    "net/http"

    "github.com/gin-gonic/gin"

    "<module-path>/console-api/internal/coreadapter"
    "<module-path>/console-api/internal/coreadapter/contractv1"
    "<module-path>/console-api/internal/observability"
    "<module-path>/console-api/internal/security"
)

// RegisterRoutes 注册 search 路由（router.go 在 /api/v1 group 调用）
//   - 进 group：已挂 AuthMiddleware + ReadonlyMiddleware（task-2.1）；ReadonlyMiddleware
//     拦 POST /search → 403 当 Readonly=true（PRD §Constraints 安全 / task-2.1 AC3）
//   - POST /api/v1/search   searchHandler
//       1. c.ShouldBindJSON 解 SearchRequest（query / workspace_id / agent_scope / retrieval_method / top_k / config_snapshot）
//       2. 调 adapter.Search(ctx, req) 拿 SearchResult + RetrievalTrace
//          ↳ 本 task **不返** RetrievalTrace（留 task-4.2 扩 GET /search/:query_id/trace endpoint）
//       3. 经 security.MaybeRedactPreview(secCfg, &result) 清 ChunkTextPreview 字段
//          ↳ Preview=false 时清空；redaction 失败 fail-closed 返 500
//       4. hub.Publish(ObservabilityEvent{event_type:"search_completed", source:"search",
//          job_id:result.QueryID, message:fmt.Sprintf("query=%q method=%s top_k=%d",
//          req.Query, req.RetrievalMethod, req.TopK), severity:"info"})
//       5. c.JSON(200, redactedResult)
//   - Core 不可达 → adapter.Search 返 error → handler 解码：context.DeadlineExceeded → 504；
//     其他 error → 502 {"error":"core unavailable", "detail":err.Error()}
func RegisterRoutes(rg *gin.RouterGroup, adapter coreadapter.CoreAdapter, secCfg *security.Config, hub *observability.Hub)
```

**装配点改动**（修改 task-5.1 后已挂载的 `internal/httpapi/router.go`，**不扩签名**，复用现有依赖）：

```go
// task-5.1 后 NewRouter 签名:
//   func NewRouter(adapter coreadapter.CoreAdapter, secCfg *security.Config, token string,
//       hub *observability.Hub, probe *observability.HealthProbe,
//       jobsSvc *jobs.Service, memSvc *memory.Service) *gin.Engine

// task-4.1 改动：在 memory.RegisterRoutes(api, memSvc, secCfg) 后追加一行
search.RegisterRoutes(api, adapter, secCfg, hub)
```

`cmd/console-api/main.go` 无需改动（adapter / secCfg / hub 都已在 task-2.2 / 3.1 装配序内就位）。

> **R5 边界注**：本节修改 `router.go` 路由注册（**新增端点，不扩 NewRouter 签名**）属于 D1 边界内（经 adapter 不直连 Core），在 task-1.3 §10 下游影响"Phase 4+ feature 在骨架上挂载"授权范围；同 task-3.2 workspace 路由注册模式（仅扩 router 函数体，不扩 NewRouter 签名）。

---

**前端 TypeScript：`console-web/src/lib/api/search.ts`** —— Zod schema + fetch wrapper：

```typescript
import { z } from 'zod';
import { apiFetch } from './_fetch';

// CitationSchema 镜像 contractv1.Citation must-have 字段（PRD §Technical Approach）
export const CitationSchema = z.object({
    citation_id: z.string(),
    source_file_path: z.string(),
    chunk_id: z.string(),
    line_start: z.number().int().nonnegative(),
    line_end: z.number().int().nonnegative(),
    confidence: z.number().min(0).max(1),
});
export type Citation = z.infer<typeof CitationSchema>;

// SearchResultSchema 镜像 contractv1.SearchResult must-have 字段（其中 rank_before/after_rerank
// 字段在 task-4.1 不渲染但保留 schema；source_chunk 由 chunk_id 关联但本 task 不内联取，
// 由 task-4.2 trace viewer 经 GET /sourcechunks/:id 拉详情）
export const SearchResultSchema = z.object({
    result_id: z.string(),
    query_id: z.string(),
    workspace_id: z.string(),
    source_file_path: z.string(),
    source_file_type: z.string(),
    chunk_id: z.string(),
    chunk_text_preview: z.string(),   // preview disabled 时由后端清为 ""
    line_start: z.number().int().nonnegative(),
    line_end: z.number().int().nonnegative(),
    score: z.number(),
    rank_before_rerank: z.number().int().nullable(),
    rank_after_rerank: z.number().int().nullable(),
    retrieval_method: z.string(),
    reason: z.string().nullable(),
    citation: CitationSchema.nullable(),  // 单条 Citation；多 citation 留 v1.x
});
export type SearchResult = z.infer<typeof SearchResultSchema>;

// SearchRequestSchema 镜像 contractv1.SearchRequest must-have 字段
export const SearchRequestSchema = z.object({
    query: z.string().min(1, '请输入 query').max(2048),
    workspace_id: z.string().min(1, '请选择 workspace'),
    agent_scope: z.string().optional(),
    retrieval_method: z.enum(['vector', 'keyword', 'hybrid']),
    top_k: z.number().int().min(1).max(50).default(10),
    config_snapshot: z.record(z.unknown()).default({}),
});
export type SearchRequest = z.infer<typeof SearchRequestSchema>;

// searchQuery POST /api/v1/search → SearchResult[]
//   - apiFetch 自动注入 Bearer token + Content-Type JSON
//   - 经 SearchResultSchema 数组 Zod 校验，schema 不匹配 → throw SchemaValidationError (fail-closed)
//   - chunk_text_preview === "" 时 caller 视为 "preview disabled" 渲染占位
export async function searchQuery(req: SearchRequest): Promise<SearchResult[]>;
```

**前端 React：`console-web/src/features/search-lab/`** —— 1 页面 + 5 组件（默认导出函数组件，"use client" 由实施 agent 按 Next.js 14+ App Router 实践决定）：

```typescript
// ────────── search-lab-page.tsx ──────────

export default function SearchLabPage(): JSX.Element;
//   - useForm<SearchRequest>({ resolver: zodResolver(SearchRequestSchema), defaultValues:
//     { retrieval_method: 'hybrid', top_k: 10, workspace_id: '' /* TODO: 从 URL ?workspace_id 拿 */ } })
//   - useMutation({ mutationFn: searchQuery }) — 提交时 mutate(formValues)
//   - 结果按 score 降序 (data?.sort((a,b)=>b.score-a.score)) 渲染 <SearchResultCard /> 列表
//   - error 态：504/502/SchemaValidationError 分别展示对应诊断（PRD §User Flow 异常流"检索空·超时区分"）

// ────────── components/search-query-input.tsx ──────────

export interface SearchQueryInputProps {
    register: UseFormRegister<SearchRequest>;
    errors: FieldErrors<SearchRequest>;
    onSubmit: () => void;
    isLoading: boolean;
}
export function SearchQueryInput(props: SearchQueryInputProps): JSX.Element;
//   - <textarea {...register('query')} /> + retrieval_method radio (vector/keyword/hybrid)
//     + top_k slider 1-50 + workspace_id input + agent_scope optional input
//   - "搜索" button onClick=onSubmit, disabled={isLoading}

// ────────── components/search-result-card.tsx ──────────

export interface SearchResultCardProps {
    result: SearchResult;
    previewEnabled: boolean;  // 由父组件经 GetCoreHealth 或 settings 拿（v1.0 简化：靠 result.chunk_text_preview==="" 判断）
}
export function SearchResultCard(props: SearchResultCardProps): JSX.Element;
//   - <ScoreBadge score={result.score} />
//   - <h3>{result.source_file_path}</h3>  source_file_type pill
//   - <SourceChunkPreview chunkText={result.chunk_text_preview} lineStart={result.line_start} lineEnd={result.line_end} />
//   - {result.citation && <CitationLink citation={result.citation} />}
//   - {result.reason && <p className="reason">{result.reason}</p>}

// ────────── components/score-badge.tsx ──────────

export interface ScoreBadgeProps { score: number; }
export function ScoreBadge(props: ScoreBadgeProps): JSX.Element;
//   - 视觉强度：score >= 0.8 绿色 / 0.5-0.8 黄色 / < 0.5 灰色（Tailwind class）

// ────────── components/source-chunk-preview.tsx ──────────

export interface SourceChunkPreviewProps {
    chunkText: string;     // "" 时显占位
    lineStart: number;
    lineEnd: number;
}
export function SourceChunkPreview(props: SourceChunkPreviewProps): JSX.Element;
//   - chunkText === "" → <div>Preview 已禁用，开启见 Settings</div>（D5 / R3）
//   - 否则 Monaco Editor readonly + line numbers + lineStart/lineEnd 高亮 + lazy load（动态 import）
//   - Monaco 实例由 task-4.2 引入复用机制（v1.0 本 task 单卡片单 Monaco 实例可接受，top_k ≤ 50）

// ────────── components/citation-link.tsx ──────────

export interface CitationLinkProps { citation: Citation; }
export function CitationLink(props: CitationLinkProps): JSX.Element;
//   - <a href={`#${citation.chunk_id}`}>{citation.source_file_path}:{citation.line_start}-{citation.line_end}</a>
//   - confidence 数值显示（v1.0 兜底 anchor 跳同页；完整 source file 详情页 v1.x）
```

> **R5 边界注**：本节扩展 `console-api/internal/search/` 新建包属 D1 边界内（经 adapter 不直连 Core）；前端新增 feature 模块在 task-1.5 §10 下游影响 "Phase 4+ feature 在骨架上挂载" 授权范围。

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [x] **AC1** (PRD §Implementation Phases · Phase 4 验收 / §User Flow 主流程): Search Lab 可输入 query 并发起检索
- [x] **AC2** (PRD §Implementation Phases · Phase 4 验收): 支持 vector / keyword / hybrid 三种检索参数
- [x] **AC3** (PRD §Implementation Phases · Phase 4 验收): 可展示 top-k 与每条结果的 score、source file、source chunk preview、citation
- [x] **AC4** (PRD §Decisions Log D5 / §User Flow 边界场景): source chunk preview 继承 Core redaction，且受 preview 开关约束（关闭时不显示敏感正文）
- [x] **AC5** (PRD §Decisions Log D1): 检索经 `console-api` + `coreadapter` Contract v1（可先用 Mock/CLI Adapter），前端不直连 Core

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-4.1.1 | TEST-4.1.1 | - | unit-test | Done |
| AC2 | SCEN-4.1.2 | TEST-4.1.2 | - | unit-test | Done |
| AC3 | SCEN-4.1.3 | TEST-4.1.3 | - | unit-test | Done |
| AC4 | SCEN-4.1.4 | TEST-4.1.4 | - | unit-test | Done |
| AC5 | SCEN-4.1.5 | TEST-4.1.5 | - | unit-test | Done |

## 8. Risks

- **R7**（Core 可视化字段不足，中·高）：`SearchResult`/`Citation` must-have 字段缺失须优雅降级 + 标注"Core 未提供"。
- **R3**：source chunk preview 含敏感内容，继承 redaction + preview 开关。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。

## 10. Completion Notes

- **完成日期**：2026-05-23
- **改动文件**：
  - console-api/internal/search/handler.go（新增 — POST /api/v1/search 极薄 handler + synthesizeTopK helper）
  - console-api/internal/search/handler_test.go（新增 — TEST-4.1.1~4.1.6 共 6 case 覆盖 AC1-AC5 + top_k 边界）
  - console-api/internal/httpapi/router.go（修改 — 在 memory.RegisterRoutes 后追加 search.RegisterRoutes；NewRouter 签名不扩）
  - console-web/src/lib/api/search.ts（新增 — CitationSchema + SearchResultSchema + SearchRequestSchema + searchQuery）
  - console-web/src/lib/api/search.test.ts（新增 — 12 case 覆盖 schema fail-closed / enum / 必填 / 上限）
  - console-web/src/features/search-lab/search-lab-page.tsx（新增 — RHF + zodResolver + useMutation + 按 score 降序 + 失败诊断分类）
  - console-web/src/features/search-lab/search-lab-page.test.tsx（新增 — 5 case 覆盖 AC1/AC2/AC3/AC4 + RHF 校验）
  - console-web/src/features/search-lab/components/search-query-input.tsx（新增）
  - console-web/src/features/search-lab/components/search-result-card.tsx（新增）
  - console-web/src/features/search-lab/components/score-badge.tsx（新增）
  - console-web/src/features/search-lab/components/source-chunk-preview.tsx（新增 — `<pre>` + 行号自绘，SPEC-DRIFT 自决变通 B 替代 Monaco；preview disabled 占位）
  - console-web/src/features/search-lab/components/citation-link.tsx（新增）
  - console-web/src/app/search-lab/page.tsx（修改 — 覆盖 task-1.5 placeholder，wrap 新 SearchLabPage）
- **commit 列表**：
  - 49fcb48 test(search): 加 TEST-4.1.1~4.1.5 RED — handler 5 测 + Zod schema 9 测 + page 5 测 覆盖 AC1-AC5
  - b9480fa feat(search): 实现 Search Lab BFF handler + 前端 page/5 组件 + Zod schema 覆盖 AC1-AC5 全绿
  - 3b40adf drift(search): 闭环 SPEC-DRIFT-task-4.1.md — Monaco 自决变通 B 已落地
  - 88487c3 docs(spec): 回填 task-4.1 §10 Completion Notes + Status → Done + adapter 索引同步
  - 7709887 fix(search): reviewer PR #52 backlog — Major D5 leak + 2 Minor + 1 Nit + 2 新 RED 守门
- **§9 Verification 结果**：
  - install: ✅（bash tools/s2v-install.sh — console-api go mod / console-web pnpm 全过）
  - typecheck: ✅（bash tools/s2v-typecheck.sh — go vet ./... 0 issue + tsc --noEmit 0 error）
  - unit-test: 60 passed / 0 failed（console-web vitest 15 files 60 case）+ console-api go test ./... 全包 ok（含 internal/search/ 8 case 含 reviewer 加的 D5 publish leak 守门）
- **剩余风险 / 未做项**：
  - SPEC-DRIFT 自决 B：`<SourceChunkPreview>` 用 `<pre>` 替代 Monaco（v1.0 单卡片场景 ROI 低；syntax highlight 不在 §6 验收）；task-4.2 引入 `@tanstack/react-virtual` 同 chore PR 一并升 Monaco；组件 API（chunkText/lineStart/lineEnd）稳定，未来切换零调用方改动 — 详上方 commit 3b40adf
  - synthesizeTopK 是 v1.0 Mock 路径合成（adapter.Search 返单 SearchResult；真实 HTTP/gRPC Adapter task-7.1 提供多条时改本函数即可）
  - search_completed 事件 publish 落 Hub；订阅 UI / 次要指标统计落 task-7.2 跨链路聚合
- **下游 task 影响**：
  - task-4.2 (search-lab trace + 虚拟滚动): 复用本 task `<SourceChunkPreview>` `<SearchResultCard>` `<CitationLink>` `lib/api/search.ts` Zod schema；扩 `SearchResultCard` 加 rerank badge + trace 入口；引入 Monaco（统一升级 SourceChunkPreview 内部实现）+ `@tanstack/react-virtual`
  - task-7.1 (真实 Adapter): synthesizeTopK 改为直接返 Core 多条 SearchResult；conformance suite 覆盖 Search 三方法 + top-k 上限
  - task-7.2 (跨链路聚合): 订阅 search_completed 事件聚合 search 链路次要指标
  - task-7.3 (集成): phase-4 §6 smoke 三方法 curl 已可跑（mock 模式）；真 Core 模式 task-7.1 完工后人工跑
