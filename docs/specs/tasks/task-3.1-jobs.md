# Task `3.1`: `jobs`

> ⚠️ **Status: Draft** — 含两类待处理项，**禁止进入实施阶段**。进入前：1) 填空 `<TBD-by-user>`；2) 审核 §6/§7/§9；3) Status 改 `Ready`。Agent 见 Draft 必须停下提示。详见 `docs/s2v/standard.md` §10.5.1。

**Status**: Draft

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `<TBD-by-user>`
**Related Phase**: Phase 3 (`docs/specs/phases/phase-3-workspace-index.md`)
**Dependencies**: Phase 2（task-2.1 security / task-2.2 observability——任务进度经 SSE 推送）

## 1. Background

索引任务编排是"索引排障"场景核心，且 `IndexJob.trigger_source` 是次要指标"本地索引任务经 Console 触发占比 ≥ 80%"的统计依据。本 task 实现 `internal/jobs` 状态机，经 `coreadapter` Contract v1（可先用 Mock/CLI Adapter）触发与监控索引任务。

## 2. Goal

`console-api/internal/jobs` 提供索引任务状态机：创建/取消/进度跟踪/失败重试，记录 `trigger_source`，经 SSE 推送 parse/chunk/embed/index 阶段进度与失败文件/错误明细。

## 3. Scope

### In Scope
- `<TBD-by-user>`（建议：`internal/jobs` 状态机 + trigger_source 埋点 + 阶段进度/失败文件 SSE 事件 + 取消/重试 + 单测）

### Out Of Scope
- `<TBD-by-user>`（建议排除：workspace 连接 UI——见 task-3.2；真实 Core Adapter——见 Phase 7）

## 4. Users / Actors

- `<TBD-by-user>`：`<TBD-by-user>`

## 5. Behavior Contract

Job 状态机 queued→running→succeeded/failed/cancelled；进度/失败事件经 SSE；以 Core 为权威源 + reconcile/心跳/TTL（R5）。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Implementation Phases Phase 3 验收 + §Technical Approach（`IndexJob` must-have 字段）+ §Success Metrics（trigger_source 触发率）
- `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）+ `docs/decisions/adr-008-contract-v1-adapters.md`（D8）
- `docs/specs/tasks/task-2.2-observability.md`（上游：SSE 基础设施）+ `docs/specs/tasks/task-1.2-coreadapter.md`（Contract v1）
- 对应 BDD：`test/features/jobs.feature`

### 5.2 Imports
- `<TBD-by-user>`

### 5.3 函数签名
- `<TBD-by-user>`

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
| AC1 | SCEN-3.1.1 | TEST-3.1.1 | - | unit-test | Not Started |
| AC2 | SCEN-3.1.2 | TEST-3.1.2 | - | unit-test | Not Started |
| AC3 | SCEN-3.1.3 | TEST-3.1.3 | - | unit-test | Not Started |
| AC4 | SCEN-3.1.4 | TEST-3.1.4 | - | unit-test | Not Started |
| AC5 | SCEN-3.1.5 | TEST-3.1.5 | - | unit-test | Not Started |
| AC6 | SCEN-3.1.6 | TEST-3.1.6 | - | unit-test | Not Started |

## 8. Risks

- **R5**（任务编排与状态一致性，中·中）：本 task 核心风险——Core 权威源 + reconcile + 心跳/TTL。
- **R1 / R4 / R7**：经 Contract v1；Mock 贴 `IndexJob` must-have 字段；阶段进度/失败字段缺失须优雅降级。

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
