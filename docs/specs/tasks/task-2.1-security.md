# Task `2.1`: `security`

> ⚠️ **Status: Draft** — 含两类待处理项，**禁止进入实施阶段**。进入前：1) 填空 `<TBD-by-user>`；2) 审核 §6/§7/§9；3) Status 改 `Ready`。Agent 见 Draft 必须停下提示。详见 `docs/s2v/standard.md` §10.5.1。

**Status**: Draft

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `<TBD-by-user>`
**Related Phase**: Phase 2 (`docs/specs/phases/phase-2-platform-baseline.md`)
**Dependencies**: Phase 1（task-1.2 coreadapter / task-1.3 console-api / task-1.4 store）

## 1. Background

D5 决策：安全默认收敛（secure-by-default）。Console 可视化读取 source chunk/memory/log，默认开放即数据泄露面（R3）。反指标明确"安全默认收敛不得为易用性默认关闭"。本 task 落地 `internal/security` 横切层，是 Phase 3-6 所有 feature 的安全前提。

## 2. Goal

`console-api/internal/security` 默认收敛全开：默认绑定 `127.0.0.1`、启动生成 local access token（首次启动输出一次性访问链接）、CORS 默认收敛、read-only mode 可配置、source/memory/log preview 开关可配置、workspace allowlist、破坏性操作二次确认框架。

## 3. Scope

### In Scope
- `<TBD-by-user>`（建议：`internal/security` 的 bind/token/CORS/readonly/preview-toggle/allowlist/二次确认中间件 + 单测）

### Out Of Scope
- `<TBD-by-user>`（建议排除：团队多用户/RBAC/审计/SSO/workspace 权限隔离——v1.x；具体 feature 的破坏性操作调用点——见对应 phase）

## 4. Users / Actors

- `<TBD-by-user>`：`<TBD-by-user>`

## 5. Behavior Contract

未带 token 请求被拒（401）/ 带 token 放行；非 `127.0.0.1` 绑定默认不开启；CORS 收敛策略；readonly 模式拦写操作；preview 关闭时不返回敏感正文；破坏性操作需二次确认令牌。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Constraints（安全 / 最小认证形态 / 指标采集与遥测）+ §Decisions Log D5 + §Success Metrics 反指标
- `docs/decisions/adr-005-secure-by-default.md`（D5 安全）
- `docs/specs/tasks/task-1.3-console-api.md`（上游：BFF 骨架，安全中间件挂载点）
- 对应 BDD：`test/features/security.feature`

### 5.2 Imports
- `<TBD-by-user>`

### 5.3 函数签名
- `<TBD-by-user>`

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Constraints 安全 / Phase 2 验收): Console API 默认绑定 `127.0.0.1`（非 localhost 绑定须显式配置才生效）
- [ ] **AC2** (PRD §Constraints 最小认证形态 / Phase 2 验收): 启动时生成 local access token；首次启动在终端输出一次性访问链接或 token；未带有效 token 的请求被拒（basic auth 作可选配置项；不退回无认证方案）
- [ ] **AC3** (PRD §Constraints 安全 / Phase 2 验收): CORS 默认收敛；read-only mode 可配置（开启时拦截写/破坏性操作）
- [ ] **AC4** (PRD §Constraints 安全 / §User Flow 边界场景): source/memory/log preview 开关可配置，关闭时不返回敏感正文（继承 Core redaction，redaction 失败 fail-closed）
- [ ] **AC5** (PRD §Constraints 安全): workspace allowlist 生效；删除 memory / 取消任务 / 改配置等破坏性操作需二次确认
- [ ] **AC6** (PRD §Constraints 指标采集与遥测 / 反指标): 不默认外发遥测；token 不进入任何远程遥测

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-2.1.1 | TEST-2.1.1 | - | unit-test | Not Started |
| AC2 | SCEN-2.1.2 | TEST-2.1.2 | - | unit-test | Not Started |
| AC3 | SCEN-2.1.3 | TEST-2.1.3 | - | unit-test | Not Started |
| AC4 | SCEN-2.1.4 | TEST-2.1.4 | - | unit-test | Not Started |
| AC5 | SCEN-2.1.5 | TEST-2.1.5 | - | unit-test | Not Started |
| AC6 | SCEN-2.1.6 | TEST-2.1.6 | - | unit-test | Not Started |

## 8. Risks

- **R3**（敏感数据泄露面，中·高）：本 task 是 R3 主要缓解载体——redaction fail-closed、preview 默认可关、readonly、localhost bind、不外发遥测须作为验收 checklist。
- **R8**（最小认证/local token UX 过重，中·中）：首次启动一次性访问链接；basic auth 可选；token 不进遥测。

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
