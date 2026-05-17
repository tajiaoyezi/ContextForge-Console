# Task `3.2`: `workspace`

> ⚠️ **Status: Draft** — 含两类待处理项，**禁止进入实施阶段**。进入前：1) 填空 `<TBD-by-user>`；2) 审核 §6/§7/§9；3) Status 改 `Ready`。Agent 见 Draft 必须停下提示。详见 `docs/s2v/standard.md` §10.5.1。

**Status**: Draft

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `<TBD-by-user>`
**Related Phase**: Phase 3 (`docs/specs/phases/phase-3-workspace-index.md`)
**Dependencies**: task-3.1（jobs——workspace 页展示索引状态/最近任务）；Phase 2（安全收敛——allowlist）

## 1. Background

v1.0 Workspace 限定本地单用户。本 task 实现 `console-web/features/workspace`——可视化创建/连接本地 workspace、配置 allowlist/denylist、查看索引状态与最近索引任务，是索引排障与召回调试的入口。

## 2. Goal

`console-web/features/workspace` 提供 Workspaces 页：列表/连接/配置/allowlist-denylist/索引状态/最近索引任务，经 `console-api` + `coreadapter` Contract v1（可先用 Mock/CLI Adapter）。

## 3. Scope

### In Scope
- `<TBD-by-user>`（建议：Workspaces 页 + 连接/配置表单(RHF+Zod) + allowlist/denylist 编辑 + 索引状态/最近任务展示 + 单测）

### Out Of Scope
- `<TBD-by-user>`（建议排除：团队级 workspace/多用户/权限隔离——v1.x；索引任务状态机——见 task-3.1）

## 4. Users / Actors

- `<TBD-by-user>`：`<TBD-by-user>`

## 5. Behavior Contract

workspace 创建/连接/配置的请求-响应契约；allowlist/denylist 编辑生效；索引状态/最近任务展示对齐 `Workspace`/`IndexJob` must-have 字段。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Implementation Phases Phase 3 验收 + §Technical Approach（页面 IA: Workspaces / `Workspace` must-have 字段）+ §Core Capabilities（v1.0 限本地单用户）
- `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）+ `docs/decisions/adr-005-secure-by-default.md`（D5：workspace allowlist）
- `docs/specs/tasks/task-3.1-jobs.md`（上游：索引任务状态/最近任务数据）
- 对应 BDD：`test/features/workspace.feature`

### 5.2 Imports
- `<TBD-by-user>`

### 5.3 函数签名
- `<TBD-by-user>`

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Implementation Phases · Phase 3 验收): UI 可创建/连接本地（单用户）workspace
- [ ] **AC2** (PRD §Technical Approach 页面 IA · Workspaces): 可配置 workspace allowlist/denylist；与 Phase 2 安全收敛 workspace allowlist 一致生效
- [ ] **AC3** (PRD §Technical Approach 页面 IA · Workspaces): 可展示 workspace 索引状态与最近索引任务（数据源 task-3.1 jobs）
- [ ] **AC4** (PRD §Core Capabilities / Out of Scope): v1.0 仅本地单用户 workspace；不实现团队级/多用户/权限隔离（v1.x）
- [ ] **AC5** (PRD §Decisions Log D1): workspace 数据经 `console-api` + `coreadapter` Contract v1，前端不直连 Core

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-3.2.1 | TEST-3.2.1 | - | unit-test | Not Started |
| AC2 | SCEN-3.2.2 | TEST-3.2.2 | - | unit-test | Not Started |
| AC3 | SCEN-3.2.3 | TEST-3.2.3 | - | unit-test | Not Started |
| AC4 | SCEN-3.2.4 | TEST-3.2.4 | - | unit-test | Not Started |
| AC5 | SCEN-3.2.5 | TEST-3.2.5 | - | unit-test | Not Started |

## 8. Risks

- **R7**（Core 可视化字段不足）：`Workspace` must-have 字段缺失须优雅降级 + 标注"Core 未提供"。
- **R3**：workspace 本地路径属敏感数据，展示受 redaction/preview 约束（复用 Phase 2）。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。

## 10. Completion Notes

- **完成日期**：`<TBD-after-impl>`
- **改动文件**：`<TBD-after-impl>`
- **commit 列表**：`<TBD-after-impl>`
- **§9 Verification 结果**：
  - install: `<TBD-after-impl>`
  - typecheck: `<TBD-after-impl>`
  - unit-test: `<TBD-after-impl>`
- **剩余风险 / 未做项**：`<TBD-after-impl>`
- **下游 task 影响**：`<TBD-after-impl>`
