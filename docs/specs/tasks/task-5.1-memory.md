# Task `5.1`: `memory`

> ⚠️ **Status: Draft** — 含两类待处理项，**禁止进入实施阶段**。进入前：1) 填空 `<TBD-by-user>`；2) 审核 §6/§7/§9；3) Status 改 `Ready`。Agent 见 Draft 必须停下提示。详见 `docs/s2v/standard.md` §10.5.1。

**Status**: Draft

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `<TBD-by-user>`
**Related Phase**: Phase 5 (`docs/specs/phases/phase-5-memory-ops.md`)
**Dependencies**: Phase 2（task-2.1 security——破坏性操作二次确认/preview；task-2.2 observability）；task-1.4 store（operation record 持久化）

## 1. Background

MemoryOps 记忆治理闭环兑现次要指标"完成 ≥ 1 种 memory 治理操作"，覆盖记忆污染治理场景。本 task 实现 `internal/memory` + `console-web/features/memory`：按 agent scope 浏览、inspect、pin、deprecate、soft delete，破坏性操作二次确认，operation record 带 `schema_version` 持久化。

## 2. Goal

可按 agent scope 浏览 memory item、inspect memory source、pin/deprecate/soft delete（soft delete/deprecate 二次确认），memory operation record 持久化并带 `schema_version`，operation history 可见。

## 3. Scope

### In Scope
- `<TBD-by-user>`（建议：`internal/memory` 治理代理 + `features/memory` 页 + 二次确认 + operation record 持久化(schema_version) + operation history + 单测）

### Out Of Scope
- `<TBD-by-user>`（建议排除：hard delete（默认不开，需高级配置+再确认，待 Open Question 关闭）；真实 Core Adapter——见 Phase 7）

## 4. Users / Actors

- `<TBD-by-user>`：`<TBD-by-user>`

## 5. Behavior Contract

按 agent scope 列 memory（对齐 `MemoryItem` must-have 字段）；soft delete/deprecate 需二次确认令牌；operation record 写入带 `schema_version`；memory content preview 继承 redaction、受 preview 开关约束。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Implementation Phases Phase 5 验收 + §Technical Approach（`MemoryItem` must-have 字段 / 页面 IA MemoryOps）+ §Open Questions（Memory 治理数据策略）
- `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）+ `docs/decisions/adr-003-postgres-redis-persistence.md`（D3：schema_version）+ `docs/decisions/adr-005-secure-by-default.md`（D5：二次确认/preview）
- `docs/specs/tasks/task-2.1-security.md` + `docs/specs/tasks/task-1.4-store.md`（上游：安全收敛 + store）
- 对应 BDD：`test/features/memory.feature`

### 5.2 Imports
- `<TBD-by-user>`

### 5.3 函数签名
- `<TBD-by-user>`

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Implementation Phases · Phase 5 验收): 可按 agent scope 浏览 memory item（对齐 `MemoryItem` must-have 字段）
- [ ] **AC2** (PRD §Implementation Phases · Phase 5 验收): 可 inspect memory source（source_type / source_ref）
- [ ] **AC3** (PRD §Implementation Phases · Phase 5 验收): 可 pin / deprecate / soft delete memory
- [ ] **AC4** (PRD §Implementation Phases · Phase 5 验收 / §Decisions Log D5): soft delete / deprecate 操作必须二次确认；v1.0 delete 默认语义为 soft delete，hard delete 须高级配置显式开启并再次确认
- [ ] **AC5** (PRD §Implementation Phases · Phase 5 验收 / §Decisions Log D3): memory operation record 持久化并带 `schema_version`；operation history 可见
- [ ] **AC6** (PRD §Decisions Log D5 / §Technical Risks R3): memory content preview 继承 Core redaction，受 preview 开关约束

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-5.1.1 | TEST-5.1.1 | - | unit-test | Not Started |
| AC2 | SCEN-5.1.2 | TEST-5.1.2 | - | unit-test | Not Started |
| AC3 | SCEN-5.1.3 | TEST-5.1.3 | - | unit-test | Not Started |
| AC4 | SCEN-5.1.4 | TEST-5.1.4 | - | unit-test | Not Started |
| AC5 | SCEN-5.1.5 | TEST-5.1.5 | - | unit-test | Not Started |
| AC6 | SCEN-5.1.6 | TEST-5.1.6 | - | unit-test | Not Started |

## 8. Risks

- **R3**（敏感数据泄露面，中·高）：memory content preview 继承 redaction + preview 默认可关 + readonly。
- **关联 Open Question**（Memory 治理数据策略）：soft delete 可恢复性 / hard delete 是否允许——Ready 前与 Core owner/安全相关方确认；本 task 默认仅 soft delete。
- **R1 / R4 / R7**：经 Contract v1；Mock 贴 `MemoryItem` must-have 字段；字段缺失优雅降级。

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
