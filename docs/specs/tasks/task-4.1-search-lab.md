# Task `4.1`: `search-lab`

> ⚠️ **Status: Draft** — 含两类待处理项，**禁止进入实施阶段**。进入前：1) 填空 `<TBD-by-user>`；2) 审核 §6/§7/§9；3) Status 改 `Ready`。Agent 见 Draft 必须停下提示。详见 `docs/s2v/standard.md` §10.5.1。

**Status**: Draft

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `<TBD-by-user>`
**Related Phase**: Phase 4 (`docs/specs/phases/phase-4-search-lab.md`)
**Dependencies**: Phase 2（task-2.1 security / task-2.2 observability）

## 1. Background

Search Lab 是 v1.0 核心 happy path，直接兑现主指标"单 query 召回排查 < 3min"。本 task（4.1）负责检索输入与基础结果可视化：query 输入、vector/keyword/hybrid 参数、top-k/score/source file/source chunk preview/citation。trace/rerank/虚拟滚动/基准在 task-4.2。

## 2. Goal

`console-web/features/search-lab` 可输入 query、选 vector/keyword/hybrid 参数，经 `console-api` + `coreadapter` Contract v1（可先用 Mock/CLI Adapter）返回 top-k，并可视化 score / source file / source chunk preview / citation。

## 3. Scope

### In Scope
- `<TBD-by-user>`（建议：Search Lab query 输入 + 参数配置 + top-k/score/source file/source chunk preview/citation 渲染 + 单测）

### Out Of Scope
- `<TBD-by-user>`（建议排除：retrieval trace / rerank 前后排名 / 1000 条虚拟滚动 / BFF 基准——见 task-4.2；真实 Core Adapter——见 Phase 7）

## 4. Users / Actors

- `<TBD-by-user>`：`<TBD-by-user>`

## 5. Behavior Contract

query + 参数 → SearchRequest；返回 SearchResult top-k（score/source_file_path/chunk_text_preview/citation）；source chunk preview 继承 redaction、受 preview 开关约束。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Implementation Phases Phase 4 验收 + §User Flow 主流程 + §Technical Approach（`SearchRequest`/`SearchResult`/`Citation` must-have 字段）+ §Success Metrics 主指标
- `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）+ `docs/decisions/adr-005-secure-by-default.md`（D5：preview/redaction）
- `docs/specs/tasks/task-2.1-security.md` + `docs/specs/tasks/task-1.2-coreadapter.md`（上游：安全收敛 + Contract v1）
- 对应 BDD：`test/features/search-lab.feature`

### 5.2 Imports
- `<TBD-by-user>`

### 5.3 函数签名
- `<TBD-by-user>`

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Implementation Phases · Phase 4 验收 / §User Flow 主流程): Search Lab 可输入 query 并发起检索
- [ ] **AC2** (PRD §Implementation Phases · Phase 4 验收): 支持 vector / keyword / hybrid 三种检索参数
- [ ] **AC3** (PRD §Implementation Phases · Phase 4 验收): 可展示 top-k 与每条结果的 score、source file、source chunk preview、citation
- [ ] **AC4** (PRD §Decisions Log D5 / §User Flow 边界场景): source chunk preview 继承 Core redaction，且受 preview 开关约束（关闭时不显示敏感正文）
- [ ] **AC5** (PRD §Decisions Log D1): 检索经 `console-api` + `coreadapter` Contract v1（可先用 Mock/CLI Adapter），前端不直连 Core

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-4.1.1 | TEST-4.1.1 | - | unit-test | Not Started |
| AC2 | SCEN-4.1.2 | TEST-4.1.2 | - | unit-test | Not Started |
| AC3 | SCEN-4.1.3 | TEST-4.1.3 | - | unit-test | Not Started |
| AC4 | SCEN-4.1.4 | TEST-4.1.4 | - | unit-test | Not Started |
| AC5 | SCEN-4.1.5 | TEST-4.1.5 | - | unit-test | Not Started |

## 8. Risks

- **R7**（Core 可视化字段不足，中·高）：`SearchResult`/`Citation` must-have 字段缺失须优雅降级 + 标注"Core 未提供"。
- **R3**：source chunk preview 含敏感内容，继承 redaction + preview 开关。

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
