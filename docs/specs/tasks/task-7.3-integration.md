# Task `7.3`: `integration`

> ⚠️ **Status: Draft** — 含两类待处理项，**禁止进入实施阶段**。进入前：1) 填空 `<TBD-by-user>`；2) 审核 §6/§7/§9；3) Status 改 `Ready`。Agent 见 Draft 必须停下提示。详见 `docs/s2v/standard.md` §10.5.1。
>
> ⚠️ 本 task 是 Phase 7 / **全项目收口 task**——其完工/合并触发 `s2v_preflight_phase`（phase-7 §6 必须填实，C1 集成兜底唯一把关点）。

**Status**: Draft

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `<TBD-by-user>`
**Related Phase**: Phase 7 (`docs/specs/phases/phase-7-integration.md`)
**Dependencies**: task-7.1（真实 Adapter）, task-7.2（跨链路聚合/下钻）

## 1. Background

全项目集成兜底关：真实 Core 全链路、异常流、边界场景、docker compose 一键起、性能基准、主流程 <3min 端到端验收。直接验收 PRD 主指标与多数风险（R2/R3/R5/R6/R8）。

## 2. Goal

`docker compose up -d` 一键起核心服务；Core 不可达/任务失败/检索空结果三类异常流可演示；redaction & preview 关闭策略可演示；1000 条虚拟滚动 + 10k 日志增量加载通过基准；Search Lab BFF 额外开销 P95 < 300ms；主流程单 query 召回排查演示中 < 3min。

## 3. Scope

### In Scope
- `<TBD-by-user>`（建议：docker-compose 编排(console-web/console-api/PG/Redis/Core 配置) + 3 类异常流可复现脚本 + 边界场景验证 + 性能基准脚本 + 主流程计时验收 + 单测/集成）

### Out Of Scope
- `<TBD-by-user>`（建议排除：真实 Adapter 实现/conformance——task-7.1；跨链路聚合——task-7.2；v1.x 能力）

## 4. Users / Actors

- `<TBD-by-user>`：`<TBD-by-user>`

## 5. Behavior Contract

`docker compose up -d` 后健康检查通过；3 类异常流的 UI 行为（离线提示/失败明细/空·超时区分）；边界（虚拟滚动/大日志/redaction&preview 开关）；性能基准的测量与阈值判定（P95 < 300ms / 主流程 < 3min）。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Implementation Phases Phase 7 验收 + §Constraints（性能/发布）+ §User Flow（异常流/边界场景）+ §Success Metrics 主指标 + §Decisions Log D7
- `docs/decisions/adr-007-docker-compose-release.md`（D7）+ `docs/decisions/adr-005-secure-by-default.md`（D5：redaction/preview）+ `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）
- `docs/specs/tasks/task-7.1-coreadapter.md` + `docs/specs/tasks/task-7.2-observability.md`（上游）
- 对应 BDD：`test/features/integration.feature`

### 5.2 Imports
- `<TBD-by-user>`

### 5.3 函数签名
- `<TBD-by-user>`

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Implementation Phases · Phase 7 验收 / §Decisions Log D7): `docker compose up -d` 可一键启动核心服务（console-web/console-api/PostgreSQL/Redis + Core Server 或 Core Adapter 配置），健康检查通过
- [ ] **AC2** (PRD §Implementation Phases · Phase 7 验收 / §User Flow 异常流): Core 不可达 / 任务失败 / 检索空结果三类异常流可演示（分别给对应诊断而非泛化报错）
- [ ] **AC3** (PRD §Implementation Phases · Phase 7 验收 / §User Flow 边界场景 / §Decisions Log D5): redaction 与 preview 关闭策略可演示；source/memory/log 含敏感内容时不泄露
- [ ] **AC4** (PRD §Implementation Phases · Phase 7 验收 / §Technical Risks R6): Search Results 1000 条虚拟滚动与 Logs 10,000 行增量加载通过基准
- [ ] **AC5** (PRD §Implementation Phases · Phase 7 验收 / §Success Metrics 反指标 / R2): Search Lab BFF 额外开销 P95 < 300ms（不含 Core 检索耗时）
- [ ] **AC6** (PRD §Implementation Phases · Phase 7 验收 / §Success Metrics 主指标): 主流程单 query 召回排查能在演示中 < 3min 完成

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-7.3.1 | TEST-7.3.1 | - | unit-test | Not Started |
| AC2 | SCEN-7.3.2 | TEST-7.3.2 | - | unit-test | Not Started |
| AC3 | SCEN-7.3.3 | TEST-7.3.3 | - | unit-test | Not Started |
| AC4 | SCEN-7.3.4 | TEST-7.3.4 | - | unit-test | Not Started |
| AC5 | SCEN-7.3.5 | TEST-7.3.5 | - | unit-test | Not Started |
| AC6 | SCEN-7.3.6 | TEST-7.3.6 | - | unit-test | Not Started |

## 8. Risks

- 本 task 是多数风险的最终验证关：**R2**（性能）/ **R3**（敏感数据泄露）/ **R5**（任务状态一致性）/ **R6**（前端重数据内存）/ **R8**（认证 UX）。
- ⚠️ 本 task 完工触发 phase-7 §6 `s2v_preflight_phase`——phase-7 §6 端到端 smoke 必须由用户填实且全过，否则 BLOCK（全项目 C1 集成兜底）。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。
> ⚠️ 本 task 含 docker compose 一键起 / 性能基准 / 主流程计时等集成验收——用户 Ready 前可在 adapter 补 Build/Runtime smoke/Integration 命令（替换 `<...>` 占位后重跑步 5a 自检）并在本 §9 增列对应 key + §7 增 Integration/E2E Test 列；当前按 init.md 步 8 §9 规则仅列已填实的 install/typecheck/unit-test。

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
