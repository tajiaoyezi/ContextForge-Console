# Task `1.3`: `console-api`

> ⚠️ **Status: Draft** — 含两类待处理项，**禁止进入实施阶段**。进入前：1) 填空 `<TBD-by-user>`；2) 审核 §6/§7/§9；3) Status 改 `Ready`。Agent 见 Draft 必须停下提示。详见 `docs/s2v/standard.md` §10.5.1。

**Status**: Draft

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `<TBD-by-user>`
**Related Phase**: Phase 1 (`docs/specs/phases/phase-1-foundation.md`)
**Dependencies**: task-1.1, task-1.2（聚合脚本 + coreadapter 接口）

## 1. Background

Console BFF（D2：Go + Gin + OpenAPI）是前端与 Core 之间的编排层。Phase 1 需要它的可运行骨架——`/healthz` 可访问、OpenAPI 文档可生成——以打通 `console-web ↔ console-api ↔ Mock Core` 空链路。`go.mod` 位于 `console-api/`（非仓库根）。

## 2. Goal

`console-api/` 是可启动的 Gin 服务：`/healthz` 返回健康状态、OpenAPI 文档可生成、经 `internal/coreadapter`（Mock）可代理一条最小读路径，证明 BFF 编排骨架成立。

## 3. Scope

### In Scope
- `<TBD-by-user>`（建议：`console-api/cmd/console-api` 入口 + Gin 路由骨架 + `/healthz` + OpenAPI 生成 + 经 Mock adapter 的最小读端点）

### Out Of Scope
- `<TBD-by-user>`（建议排除：安全收敛——见 Phase 2；具体 feature 端点——见 Phase 3-6）

## 4. Users / Actors

- `<TBD-by-user>`：`<TBD-by-user>`

## 5. Behavior Contract

`/healthz` 的响应契约；OpenAPI 文档端点；BFF 经 `coreadapter` 调 Mock 的请求/响应编排（不重处理）。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Technical Approach（项目类型 / 技术栈 / 数据流 / 页面 IA）
- `docs/decisions/adr-002-frontend-go-stack.md`（D2 依赖：后端 Go+Gin+OpenAPI）
- `docs/decisions/adr-004-rest-openapi-sse.md`（D4 协议接口：REST + OpenAPI）
- `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1：经 adapter 调 Core）
- `docs/specs/tasks/task-1.2-coreadapter.md`（上游：Contract v1 接口 + Mock）
- 对应 BDD：`test/features/console-api.feature`

### 5.2 Imports
- `<TBD-by-user>`

### 5.3 函数签名
- `<TBD-by-user>`

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Implementation Phases · Phase 1 验收): `console-api` 启动后 `/healthz` 可访问并返回健康状态
- [ ] **AC2** (PRD §Implementation Phases · Phase 1 验收): OpenAPI 文档可生成（D4：REST + OpenAPI 契约）
- [ ] **AC3** (PRD §Decisions Log D1 / §Technical Approach 数据流): BFF 经 `internal/coreadapter`（Mock）代理至少一条最小读路径，证明 `console-web → console-api → coreadapter → (Mock) Core` 空链路连通
- [ ] **AC4** (PRD §Decisions Log D2 / §Technical Approach): 后端为 Go + Gin；`go.mod` 位于 `console-api/`（非仓库根），与 adapter §Source areas 一致
- [ ] **AC5** (PRD §Decisions Log D1 反指标): BFF 仅编排不重处理（不实现 Core 算法），所有 Core 调用经 adapter

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-1.3.1 | TEST-1.3.1 | - | unit-test | Not Started |
| AC2 | SCEN-1.3.2 | TEST-1.3.2 | - | unit-test | Not Started |
| AC3 | SCEN-1.3.3 | TEST-1.3.3 | - | unit-test | Not Started |
| AC4 | SCEN-1.3.4 | TEST-1.3.4 | - | unit-test | Not Started |
| AC5 | SCEN-1.3.5 | TEST-1.3.5 | - | unit-test | Not Started |

## 8. Risks

- **R1 / R4**：BFF 调用经 Contract v1 + Mock；Mock 行为须贴 must-have 字段。
- **关联反指标**：BFF 额外开销不得无限膨胀（Search Lab P95 < 300ms 上限——Phase 4 起基准）。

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
