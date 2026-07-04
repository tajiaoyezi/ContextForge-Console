# ADR `003`: 数据持久化 — PostgreSQL + migration + schema_version，Redis 任务态/流

**Status**: Accepted
**Category**: 数据持久化
**Date**: 2026-05-17
**Decided By**: tajiaoyezi
**Related**: PRD `docs/prds/contextforge-console.prd.md` §Decisions Log D3

## Context

Console 需保留并对比最近 5 次 eval run + memory operation 记录（PRD §Success Metrics 次要指标），需关系查询与可迁移 schema；持久化领域数据需带 `schema_version`（PRD §Constraints 兼容性）。Console 元数据与 Core 内部存储严格隔离（ADR-001）。

## Decision

PostgreSQL 存 Console 元数据 + migration 管理；search trace / eval result / memory operation record 等领域持久化数据带 `schema_version`；Redis 存任务状态/日志流/轻量队列。

## Rationale

需关系查询与 migration 支撑 eval run 对比与 memory operation 审计；PostgreSQL 更适合作为 v1.0 Docker Compose 默认元数据存储，SQLite 可作为后续 all-in-one/单二进制本地模式的可选存储；纯 Redis 无关系模型；纯内存丢失对比历史（违反"保留最近 5 次 eval run"次要指标）。

## Alternatives

- **SQLite 单文件** — 拒绝（v1.0 默认）：保留为后续 all-in-one/单二进制本地模式可选存储。
- **纯 Redis** — 拒绝：无关系模型，难支撑 eval run 对比与 operation 审计查询。
- **纯内存不持久化** — 拒绝：丢失对比历史，违反次要指标。

## Consequences

（init 初稿，待 owner 复核）正面：关系查询与 migration 支撑历史对比/审计；schema_version 支撑兼容演进。负面/成本：Docker Compose 需多带 PostgreSQL + Redis 两个服务（运维反对者顾虑，由 compose + 健康检查回应，见 ADR-007）；schema_version 需在每个领域写路径维护。

> **v1.0 实现局限**：Redis 服务在 docker-compose.yml 中作为本 ADR 预留（见 README 服务表），但 v1.0 console-api **实际零消费** Redis（`console-api/internal/store/redis/redis.go` 定义 client 但无 importer；任务状态/日志流/队列实际走 in-memory，见 `jobs/state_machine.go`）。三个领域 store（jobs / memory_ops / eval_runs）支持 env 开关切 PostgreSQL（task-3.4/5.2/6.2），默认 InMemory。Redis 接通留 v1.x。

## Rollback Or Migration Plan

（init 初稿，待 owner 复核）migration 框架支持 down 回滚单次变更；存储引擎切换（PG↔SQLite）通过 store 层抽象隔离，后续 all-in-one 模式按需提供 SQLite 实现；不破坏 schema_version 契约。

## Follow-ups

- PRD §Open Questions：Memory 治理数据策略（operation record 保留期 / soft delete 可恢复 / hard delete）影响 schema 设计
- 关联 task-1.4-store / task-5.1-memory / task-6.1-eval
