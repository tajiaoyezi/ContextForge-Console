# Task `7.1`: `coreadapter`

> ⚠️ **Status: Draft** — 含两类待处理项，**禁止进入实施阶段**。进入前：1) 填空 `<TBD-by-user>`；2) 审核 §6/§7/§9；3) Status 改 `Ready`。Agent 见 Draft 必须停下提示。详见 `docs/s2v/standard.md` §10.5.1。

**Status**: Draft

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `<TBD-by-user>`
**Related Phase**: Phase 7 (`docs/specs/phases/phase-7-integration.md`)
**Dependencies**: Phase 3, 4, 5, 6（四 feature 域 merge 后接真实 Core）；task-1.2（Contract v1 接口 + Mock）

## 1. Background

Phase 1-6 基于 `coreadapter` Contract v1（Mock/CLI）开发。本 task 补全或替换为真实 HTTP/gRPC Adapter，并建立 conformance test suite——Mock 与真实 Adapter 均须通过同一契约测试，是 R1/R4 风险的最终验证关。

## 2. Goal

`internal/coreadapter` 提供真实 HTTP/gRPC Adapter（替换/补全 Mock）；Mock 与真实 HTTP/gRPC Adapter 均通过 conformance test suite（同一 Contract v1 must-have 字段与行为契约）。

## 3. Scope

### In Scope
- `<TBD-by-user>`（建议：真实 HTTP Adapter + gRPC Adapter 实现 + conformance test suite（对 Mock + 真实均跑）+ 单测）

### Out Of Scope
- `<TBD-by-user>`（建议排除：跨链路聚合/回答下钻——见 task-7.2；docker compose/异常流/性能验收——见 task-7.3）

## 4. Users / Actors

- `<TBD-by-user>`：`<TBD-by-user>`

## 5. Behavior Contract

真实 HTTP/gRPC Adapter 实现 Contract v1 接口（错误码/分页/超时/字段语义）；conformance suite 对任一 Adapter 实现断言同一行为契约。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Decisions Log D8 + §Constraints 兼容性 + §Technical Approach（Contract v1 字段分级 / must-have 字段）+ §Open Questions（Core 连接认证方式）
- `docs/decisions/adr-008-contract-v1-adapters.md`（D8）+ `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）
- `docs/specs/tasks/task-1.2-coreadapter.md`（上游：Contract v1 接口 + Mock，同 module）
- 对应 BDD：`test/features/coreadapter.feature`（追加本 task 场景）

### 5.2 Imports
- `<TBD-by-user>`

### 5.3 函数签名
- `<TBD-by-user>`

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Implementation Phases · Phase 7 验收 / §Decisions Log D8): 补全或替换为真实 HTTP Adapter 与 gRPC Adapter，实现 Contract v1 接口
- [ ] **AC2** (PRD §Implementation Phases · Phase 7 验收 / §Technical Risks R4): Mock Adapter 与真实 HTTP/gRPC Adapter 均通过同一 conformance test suite（错误码/分页/超时/字段语义一致）
- [ ] **AC3** (PRD §Technical Risks R1 / §Decisions Log D8): Contract 破坏性变更走 Contract v2，不强升 v1（adapter 层吸收变更）
- [ ] **AC4** (PRD §Open Questions「Core 连接认证方式」): 真实 Core HTTP/gRPC 连接认证方式（token/mTLS/API key 或本地可信网络）已确认并实现（Ready 前须关闭该 Open Question）
- [ ] **AC5** (PRD §Decisions Log D1 / §Constraints 兼容性): 不直接读取 Core 内部数据库/索引文件/未版本化 schema，仅经 Contract v1

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-7.1.1 | TEST-7.1.1 | - | unit-test | Not Started |
| AC2 | SCEN-7.1.2 | TEST-7.1.2 | - | unit-test | Not Started |
| AC3 | SCEN-7.1.3 | TEST-7.1.3 | - | unit-test | Not Started |
| AC4 | SCEN-7.1.4 | TEST-7.1.4 | - | unit-test | Not Started |
| AC5 | SCEN-7.1.5 | TEST-7.1.5 | - | unit-test | Not Started |

## 8. Risks

- **R1**（Contract v1 漂移，高·高）+ **R4**（Mock 与真实 Adapter 漂移，中·中）：本 task 是这两风险的最终验证关——conformance suite 同跑 Mock + 真实。
- **关联 Open Question**（Core 连接认证方式）：Ready 前必须确认。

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
