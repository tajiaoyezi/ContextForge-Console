# Task `4.2`: `search-lab`

> ⚠️ **Status: Draft** — 含两类待处理项，**禁止进入实施阶段**。进入前：1) 填空 `<TBD-by-user>`；2) 审核 §6/§7/§9；3) Status 改 `Ready`。Agent 见 Draft 必须停下提示。详见 `docs/s2v/standard.md` §10.5.1。

**Status**: Draft

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `<TBD-by-user>`
**Related Phase**: Phase 4 (`docs/specs/phases/phase-4-search-lab.md`)
**Dependencies**: task-4.1（search-lab 基础检索与结果可视化）

## 1. Background

承接 task-4.1，本 task（4.2）完成 Search Lab 的 retrieval trace + rerank 前后排名可视化、1000 条结果虚拟滚动、Search Lab BFF 额外开销基准——直接关联主指标 <3min 与风险 R2/R6，并为 Phase 7 性能验收提供基线。

## 2. Goal

Search Lab 可展示 retrieval trace 与 rerank 前后排名；1000 条 mock result 虚拟滚动不卡；产出并记录 Search Lab BFF 额外开销基准（为 Phase 7 P95 < 300ms 验收提供基线）。

## 3. Scope

### In Scope
- `<TBD-by-user>`（建议：Trace Viewer + rerank 前后排名展示 + 1000 条虚拟滚动 + BFF 额外开销基准埋点/记录 + 单测）

### Out Of Scope
- `<TBD-by-user>`（建议排除：基础 query/score/citation——见 task-4.1；真实 Core 性能验收——见 Phase 7）

## 4. Users / Actors

- `<TBD-by-user>`：`<TBD-by-user>`

## 5. Behavior Contract

retrieval trace 展示对齐 `RetrievalTrace` must-have 字段；rerank 前后排名来自 `SearchResult.rank_before_rerank/rank_after_rerank`；1000 条虚拟滚动帧率达标；BFF 额外开销基准记录方式。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Implementation Phases Phase 4 验收 + §Technical Approach（`RetrievalTrace`/`SearchResult` rerank 字段）+ §Success Metrics（主指标 / 反指标 BFF P95 300ms）
- `docs/decisions/adr-002-frontend-go-stack.md`（D2：Monaco/虚拟化）+ `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）
- `docs/specs/tasks/task-4.1-search-lab.md`（上游：同 module 基础检索）
- 对应 BDD：`test/features/search-lab.feature`（追加本 task 场景）

### 5.2 Imports
- `<TBD-by-user>`

### 5.3 函数签名
- `<TBD-by-user>`

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Implementation Phases · Phase 4 验收): 可展示 retrieval trace（对齐 `RetrievalTrace` must-have 字段：candidate/rerank steps/scope filter/final context）
- [ ] **AC2** (PRD §Implementation Phases · Phase 4 验收): 可展示 rerank 前后排名（`rank_before_rerank` / `rank_after_rerank`）
- [ ] **AC3** (PRD §Implementation Phases · Phase 4 验收 / §Technical Risks R6): 1000 条 mock result 虚拟滚动不卡（Monaco 实例复用/按需销毁，trace 分段加载）
- [ ] **AC4** (PRD §Implementation Phases · Phase 4 验收 / §Success Metrics 反指标 / R2): Search Lab BFF 额外开销有基准记录（为 Phase 7 P95 < 300ms 验收提供基线；BFF 仅编排不重处理）
- [ ] **AC5** (PRD §Decisions Log D1): trace/rerank 数据经 `coreadapter` Contract v1（可先用 Mock/CLI Adapter）

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-4.2.1 | TEST-4.2.1 | - | unit-test | Not Started |
| AC2 | SCEN-4.2.2 | TEST-4.2.2 | - | unit-test | Not Started |
| AC3 | SCEN-4.2.3 | TEST-4.2.3 | - | unit-test | Not Started |
| AC4 | SCEN-4.2.4 | TEST-4.2.4 | - | unit-test | Not Started |
| AC5 | SCEN-4.2.5 | TEST-4.2.5 | - | unit-test | Not Started |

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

- **完成日期**：`<TBD-after-impl>`
- **改动文件**：`<TBD-after-impl>`
- **commit 列表**：`<TBD-after-impl>`
- **§9 Verification 结果**：
  - install: `<TBD-after-impl>`
  - typecheck: `<TBD-after-impl>`
  - unit-test: `<TBD-after-impl>`
- **剩余风险 / 未做项**：`<TBD-after-impl>`
- **下游 task 影响**：`<TBD-after-impl>`
