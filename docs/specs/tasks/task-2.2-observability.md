# Task `2.2`: `observability`

> ⚠️ **Status: Draft** — 含两类待处理项，**禁止进入实施阶段**。进入前：1) 填空 `<TBD-by-user>`；2) 审核 §6/§7/§9；3) Status 改 `Ready`。Agent 见 Draft 必须停下提示。详见 `docs/s2v/standard.md` §10.5.1。

**Status**: Draft

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `<TBD-by-user>`
**Related Phase**: Phase 2 (`docs/specs/phases/phase-2-platform-baseline.md`)
**Dependencies**: Phase 1（task-1.2 coreadapter / task-1.3 console-api）；task-2.1（安全收敛——SSE 端点受 token 约束）

## 1. Background

D4 决策：v1.0 实时推送用 SSE。Phase 2 需建立 SSE 推送基础设施 + Core 健康检查，作为后续所有实时进度/日志/状态（Phase 3 任务进度、Phase 7 跨链路聚合）的地基；Core 健康检查是 R1/R5 异常流的前置依赖。

## 2. Goal

`console-api/internal/observability` 提供 SSE 推送基础设施（连接建立 + 事件分发，可接收 mock event）+ Core 健康检查；前端 Core health 页能展示连接状态、最近成功连接时间、错误原因。

## 3. Scope

### In Scope
- `<TBD-by-user>`（建议：`internal/observability` SSE hub + Core health 探测 + 前端 Core health 页骨架 + 单测）

### Out Of Scope
- `<TBD-by-user>`（建议排除：跨 5 链路聚合 + 回答下钻——见 Phase 7 task-7.2；具体 feature 事件源——见对应 phase）

## 4. Users / Actors

- `<TBD-by-user>`：`<TBD-by-user>`

## 5. Behavior Contract

SSE 连接建立/断开/重连；事件分发契约（event_type/severity/source/timestamp 等，对齐 `ObservabilityEvent` must-have 字段）；Core 健康检查的在线/离线/最近成功连接时间/错误原因输出。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Decisions Log D4 + §Technical Approach（ObservabilityEvent / CoreHealth must-have 字段）+ §User Flow 异常流（Core 不可达）
- `docs/decisions/adr-004-rest-openapi-sse.md`（D4 协议接口：SSE）
- `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1：健康检查经 adapter 探 Core）
- `docs/specs/tasks/task-1.2-coreadapter.md` + `docs/specs/tasks/task-2.1-security.md`（上游：Contract v1 + 安全收敛）
- 对应 BDD：`test/features/observability.feature`

### 5.2 Imports
- `<TBD-by-user>`

### 5.3 函数签名
- `<TBD-by-user>`

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Decisions Log D4 / Phase 2 验收): SSE 连接可建立并接收 mock event（事件结构对齐 `ObservabilityEvent` must-have 字段）
- [ ] **AC2** (PRD §Implementation Phases · Phase 2 验收 / §User Flow 异常流): Core health 页能展示连接状态、最近成功连接时间、错误原因
- [ ] **AC3** (PRD §User Flow 异常流): Core 不可达时健康检查标记离线并保留最近成功连接时间 + 重试入口（已缓存只读数据仍可浏览）
- [ ] **AC4** (PRD §Decisions Log D4): 实时通道为 SSE（单向服务端推送），非 WebSocket（v1.0 默认协议）
- [ ] **AC5** (PRD §Decisions Log D1): 健康检查经 `internal/coreadapter` 探测 Core，不直连 Core 内部

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-2.2.1 | TEST-2.2.1 | - | unit-test | Not Started |
| AC2 | SCEN-2.2.2 | TEST-2.2.2 | - | unit-test | Not Started |
| AC3 | SCEN-2.2.3 | TEST-2.2.3 | - | unit-test | Not Started |
| AC4 | SCEN-2.2.4 | TEST-2.2.4 | - | unit-test | Not Started |
| AC5 | SCEN-2.2.5 | TEST-2.2.5 | - | unit-test | Not Started |

## 8. Risks

- **R1 / R5**（Contract 漂移 / 任务状态一致性）：健康检查是 reconcile 与异常流的前置；事件结构贴 must-have 字段。
- **R7**（Core 可视化字段不足）：`ObservabilityEvent` / `CoreHealth` 字段缺失须优雅降级 + 标注"Core 未提供"。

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
