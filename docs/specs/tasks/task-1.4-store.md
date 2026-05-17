# Task `1.4`: `store`

> ⚠️ **Status: Draft** — 含两类待处理项，**禁止进入实施阶段**。进入前：1) 填空 `<TBD-by-user>`；2) 审核 §6/§7/§9；3) Status 改 `Ready`。Agent 见 Draft 必须停下提示。详见 `docs/s2v/standard.md` §10.5.1。

**Status**: Draft

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `<TBD-by-user>`
**Related Phase**: Phase 1 (`docs/specs/phases/phase-1-foundation.md`)
**Dependencies**: task-1.1, task-1.3（聚合脚本 + console-api 骨架）

## 1. Background

D3 决策：PostgreSQL 存 Console 元数据 + migration 管理；领域持久数据带 `schema_version`；Redis 存任务状态/日志流/轻量队列。Phase 1 需要 store 层骨架——migration 可执行、Redis 连接可用——为 Phase 3/5/6 的 trigger_source、memory operation record、eval run 持久化打地基。

## 2. Goal

`console-api/internal/store` 提供 PostgreSQL migration 框架（可执行、可回滚）与 Redis 接入；持久化领域数据预留 `schema_version` 列约定。

## 3. Scope

### In Scope
- `<TBD-by-user>`（建议：`internal/store` migration 框架 + 首版 schema + Redis client + `schema_version` 约定 + 单测）

### Out Of Scope
- `<TBD-by-user>`（建议排除：各 feature 业务表的具体字段——随 Phase 3/5/6 增量 migration）

## 4. Users / Actors

- `<TBD-by-user>`：`<TBD-by-user>`

## 5. Behavior Contract

migration up/down 行为；Redis 连接健康检查；持久化记录的 `schema_version` 写入/读取契约。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Decisions Log D3 + §Constraints（兼容性：元数据走 DB migration，持久化数据带 `schema_version`）
- `docs/decisions/adr-003-postgres-redis-persistence.md`（D3 数据持久化）
- `docs/specs/tasks/task-1.3-console-api.md`（上游：BFF 骨架接入 store）
- 对应 BDD：`test/features/store.feature`

### 5.2 Imports
- `<TBD-by-user>`

### 5.3 函数签名
- `<TBD-by-user>`

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Implementation Phases · Phase 1 验收): Postgres migration 可执行（up 应用首版 schema，down 可回滚）
- [ ] **AC2** (PRD §Implementation Phases · Phase 1 验收): Redis 连接可用（连接健康检查通过）
- [ ] **AC3** (PRD §Decisions Log D3 / §Constraints 兼容性): 领域持久化记录（search trace / eval result / memory operation record）预留并写入 `schema_version` 列
- [ ] **AC4** (PRD §Decisions Log D3): Console 元数据用 PostgreSQL（非 SQLite/纯内存）；Redis 用于任务状态/日志流/轻量队列
- [ ] **AC5** (PRD §Decisions Log D1 反指标): store 仅承载 Console 自身元数据，不读写 Core 内部数据库/索引文件

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-1.4.1 | TEST-1.4.1 | - | unit-test | Not Started |
| AC2 | SCEN-1.4.2 | TEST-1.4.2 | - | unit-test | Not Started |
| AC3 | SCEN-1.4.3 | TEST-1.4.3 | - | unit-test | Not Started |
| AC4 | SCEN-1.4.4 | TEST-1.4.4 | - | unit-test | Not Started |
| AC5 | SCEN-1.4.5 | TEST-1.4.5 | - | unit-test | Not Started |

## 8. Risks

- **R5**（任务状态一致性，中·中）：Redis 任务状态须为后续 reconcile/心跳/TTL 留结构。
- **关联 Open Question**（Memory 治理数据策略）：memory operation record 保留期/软删除/可恢复影响 `schema_version` 设计——Ready 前与 Core owner/安全相关方确认。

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
