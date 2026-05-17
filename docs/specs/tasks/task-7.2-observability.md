# Task `7.2`: `observability`

> ⚠️ **Status: Draft** — 含两类待处理项，**禁止进入实施阶段**。进入前：1) 填空 `<TBD-by-user>`；2) 审核 §6/§7/§9；3) Status 改 `Ready`。Agent 见 Draft 必须停下提示。详见 `docs/s2v/standard.md` §10.5.1。

**Status**: Draft

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `<TBD-by-user>`
**Related Phase**: Phase 7 (`docs/specs/phases/phase-7-integration.md`)
**Dependencies**: task-7.1（真实 Adapter）；Phase 3/4/5/6（各域遥测事件源）；task-2.2（SSE 基础设施，同 module）

## 1. Background

承接 task-2.2 的 SSE/health 基础设施，本 task 完成跨 5 链路（索引/检索/MemoryOps/Eval/Agent 集成）可观测聚合 + 从某次 Agent 回答下钻到 retrieval trace / citation / source chunk——兑现"Agent 答错时 1 分钟内下钻"的核心价值。

## 2. Goal

可观测面板聚合 Core 在 5 条链路的状态/错误日志/性能指标（经 SSE 实时推送）；用户能从某次 Agent 回答下钻到对应 retrieval trace / citation / source chunk。

## 3. Scope

### In Scope
- `<TBD-by-user>`（建议：跨 5 链路事件聚合 + 回答→trace/citation/chunk 下钻 UI + 错误日志/性能指标面板 + 单测）

### Out Of Scope
- `<TBD-by-user>`（建议排除：SSE 基础设施/Core health——已在 task-2.2；docker compose/异常流/性能基准——见 task-7.3）

## 4. Users / Actors

- `<TBD-by-user>`：`<TBD-by-user>`

## 5. Behavior Contract

5 链路事件聚合视图；从回答 ID 下钻到关联 `RetrievalTrace`/`Citation`/`SourceChunk`（经 trace_id/job_id 关联）；错误日志与性能指标展示对齐 must-have 字段。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Core Capabilities 能力 5 + §Vision（1 分钟下钻）+ §Technical Approach（ObservabilityEvent / RetrievalTrace / Citation / SourceChunk must-have 字段）
- `docs/decisions/adr-004-rest-openapi-sse.md`（D4：SSE）+ `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）
- `docs/specs/tasks/task-2.2-observability.md`（上游：SSE/health 基础设施，同 module）+ `docs/specs/tasks/task-7.1-coreadapter.md`（真实 Adapter）
- 对应 BDD：`test/features/observability.feature`（追加本 task 场景）

### 5.2 Imports
- `<TBD-by-user>`

### 5.3 函数签名
- `<TBD-by-user>`

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Core Capabilities 能力 5): 可观测面板聚合 Core 在索引/检索/MemoryOps/Eval/Agent 集成 5 条链路的状态、错误日志、性能指标
- [ ] **AC2** (PRD §Core Capabilities 能力 5 / §Vision): 可从某次 Agent 回答下钻到对应 retrieval trace / citation / source chunk（经 trace_id/job_id 关联）
- [ ] **AC3** (PRD §Decisions Log D4): 聚合事件经 SSE 实时推送（延迟符合 PRD §Constraints 推送 P95 < 1s 目标，最终基准在 task-7.3）
- [ ] **AC4** (PRD §Technical Risks R7): retrieval trace / citation / chunk offset 等字段缺失时优雅降级 + 明确标注"Core 未提供"
- [ ] **AC5** (PRD §Decisions Log D1): 遥测/trace 数据经 `coreadapter` Contract v1，不绕过 adapter 直连 Core 内部

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-7.2.1 | TEST-7.2.1 | - | unit-test | Not Started |
| AC2 | SCEN-7.2.2 | TEST-7.2.2 | - | unit-test | Not Started |
| AC3 | SCEN-7.2.3 | TEST-7.2.3 | - | unit-test | Not Started |
| AC4 | SCEN-7.2.4 | TEST-7.2.4 | - | unit-test | Not Started |
| AC5 | SCEN-7.2.5 | TEST-7.2.5 | - | unit-test | Not Started |

## 8. Risks

- **R7**（Core 可视化字段不足，中·高）：下钻依赖 `RetrievalTrace`/`Citation`/`SourceChunk` 跨对象关联字段（trace_id 等）；缺失须优雅降级 + 标注。
- **R1 / R4**：真实 Core 下字段语义最终核对。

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
