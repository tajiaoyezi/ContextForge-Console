# Task `3.2`: `workspace`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-23（主 agent 推 Draft→Ready；§3/§4/§5.2/§5.3 基于 PRD §Technical Approach 页面 IA + Contract v1 must-have 字段 + §Implementation Phases · Phase 3 验收推导落地，与 owner 协商裁决）。

**Priority**: P0
**Owner**: `tajiaoyezi`（实施 agent：待派工时定，候选 `claude-work-1`（优先）/ `codex` / `agy` / `droid`）
**Related Phase**: Phase 3 (`docs/specs/phases/phase-3-workspace-index.md`)
**Dependencies**: task-3.1（jobs——Workspaces 页索引状态/最近任务 + Index Jobs 页全量数据源）；Phase 2（task-2.1 服务端 root_path 白名单 `CONSOLE_API_WORKSPACE_ALLOWLIST`——CreateWorkspace 时校验 root_path 在白名单内才允许；task-2.1 ConfirmMiddleware 双因子——本 task PATCH config 挂；task-2.2 SSE 通道 + Core health BFF 端点）；task-1.5（console-web Next.js / pnpm / TanStack Query / RHF+Zod 已装配）

> **D5 安全语义辨明**（PR #23 reviewer M-2 解）：本 task "workspace 内文件 allow/deny glob"（索引规则，落 `Workspace.config_snapshot`，决定 IndexJob 索引哪些文件）与 task-2.1 "服务端 root_path 白名单"（env `CONSOLE_API_WORKSPACE_ALLOWLIST` + `security.WorkspaceAllowed(secCfg, rootPath)`，决定哪些 root_path 可被注册为 workspace）是**两个完全独立概念**，不复用同一变量、不共享同一字段、不共享同一 enforce 点。本 spec 内出现"allowlist/denylist"统指"workspace 内文件 glob"（即 `Workspace.config_snapshot.allowlist/denylist`）；task-2.1 那个统称"服务端 root_path 白名单"，避免混淆。

## 1. Background

v1.0 Workspace 限定本地单用户。本 task 实现 `console-web/features/workspace`——可视化创建/连接本地 workspace、配置 workspace 内**文件索引规则 glob**（allow/deny；属 `Workspace.config_snapshot` 字段，非 task-2.1 服务端 root_path 白名单）、查看索引状态与最近索引任务，是索引排障与召回调试的入口。

## 2. Goal

`console-web/features/workspace` 提供 Workspaces 页：列表/连接/配置/**文件索引规则 glob**/索引状态/最近索引任务，经 `console-api` + `coreadapter` Contract v1（可先用 Mock/CLI Adapter）。

## 3. Scope

### In Scope

- `console-web/features/workspace/` 新建 feature 模块，含 3 个页面 + 共享组件 + API 客户端：

  | 模块 | 路径 | 职责 |
  |---|---|---|
  | Workspaces 页 | `app/workspaces/page.tsx` + `features/workspace/WorkspacesPage.tsx` | workspace 列表 + "创建/连接"表单（RHF + Zod 校验 root_path / name）+ 列表行索引状态 badge + 最近索引任务摘要 + 链到详情/Index Jobs 页 |
  | Workspace 详情页 | `app/workspaces/[id]/page.tsx` + `features/workspace/WorkspaceDetailPage.tsx` | 单 workspace 配置展示 + **workspace 内文件 allow/deny glob 编辑**（path glob list，属 `Workspace.config_snapshot` 索引规则；**不**等同 task-2.1 服务端 `CONSOLE_API_WORKSPACE_ALLOWLIST` — 后者限定 root_path 可否注册，前者限定索引哪些文件）+ 索引历史（最近 N 条 IndexJob，复用 task-3.1 `ListIndexJobs(filter)` 数据）|
  | Index Jobs 页 | `app/jobs/page.tsx` + `features/workspace/IndexJobsPage.tsx` | 任务列表（含 trigger_source / status badge / 阶段进度条）+ 详情面板（parse/chunk/embed/index 阶段进度 + 失败文件列表 + 错误明细 + 重试/取消按钮 + 二次确认 dialog 走 task-2.1 双因子 X-Confirm header + ?confirm=true query）|
  | 共享组件 | `features/workspace/components/` | `<JobStatusBadge>` / `<JobStageProgress>` / `<FailedFilesList>` / `<ConfirmDialog>`（复用 task-2.1 双因子语义）/ `<CoreHealthPanel>`（消费 task-2.2 `GET /api/v1/health/core` 渲染 status / last_success / last_error / updated_at + "重试" 按钮触发 manual probe — R5 异常流） |
  | API 客户端 | `lib/api/workspace.ts` + `lib/api/jobs.ts` + `lib/api/sse.ts` | fetch wrapper（带 token + JSON 序列化）+ Zod schema 校验响应（fail-closed：schema 不匹配 → throw，避免 Core 字段漂移污染 UI）+ SSE EventSource 客户端（reconnect-on-error，过滤 event_type 派分给订阅者）|

- **路由装配**：`console-web/app/` Next.js App Router 注册 `/workspaces` `/workspaces/[id]` `/jobs` 三路由，挂入 task-1.5 已有 Layout / Sidebar

- console-web Vitest 单测覆盖 §6 AC1-AC5（component 行为 + Zod schema 边界 + SSE handler 行为）

### Out Of Scope

- 团队级 workspace / 多用户 / 权限隔离 / SSO（v1.x；PRD §Core Capabilities Out of Scope 明确）
- 索引任务状态机后端实施（task-3.1）
- 真实 HTTP / gRPC Core Adapter 接入（Phase 7 task-7.1；本 task 经 task-3.1 `/api/v1/jobs/*` BFF endpoint，Mock Adapter 兜底）
- 自定义 chunk / embed / retrieval 参数 UI（Phase 4 search-lab task-4.1）
- 1000+ 任务虚拟滚动 / 深度筛选-排序-分组（v1.x；v1.0 普通分页 page/size=20 默认）
- workspace 路径浏览器 / 自动扫描盘符 / 拖拽创建（v1.x；v1.0 用户手输 root_path）
- workspace 切换全局上下文（v1.x；v1.0 每页独立读 workspace_id）
- console-web 国际化（i18n）— v1.x

## 4. Users / Actors

- **本地开发者 / 平台工程师**（PRD 主要用户）：
  1. 打开 Workspaces 页 → 点"创建/连接"→ 表单（name + root_path + 文件 allow/deny glob）→ POST `/api/v1/workspaces`（**BFF endpoint 由本 task 同期补**，经 `console-api/internal/coreadapter` → Mock Adapter；handler 内**先**用 `security.WorkspaceAllowed(secCfg, rootPath)` 校验 root_path 在 task-2.1 服务端白名单内 — 不在则 403）
  2. 跳详情页或回列表 → 点"开始索引"→ POST `/api/v1/jobs`（task-3.1） → 跳 Index Jobs 页 → SSE 实时阶段进度
  3. 任务失败 → 详情面板看失败文件 + 错误明细 → 点"重试"（一键）或"取消"（二次确认 dialog 自动注入 `X-Confirm: yes` + `?confirm=true`）
  4. Core 离线 → `<CoreHealthPanel>` 显示 "offline + 最近成功时间 + 错误原因 + 重试" → 缓存的 workspace 列表 + jobs 历史仍可只读浏览（R5 异常流）
- **运维 / 探针**：经 `GET /healthz`（task-1.3 不需 token）+ `GET /api/v1/health/core`（task-2.2 BFF）+ Index Jobs 页 stale 任务标记（task-3.1 reconciler publish 的 `job_stale` 事件）做日常巡检

## 5. Behavior Contract

workspace 创建/连接/配置的请求-响应契约（对齐 `Workspace` must-have 字段）；**workspace 内文件 allow/deny glob** 编辑生效（属 `Workspace.config_snapshot` 索引规则；与 task-2.1 服务端 `CONSOLE_API_WORKSPACE_ALLOWLIST`（root_path 注册前置约束）是两个独立概念 — 顶部 Dependencies 段 D5 安全语义辨明）；CreateWorkspace handler 在落 store 前**先**调 `security.WorkspaceAllowed(secCfg, rootPath)` 校验 root_path 在 task-2.1 服务端白名单内（不在则 403）；索引状态/最近任务展示（数据源 task-3.1 `/api/v1/jobs?workspace_id=...`）；Core health 页 UI 兑现 task-2.2 BFF 端点（R5 异常流）。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Implementation Phases Phase 3 验收 + §Technical Approach（页面 IA: Workspaces / Index Jobs / `Workspace` + `IndexJob` must-have 字段）+ §Core Capabilities（v1.0 限本地单用户）+ §User Flow 异常流 R5
- `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）+ `docs/decisions/adr-002-frontend-go-stack.md`（D2 前端栈）+ `docs/decisions/adr-005-secure-by-default.md`（D5：**服务端 root_path 白名单** + 破坏性操作二次确认；与本 task workspace 内文件索引规则 glob 不同概念）
- 上游 spec：`docs/specs/tasks/task-1.5-console-web.md`（Next.js / TanStack Query / RHF+Zod 装配点）+ `docs/specs/tasks/task-2.1-security.md`（ConfirmMiddleware 双因子）+ `docs/specs/tasks/task-2.2-observability.md`（SSE Hub + `/api/v1/health/core` BFF）+ `docs/specs/tasks/task-3.1-jobs.md`（jobs handler `/api/v1/jobs/*`）
- 对应 BDD：`test/features/workspace.feature`

### 5.2 Imports

- **已有第三方依赖**（task-1.5 R7 加入，本 task **不新增**）：
  - `next` / `react` / `react-dom`（task-1.5 已锁定版本）
  - `@tanstack/react-query`（数据 fetcher + cache）
  - `react-hook-form` + `zod` + `@hookform/resolvers/zod`（表单 + 校验）
  - `tailwindcss`（样式）
  - Vitest + `@testing-library/react`（单测）
- **console-web 内部**：
  - `lib/api/{workspace,jobs,sse}.ts`（本 task 新建 — 共享 fetcher + Zod schema + EventSource 客户端）
  - 复用 task-1.5 的 `app/layout.tsx` Layout / Header / Sidebar
- **不引入**：
  - `swr`（与 TanStack Query 重复，task-1.5 已选 TanStack）
  - 任何 form lib（RHF + Zod 已选）
  - `@tanstack/react-virtual`（1000+ 条虚拟滚动 v1.x，v1.0 普通分页）
  - 任何 charting / dashboard 库（task-7.3 后续 phase 用，本 task 不需）
  - `next-intl` 等 i18n 库（v1.x）

> 本 task 无新第三方依赖；如发现需新增 → 写 `NEEDS-DEP-task-3.2.md` 走 R7。

### 5.3 函数签名

**核心 TypeScript 类型 + 组件 + API 客户端**（精确签名由实施 agent 在 RED 阶段按本骨架落地；React/Next.js 组件签名以 props 接口 + 默认导出函数组件形式给出）：

```typescript
// ────────── lib/api/workspace.ts ──────────

import { z } from 'zod';

// 镜像 contractv1.Workspace must-have 字段（PRD §Technical Approach）
export const WorkspaceSchema = z.object({
    workspace_id: z.string(),
    name: z.string(),
    root_path: z.string(),
    status: z.string(),
    config_snapshot: z.record(z.unknown()),  // allowlist / denylist / 其他 Core 配置快照
    created_at: z.string().datetime(),
    updated_at: z.string().datetime(),
});
export type Workspace = z.infer<typeof WorkspaceSchema>;

export const WorkspaceCreateSchema = z.object({
    name: z.string().min(1).max(64),
    root_path: z.string().min(1),
    allowlist: z.array(z.string()).default([]),
    denylist: z.array(z.string()).default([]),
});
export type WorkspaceCreate = z.infer<typeof WorkspaceCreateSchema>;

// fetch wrappers（统一注入 Authorization: Bearer <token>，token 从 task-2.1 set cookie 自动带）
export async function listWorkspaces(): Promise<Workspace[]>;
export async function createWorkspace(data: WorkspaceCreate): Promise<Workspace>;
export async function getWorkspace(id: string): Promise<Workspace>;
export async function updateWorkspaceConfig(
    id: string,
    allowlist: string[],
    denylist: string[]
): Promise<Workspace>;

// ────────── lib/api/jobs.ts ──────────

// 镜像 contractv1.IndexJob must-have 字段 13 项
export const IndexJobSchema = z.object({
    job_id: z.string(),
    workspace_id: z.string(),
    trigger_source: z.string(),
    status: z.enum(['queued', 'running', 'succeeded', 'failed', 'cancelled']),
    stage: z.string().nullable(),  // parse/chunk/embed/index 之一或 null
    processed_files: z.number().int().nonnegative(),
    total_files: z.number().int().nonnegative(),
    failed_files: z.array(z.string()),
    skipped_files: z.array(z.string()),
    error_message: z.string().nullable(),
    started_at: z.string().datetime().nullable(),
    finished_at: z.string().datetime().nullable(),
    last_heartbeat_at: z.string().datetime().nullable(),
});
export type IndexJob = z.infer<typeof IndexJobSchema>;

export interface JobsListFilter {
    workspace_id?: string;
    status?: IndexJob['status'];
    page?: number;
    size?: number;
}

export async function listJobs(filter?: JobsListFilter): Promise<IndexJob[]>;
export async function createJob(workspaceID: string): Promise<IndexJob>;
export async function cancelJob(jobID: string): Promise<void>;  // 自动注入 X-Confirm: yes + ?confirm=true（task-2.1 双因子）
export async function retryJob(jobID: string): Promise<IndexJob>;
export async function getJob(jobID: string): Promise<IndexJob>;

// ────────── lib/api/sse.ts ──────────

export const ObservabilityEventSchema = z.object({
    event_id: z.string(),
    event_type: z.string(),
    severity: z.string(),
    source: z.string(),
    message: z.string(),
    timestamp: z.string().datetime(),
    trace_id: z.string().nullable(),
    job_id: z.string().nullable(),
});
export type ObservabilityEvent = z.infer<typeof ObservabilityEventSchema>;

export type SSEHandler = (evt: ObservabilityEvent) => void;

// subscribeSSE - EventSource 客户端（reconnect-on-error，schema fail-closed 丢非法事件）
// 返回 unsubscribe 函数（caller 在 useEffect cleanup 调）
export function subscribeSSE(handler: SSEHandler, onError?: (err: Error) => void): () => void;

// ────────── lib/api/core-health.ts ──────────

export const CoreHealthSchema = z.object({
    status: z.enum(['online', 'offline', 'unknown']),
    last_success: z.string().datetime(),
    last_error: z.string(),
    updated_at: z.string().datetime(),
});
export type CoreHealth = z.infer<typeof CoreHealthSchema>;

export async function getCoreHealth(): Promise<CoreHealth>;

// ────────── features/workspace/WorkspacesPage.tsx ──────────

// 默认导出函数组件（Server Component or "use client" 由实施 agent 按 Next.js 14+ App Router 实践决定）
export default function WorkspacesPage(): JSX.Element;

// ────────── features/workspace/WorkspaceDetailPage.tsx ──────────

export interface WorkspaceDetailPageProps {
    params: { id: string };
}
export default function WorkspaceDetailPage(props: WorkspaceDetailPageProps): JSX.Element;

// ────────── features/workspace/IndexJobsPage.tsx ──────────

export default function IndexJobsPage(): JSX.Element;

// ────────── features/workspace/components/ ──────────

export interface JobStatusBadgeProps {
    status: IndexJob['status'];
}
export function JobStatusBadge(props: JobStatusBadgeProps): JSX.Element;

export interface JobStageProgressProps {
    stage: IndexJob['stage'];
    processed: number;
    total: number;
}
export function JobStageProgress(props: JobStageProgressProps): JSX.Element;

export interface FailedFilesListProps {
    failedFiles: string[];
    errorMessage: string | null;
}
export function FailedFilesList(props: FailedFilesListProps): JSX.Element;

export interface ConfirmDialogProps {
    open: boolean;
    title: string;
    body: string;
    onConfirm: () => void;
    onCancel: () => void;
}
export function ConfirmDialog(props: ConfirmDialogProps): JSX.Element;

export function CoreHealthPanel(): JSX.Element;  // 自管 query + retry
```

**装配点改动**：

- `console-api/internal/httpapi/router.go` — 在 task-3.1 改造基础上**额外注册** workspace 路由分组（task-3.2 BFF endpoint 本 task 一并补；adapter Mock 落地）：
  ```go
  api.GET("/workspaces", workspace.ListHandler(adapter))
  api.POST("/workspaces", workspace.CreateHandler(adapter, secCfg))  // Readonly 拦写（task-2.1）；handler 内先 security.WorkspaceAllowed(secCfg, rootPath) 校验
  api.GET("/workspaces/:id", workspace.GetHandler(adapter))
  // PATCH config 改文件索引规则 glob — 视为破坏性操作（影响后续 IndexJob 索引范围），挂 ConfirmMiddleware 双因子（D5 / PR #23 reviewer m-1）
  patchGroup := api.Group("", security.ConfirmMiddleware(secCfg))
  patchGroup.PATCH("/workspaces/:id/config", workspace.UpdateConfigHandler(adapter))
  ```
  workspace handler 在 `console-api/internal/workspace/` 新建（极薄 — 直接代理到 `adapter.{List,Create,Get,UpdateConfig}Workspace`，对齐 D1 不绕过 adapter；CreateHandler 内先调 `security.WorkspaceAllowed(secCfg, rootPath)` 校验 root_path 在 task-2.1 服务端白名单内，不在返 403）
- `console-web/app/` — 注册 `/workspaces` `/workspaces/[id]` `/jobs` 路由
- `console-web/app/layout.tsx` — Sidebar 加 "Workspaces" / "Index Jobs" / "Core Health" 链接（已 task-1.5 占位则填实）

> **R5 边界注**：本节扩展 `console-api/internal/workspace/` 新建包属 D1 边界内（经 adapter 不直连 Core）；前端新增 feature 模块在 task-1.5 §10 下游影响"Phase 3+ feature 在骨架上挂载"授权范围。

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Implementation Phases · Phase 3 验收): UI 可创建/连接本地（单用户）workspace
- [ ] **AC2** (PRD §Technical Approach 页面 IA · Workspaces): 可配置 **workspace 内文件索引规则 glob** (`Workspace.config_snapshot.allowlist/denylist`)；与 task-2.1 **服务端 root_path 白名单** (`CONSOLE_API_WORKSPACE_ALLOWLIST`) **正交两概念**：前者是 workspace 内索引规则（决定 IndexJob 索引哪些文件，落 `Workspace.config_snapshot`），后者是 root_path 注册前置约束（CreateWorkspace handler 内先 `security.WorkspaceAllowed(secCfg, rootPath)` 校验，不在白名单返 403）；PATCH `/workspaces/:id/config` 挂 ConfirmMiddleware 双因子（D5）
- [ ] **AC3** (PRD §Technical Approach 页面 IA · Workspaces): 可展示 workspace 索引状态与最近索引任务（数据源 task-3.1 jobs）
- [ ] **AC4** (PRD §Core Capabilities / Out of Scope): v1.0 仅本地单用户 workspace；不实现团队级/多用户/权限隔离（v1.x）
- [ ] **AC5** (PRD §Decisions Log D1): workspace 数据经 `console-api` + `coreadapter` Contract v1，前端不直连 Core

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-3.2.1 | TEST-3.2.1 | - | unit-test | Done |
| AC2 | SCEN-3.2.2 | TEST-3.2.2 | - | unit-test | Done |
| AC3 | SCEN-3.2.3 | TEST-3.2.3 | - | unit-test | Done |
| AC4 | SCEN-3.2.4 | TEST-3.2.4 | - | unit-test | Done |
| AC5 | SCEN-3.2.5 | TEST-3.2.5 | - | unit-test | Done |

## 8. Risks

- **R7**（Core 可视化字段不足）：`Workspace` must-have 字段缺失须优雅降级 + 标注"Core 未提供"。
- **R3**：workspace 本地路径属敏感数据，展示受 redaction/preview 约束（复用 Phase 2）。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。

## 10. Completion Notes

- **完成日期**：2026-05-23
- **改动文件**：
  - 新增前端 lib/api：`console-web/src/lib/api/_fetch.ts`（apiFetch + apiFetchVoid + SchemaValidationError + confirm:true 自动注入双因子）/ `workspace.ts` / `jobs.ts` / `sse.ts`（EventSource + Zod fail-closed + reconnect-on-error 指数退避）/ `core-health.ts`
  - 新增前端 components：`console-web/src/features/workspace/components/{job-status-badge,job-stage-progress,failed-files-list,confirm-dialog,core-health-panel}.tsx`
  - 新增前端 pages：`console-web/src/features/workspace/{workspaces-page,workspace-detail-page,index-jobs-page}.tsx`
  - 新增前端 app 路由 wrapper：`console-web/src/app/jobs/page.tsx` + `console-web/src/app/workspaces/[id]/page.tsx`；覆盖 placeholder `console-web/src/app/workspaces/page.tsx`
  - 新增前端测试：`workspaces-page.test.tsx` / `workspace-detail-page.test.tsx` / `index-jobs-page.test.tsx` / `scope-no-multitenancy.test.tsx` / `lib/api/api-bff-prefix.test.ts`
  - 新增后端：`console-api/internal/workspace/handler.go`（4 函数极薄代理 adapter，CreateHandler 内 `security.WorkspaceAllowed` 服务端 root_path 白名单 enforce）+ `handler_test.go`（4 TEST-3.2-be 覆盖白名单 403 / 200 + ConfirmMiddleware 412/200 + List/Get D1 唯一边界）
  - 修改：`console-api/internal/httpapi/router.go`（第四次扩 — 4 workspace 路由注册 + PATCH 子 group 挂 ConfirmMiddleware；NewRouter **签名不变**，复用现有 adapter+secCfg）/ `console-api/internal/httpapi/router_test.go`（TEST-1.3.4 路由数 9→13）/ `console-web/src/components/layout/sidebar.tsx`（/index-jobs → /jobs URL 改）
  - 删除：`console-web/src/app/index-jobs/page.tsx`（task-1.5 placeholder，task-3.2 按 spec §3+§5.3 用 /jobs URL）
- **commit 列表**：
  - `4024328` test(workspace): 加 TEST-3.2.1~3.2.5 前端 + TEST-3.2-be-1~be-4 后端 RED 覆盖 AC1-AC5
  - `533aad8` feat(workspace): 实现 §5.3 前端 3 页面 + 5 共享组件 + 4 lib/api + 后端极薄 4 handler 覆盖 AC1-AC5 全绿
  - `e4b81ff` refactor(httpapi,console-web): NewRouter 第四次扩 workspace 4 路由 + Sidebar 加 /jobs 链接
- **§9 Verification 结果**：
  - install: ✅（bash tools/s2v-install.sh — console-api go mod download + console-web pnpm install 全过；无新第三方依赖）
  - typecheck: ✅（bash tools/s2v-typecheck.sh — go vet ./... + tsc --noEmit 全过）
  - unit-test: ✅ console-api 34 top-level passed / 0 failed（9 包：coreadapter 5 + httpapi 1 含 5 子 + jobs 6 + observability 5 + security 9 + store/migration 1 + store/redis 1 + store/schemaversion 2 + workspace 4）+ console-web 23 vitest passed / 0 failed（9 文件含 task-1.5 既有 7 + task-3.2 新 16）+ tooling self-test 10 passed；task-1.x + task-2.1 + task-2.2 + task-3.1 单测无回归
- **剩余风险 / 未做项**：
  - 团队级 workspace / 多用户 / 权限隔离 / SSO（v1.x；PRD §Core Capabilities Out of Scope）
  - 真实 HTTP/gRPC Core Adapter 接入（Phase 7 task-7.1；本 task 经 Mock Adapter 跑测）
  - chunk/embed/retrieval 参数 UI（Phase 4 task-4.1）
  - 1000+ 任务虚拟滚动 / 深度筛选-排序-分组（v1.x；v1.0 普通分页）
  - workspace 路径浏览器 / 自动扫描盘符 / 拖拽创建（v1.x；v1.0 用户手输 root_path）
  - workspace 全局上下文切换（v1.x；v1.0 每页独立读 workspace_id）
  - console-web 国际化 i18n（v1.x）
  - tailwind-merge / clsx utility（task-1.5 §10 已注未装；本 task 直接用 Tailwind 类不用 cn() utility 避免引依赖）
- **下游 task 影响**：
  - task-4.1 search-lab UI 在 `features/workspace` 同款 lib/api fetch wrapper（apiFetch + Zod schema fail-closed）+ EventSource SSE pattern 基础上加 search lib（消费 `coreadapter.Search` BFF endpoint，事件类型扩 retrieval_trace 等）
  - task-5.1 memory-ops / task-6.1 eval-reports 复用同款 fetch wrapper + ConfirmDialog 组件 + RHF/Zod 表单 pattern
  - task-7.2 跨链路聚合可在 IndexJobsPage SSE 订阅 pattern 基础上扩 5 链路 event_type 派分；消费 `Workspace.config_snapshot` + `IndexJob.trigger_source` 字段统计次要指标
  - phase-3 §6 端到端 smoke：AC-P3-1..7（含 POST /workspaces 创建 + trigger_source=console + SSE job_progress + cancel 双因子 412/200 + retry 新 jobID + console-web build 含 /workspaces 和 /jobs 路由）由 task-3.1 + task-3.2 共同兑现；主 agent 在本 task merge 前在主 repo 跑全套 smoke 验证
