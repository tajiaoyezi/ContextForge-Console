# Task `6.1`: `eval`

> ⚠️ **Status: Draft** — 含两类待处理项，**禁止进入实施阶段**。进入前：1) 填空 `<TBD-by-user>`；2) 审核 §6/§7/§9；3) Status 改 `Ready`。Agent 见 Draft 必须停下提示。详见 `docs/s2v/standard.md` §10.5.1。

**Status**: Draft

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `<TBD-by-user>`
**Related Phase**: Phase 6 (`docs/specs/phases/phase-6-eval-reports.md`)
**Dependencies**: Phase 2（task-2.2 observability——eval run 进度 SSE）；task-1.4 store（eval run 持久化）

## 1. Background

Eval 回归对比兑现次要指标"保留/打开/对比最近 ≥ 5 次 eval run + 查看指标变化和用例级 diff"，是检索质量迭代的量化闭环。本 task 实现 `internal/eval` + `console-web/features/eval`。

## 2. Goal

可触发 eval run、持久化 eval run metadata 和 case result（带 `schema_version`）、展示 recall@k/precision 或 Core Eval 定义的指标、默认保留并对比最近 5 次 run（N 可配置）、展示用例级 diff 和失败 query。

## 3. Scope

### In Scope
- `<TBD-by-user>`（建议：`internal/eval` run 触发/持久化(schema_version)/最近 N 对比 + `features/eval` 页 + 用例级 diff/失败 query 展示 + 单测）

### Out Of Scope
- `<TBD-by-user>`（建议排除：Core Eval 算法本身（Core 提供）；真实 Core Adapter——见 Phase 7）

## 4. Users / Actors

- `<TBD-by-user>`：`<TBD-by-user>`

## 5. Behavior Contract

eval run 触发→持久化（`EvalRun` must-have 字段 + `schema_version`）；最近 N（默认 5，可配置）对比；指标变化 + 用例级 diff + 失败 query 展示契约。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Implementation Phases Phase 6 验收 + §Technical Approach（`EvalRun` must-have 字段 / 页面 IA Eval Reports）+ §Open Questions（Eval 指标口径）
- `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）+ `docs/decisions/adr-003-postgres-redis-persistence.md`（D3：schema_version / 保留对比历史）
- `docs/specs/tasks/task-1.4-store.md` + `docs/specs/tasks/task-2.2-observability.md`（上游：store + SSE）
- 对应 BDD：`test/features/eval.feature`

### 5.2 Imports
- `<TBD-by-user>`

### 5.3 函数签名
- `<TBD-by-user>`

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Implementation Phases · Phase 6 验收): 可触发 eval run
- [ ] **AC2** (PRD §Implementation Phases · Phase 6 验收 / §Decisions Log D3): 可持久化 eval run metadata 和 case result，记录带 `schema_version`
- [ ] **AC3** (PRD §Implementation Phases · Phase 6 验收): 可展示 recall@k / precision 或 Core Eval 定义的指标
- [ ] **AC4** (PRD §Implementation Phases · Phase 6 验收 / §Success Metrics 次要指标): 默认可保留并对比最近 5 次 run（N 值可配置，默认 5）
- [ ] **AC5** (PRD §Implementation Phases · Phase 6 验收): 可展示用例级 diff 和失败 query
- [ ] **AC6** (PRD §Decisions Log D1): eval 经 `coreadapter` Contract v1（可先用 Mock/CLI Adapter），不绕过 adapter

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-6.1.1 | TEST-6.1.1 | - | unit-test | Not Started |
| AC2 | SCEN-6.1.2 | TEST-6.1.2 | - | unit-test | Not Started |
| AC3 | SCEN-6.1.3 | TEST-6.1.3 | - | unit-test | Not Started |
| AC4 | SCEN-6.1.4 | TEST-6.1.4 | - | unit-test | Not Started |
| AC5 | SCEN-6.1.5 | TEST-6.1.5 | - | unit-test | Not Started |
| AC6 | SCEN-6.1.6 | TEST-6.1.6 | - | unit-test | Not Started |

## 8. Risks

- **关联 Open Question**（Eval 指标口径）：recall@k/precision/自定义由 Core Eval 定义，N 值（默认 5）与用例级 diff 粒度——Ready 前与 Core owner 确认。
- **R1 / R4 / R7**：经 Contract v1；Mock 须产出可对比多 run；`EvalRun` 字段缺失优雅降级。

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
