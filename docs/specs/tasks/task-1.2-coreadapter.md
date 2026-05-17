# Task `1.2`: `coreadapter`

> ⚠️ **Status: Draft** — 此 spec 含两类待处理项，**禁止进入实施阶段**。
>
> 进入实施前必做：1) 填空所有 `<TBD-by-user>`（§3 / §4 / §5.2 / §5.3）；2) 审核 init 推导的 §6 AC / §7 / §9，发现偏差直接改内容；3) Status 改 `Ready`。
> Agent 检测到 `Status: Draft` 必须主动停下并提示用户。详见 `docs/s2v/standard.md` §10.5.1。

**Status**: Draft

> Allowed values: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `<TBD-by-user>`
**Related Phase**: Phase 1 (`docs/specs/phases/phase-1-foundation.md`)
**Dependencies**: task-1.1（聚合脚本，验证依赖）

## 1. Background

Console 是 Core 之上的控制平面，所有 Core 操作只经版本化 Core Integration Contract v1 + `console-api/internal/coreadapter`（D1）。本 task 定义 Contract v1 接口与 **Mock Adapter**——它是 D6 决策的 Core 替身，让 Phase 3/4/5/6 在无真实 Core 时并行开发与回归（反指标"不绑死 Core 内部实现"的落地前提）。

## 2. Goal

`internal/coreadapter` 暴露 Contract v1 接口；Mock Adapter 实现该接口，可返回 workspace / search / memory / eval 假数据；Contract v1 must-have 字段清单首版落库并被 Mock 单测覆盖。feature 模块只能经此 adapter 访问 Core（无绕过）。

## 3. Scope

### In Scope
- `<TBD-by-user>`（建议：`internal/coreadapter` 接口定义 + Mock Adapter + Contract v1 must-have 字段类型 + 单测）

### Out Of Scope
- `<TBD-by-user>`（建议排除：真实 HTTP/gRPC/CLI Adapter 实现——见 Phase 7 / 各 feature phase）

## 4. Users / Actors

- `<TBD-by-user>`：`<TBD-by-user>`

## 5. Behavior Contract

Contract v1 接口（Workspace/IndexJob/SearchRequest/SearchResult/RetrievalTrace/SourceChunk/Citation/MemoryItem/EvalRun/ObservabilityEvent + CoreHealth/AgentScope）的方法签名与 must-have 字段；Mock Adapter 返回符合 schema 的确定性假数据。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Technical Approach「Core Integration Contract v1 字段分级」+「Contract v1 must-have 字段」（单一事实源）
- `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1 架构：唯一边界，禁绕过）
- `docs/decisions/adr-008-contract-v1-adapters.md`（D8 兼容性：锚定 Contract v1 + 四 Adapter 形态）
- `docs/specs/tasks/task-1.1-tooling.md`（聚合脚本，验证依赖）
- 对应 BDD：`test/features/coreadapter.feature`

### 5.2 Imports
- `<TBD-by-user>`

### 5.3 函数签名
- `<TBD-by-user>`（Contract v1 接口方法签名骨架——Ready 前用户依据 PRD must-have 字段填实）

## 6. Acceptance Criteria

<!-- 渲染规则（模式 A：完整给值 + PRD 引用标注）：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Technical Approach「Contract v1 must-have 字段」): `internal/coreadapter` 定义 Contract v1 接口，覆盖 Workspace / IndexJob / SearchRequest / SearchResult / RetrievalTrace / SourceChunk / Citation / MemoryItem / EvalRun / ObservabilityEvent 的 must-have 字段
- [ ] **AC2** (PRD §Implementation Phases · Phase 1 验收): Mock Adapter 实现该接口，可返回 workspace / search / memory / eval 的确定性假数据
- [ ] **AC3** (PRD §Decisions Log D1 / §Technical Approach 关键模块边界): `coreadapter` 是 Console↔Core 唯一边界；提供接口契约使 feature 模块无需也无法绕过 adapter 直连 Core 内部存储或未版本化 API
- [ ] **AC4** (PRD §Technical Approach「Contract v1 字段分级」): must-have 字段缺失时接口可表达"Core 未提供必需字段"（为 R7 优雅降级 + 健康检查提示留契约位）
- [ ] **AC5** (PRD §Decisions Log D8): Contract 显式带版本标识（v1），为破坏性变更走 Contract v2 不强升留扩展点

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-1.2.1 | TEST-1.2.1 | - | unit-test | Not Started |
| AC2 | SCEN-1.2.2 | TEST-1.2.2 | - | unit-test | Not Started |
| AC3 | SCEN-1.2.3 | TEST-1.2.3 | - | unit-test | Not Started |
| AC4 | SCEN-1.2.4 | TEST-1.2.4 | - | unit-test | Not Started |
| AC5 | SCEN-1.2.5 | TEST-1.2.5 | - | unit-test | Not Started |

## 8. Risks

- **R1**（Contract v1 未冻结/漂移，高·高）：本 task 首版即"契约金标准"，须显式版本化 + 契约测试守门。
- **R4**（Mock 与真实 Adapter 漂移，中·中）：Mock 须严格贴 must-have 字段 schema，为 Phase 7 conformance test 留接口。
- **R7**（Core 可视化字段不足，中·高）：接口须能表达字段缺失语义。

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
