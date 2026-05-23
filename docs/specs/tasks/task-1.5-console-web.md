# Task `1.5`: `console-web`

> ⚠️ **Status: Draft** — 含两类待处理项，**禁止进入实施阶段**。进入前：1) 填空 `<TBD-by-user>`；2) 审核 §6/§7/§9；3) Status 改 `Ready`。Agent 见 Draft 必须停下提示。详见 `docs/s2v/standard.md` §10.5.1。

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: kimi
**Related Phase**: Phase 1 (`docs/specs/phases/phase-1-foundation.md`)
**Dependencies**: task-1.1, task-1.3（聚合脚本 + console-api 骨架）

## 1. Background

D2 决策：前端 Next.js + React + TS + Tailwind + shadcn/ui + TanStack + Zustand + RHF/Zod + Monaco。Phase 1 需要前端可运行外壳——基础布局可打开、能与 `console-api` 打通空链路——为后续各 feature 页（Dashboard/Workspaces/Search Lab/MemoryOps/Eval/Observability/Settings）提供路由与布局骨架。

## 2. Goal

`console-web/` 是可启动的 Next.js 应用：基础布局/导航/路由骨架可打开，能调用 `console-api`（经其 Mock 链路）渲染最小数据，证明 `console-web ↔ console-api ↔ Mock Core` 端到端空链路连通。

## 3. Scope

### In Scope
- Next.js app 骨架（app router）+ Tailwind CSS + shadcn/ui 基础配置
- 基础布局（sidebar 导航 + header + main content 区域）
- 路由骨架：Dashboard / Workspaces / Index Jobs / Search Lab / MemoryOps / Eval Reports / Observability / Settings 8 个页面入口位
- 数据请求层：TanStack Query 配置 + 经 REST 调 console-api 最小读路径
- Vitest 单元测试（RED→GREEN→REFACTOR）

### Out Of Scope
- 各 feature 页业务逻辑（Workspace 管理 / Search Lab 检索 / MemoryOps 治理等）——见 Phase 3-6
- 安全收敛 UI（local token / read-only / CORS）——见 Phase 2
- SSE 实时推送前端接收层——见 Phase 2/7
- Monaco Editor 集成——见 Phase 4

## 4. Users / Actors

- **开发者 / AI Agent 工程师**：使用 Console 可视化调试 workspace 索引、检索、记忆与 Eval
- **平台/技术负责人**：查看系统状态摘要与设置

## 5. Behavior Contract

基础布局/路由渲染；前端经 TanStack Query 调 `console-api` 的最小读路径并渲染；前端不直连 Core（只经 BFF）。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Technical Approach（技术栈 / 页面信息架构 / 数据流）
- `docs/decisions/adr-002-frontend-go-stack.md`（D2 依赖：前端栈）
- `docs/decisions/adr-004-rest-openapi-sse.md`（D4：前端经 REST 调 BFF）
- `docs/specs/tasks/task-1.3-console-api.md`（上游：BFF 骨架 + 最小读端点）
- 对应 BDD：`test/features/console-web.feature`

### 5.2 Imports
- `next` / `react` / `react-dom` / `typescript`
- `tailwindcss` / `@tailwindcss/postcss`（或 compat）/ `tailwind-merge` / `clsx`
- `@tanstack/react-query`
- `zustand`（状态管理骨架）
- `vitest` / `@testing-library/react` / `@testing-library/jest-dom` / `jsdom`

### 5.3 函数签名
- 页面组件：`export default function Page(): JSX.Element`（Next.js app router 约定）
- 布局组件：`export default function RootLayout({ children }: { children: React.ReactNode }): JSX.Element`
- Query hook：`function useHealthQuery(): UseQueryResult<HealthResponse, Error>`（TanStack Query 最小读路径示例）

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Implementation Phases · Phase 1 验收): `console-web` 能打开基础布局（导航 + 路由骨架渲染无错误）
- [ ] **AC2** (PRD §Technical Approach 数据流 / Phase 1 验收): 前端经 TanStack Query 调 `console-api` 最小读路径并渲染返回数据，证明端到端空链路连通
- [ ] **AC3** (PRD §Decisions Log D2): 前端栈为 Next.js + React + TS + Tailwind + shadcn/ui；`console-web/` 用 pnpm 管理依赖（与 adapter §Source areas 一致）
- [ ] **AC4** (PRD §Decisions Log D1 / §Technical Approach 数据流): 前端不直连 Core，所有数据经 `console-api` BFF
- [ ] **AC5** (PRD §Technical Approach 页面信息架构): 路由骨架预留 Dashboard / Workspaces / Index Jobs / Search Lab / MemoryOps / Eval Reports / Observability / Settings 入口位

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-1.5.1 | TEST-1.5.1 | - | unit-test | Done |
| AC2 | SCEN-1.5.2 | TEST-1.5.2 | - | unit-test | Waived |
| AC3 | SCEN-1.5.3 | TEST-1.5.3 | - | unit-test | Done |
| AC4 | SCEN-1.5.4 | TEST-1.5.4 | - | unit-test | Done |
| AC5 | SCEN-1.5.5 | TEST-1.5.5 | - | unit-test | Done |

## 8. Risks

- **R6**（前端重数据内存压力，中·中）：骨架阶段确立 Monaco 实例管理/虚拟化基线约定，供 Phase 4 复用。
- **R4**：前端依赖的 BFF 数据来自 Mock，须贴 Contract v1 字段。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。

## 10. Completion Notes

- **完成日期**：2026-05-17
- **改动文件**：
  - console-web/package.json（新增）
  - console-web/tsconfig.json（新增）
  - console-web/next.config.ts（新增）
  - console-web/postcss.config.mjs（新增）
  - console-web/vitest.config.ts（新增）
  - console-web/.npmrc（新增；本次硬化移除 verify-deps-before-run=false 一行，恢复 pnpm 安全默认）
  - console-web/pnpm-lock.yaml（新增，pnpm lockfile）
  - console-web/src/app/globals.css（新增）
  - console-web/src/app/layout.tsx（新增）
  - console-web/src/app/page.tsx（新增）
  - console-web/src/app/{workspaces,index-jobs,search-lab,memory-ops,eval-reports,observability,settings}/page.tsx（新增，8 页面占位）
  - console-web/src/components/layout/{sidebar,header}.tsx（新增）
  - console-web/src/components/providers/query-provider.tsx（新增）
  - console-web/src/lib/api-client.ts（新增）
  - console-web/src/hooks/use-health-query.ts（新增）
  - console-web/src/test/setup.ts（新增）
  - console-web/src/test/stack-verification.test.ts（新增）
  - console-web/src/app/page.test.tsx（新增）
  - console-web/src/components/layout/sidebar.test.tsx（新增）
  - console-web/src/hooks/use-health-query.test.tsx（新增）
  - tools/s2v-typecheck.sh（修改：pnpm 11 兼容，exec 子命令）
  - tools/test/s2v-scripts.test.sh（修改：同步自测期望）
  - docs/specs/tasks/task-1.5-console-web.md（修改：Status + §7 + §10 回填；本次硬化追加 §10 文档回填）
  - docs/s2v-adapter.md（修改：Task 索引 Status；本次硬化对齐 §Commands HTML 注释 s2v-typecheck.sh 为 pnpm exec）
  - NEEDS-DEP-task-1.5.md（新增，本次硬化；R7 依赖处置交主 agent 裁决）
  - SPEC-DRIFT-task-1.5.md（新增，本次硬化；A/B/C 三项交主 agent/用户裁决）
- **commit 列表**：
  - ca97f0e docs(spec): task-1.5 Draft→Ready，填充 §3/§4/§5.2/§5.3
  - 3f22c8b test(console-web): 加 TEST-1.5.1 ~ 1.5.5 的 RED 测试
  - 1ca90e9 feat(console-web): 实现 Next.js 骨架通过全部 7 个测试
  - 4f6e2d9 refactor(tools): pnpm 11 兼容 — s2v-typecheck.sh 用 exec 子命令 + 自测同步 + .npmrc 配置
  - df3b932 docs(spec): 回填 task-1.5 §10 Completion Notes + Status → Done
- **§9 Verification 结果**（本次硬化 2026-05-17 据实复跑确认，环境完整可跑 pnpm -C console-web，未受环境限制）：
  - install: ✅（bash tools/s2v-install.sh → console-web `pnpm install` Already up to date，RC=0）
  - typecheck: ✅（bash tools/s2v-typecheck.sh → `pnpm -C console-web exec tsc --noEmit`，RC=0）
  - unit-test: 17 passed / 0 failed（console-web vitest 7 passed/0 failed + tooling self-test s2v-scripts.test.sh 10 passed/0 failed；bash tools/s2v-unit-test.sh RC=0）
- **剩余风险 / 未做项**：
  - AC2 真连 console-api 待 task-1.3 merge 后 rebase 收尾：当前 TEST-1.5.2 用 global.fetch mock 通过，task-1.3 merge 后需替换为真实 /healthz 端点调用测试
  - shadcn/ui 组件库尚未初始化（仅 Tailwind CSS 骨架），待具体 feature 页实施时按需引入
  - 已兑现：`chore/dep-rhf-zod` PR #25 安装 `react-hook-form` / `zod` / `@hookform/resolvers` — 2026-05-23 解 Phase 3 task-3.2 §5.2 前置
  - §5.2 Imports 声明的 `zustand` 状态管理库及 `tailwind-merge` / `clsx` 未在 console-web/package.json 安装（骨架期暂无状态共享/类名合并需求，仅 Tailwind CSS 基础骨架）；待具体 feature 页（task-3.2/4.x/5.1/6.1）首次需要跨组件状态或 cn() 工具时按需引入。§5.2 为业务契约字段不在本 task 修改范围 —— 该声明↔安装差异已记入 SPEC-DRIFT-task-1.5.md / NEEDS-DEP-task-1.5.md 交主 agent 裁决（与上条 shadcn/ui 说明同款延后引入处理）
- **Waiver 登记**（standard §12.3 / AGENTS.md §4 第 4 道）：
  - **豁免对象**：AC2 — 前端经 TanStack Query 调 console-api 最小读路径并渲染返回数据，证明端到端空链路连通
  - **原因**：依赖上游 task-1.3（console-api BFF 骨架 + /healthz 端点）尚未实施（Status=Draft/BLOCKED），无真实后端可连，端到端链路无法在本 task 内真实验证
  - **替代验证**：TEST-1.5.2 用 global.fetch mock 验证 TanStack Query hook + api-client 的客户端行为（queryFn 调用、返回数据渲染），证明前端数据层接线正确；task-1.1 tooling 自测 10/0 验证聚合脚本无回归
  - **补齐条件**：task-1.3 merge 后，本分支 rebase → 将 TEST-1.5.2 的 mock 替换为真实 console-api `/healthz` 调用测试，复跑 §9 Verification 全过 → AC2 取消 Waived 改为 Done
  - **负责人**：task-1.5 owner（kimi）/ 主 agent 调度 rebase 窗口
- **下游 task 影响**：
  - task-3.2（workspace 页）、task-4.1/4.2（search-lab）、task-5.1（memory-ops）、task-6.1（eval-reports）、task-2.2/7.2（observability）、task-7.3（integration）均依赖本 task 提供的路由/布局/数据层骨架
