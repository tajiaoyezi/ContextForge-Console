# ADR `001`: Console 控制平面 — coreadapter 单一边界

**Status**: Accepted
**Category**: 架构
**Date**: 2026-05-17
**Decided By**: tajiaoyezi
**Related**: PRD `docs/prds/contextforge-console.prd.md` §Decisions Log D1

## Context

ContextForge Console 是 ContextForge Core 之上的前后端分离 Web 控制平面，不重实现 Core 的索引/检索/向量召回/rerank/记忆存储/eval 算法（PRD §Problem Statement / §Core Capabilities）。Core 领域边界已收敛但 API 契约仍需"反向推动稳定"（PRD §Open Questions「Contract v1 定稿主导权」），因此 Console 与 Core 的耦合方式是架构关键决策。

## Decision

所有 Core 操作只经版本化 Core Integration Contract v1 + `console-api/internal/coreadapter`（提供 HTTP / gRPC / CLI / Mock 四种 Adapter）；`coreadapter` 是 Console↔Core 的**唯一边界**，feature 模块禁止绕过 adapter 直连 Core 内部存储或未版本化 API。

## Rationale

A（直读 Core 内部 SQLite/索引文件）有误操作风险且绑死未版本化 schema、破坏 SDD 单一事实源边界（违反 PRD 反指标"不能为 BFF 便利绑死 Core 内部实现"）；B（嵌入 Core SDK 紧耦合）绑死 Core 内部实现、拖慢 Core 迭代（PRD §Problem Statement 反对者：Core 维护者顾虑），且无法 Mock 回归。单一 Contract 边界 + 四 Adapter 形态使 Phase 3-6 可在无真实 Core 时并行开发。

## Alternatives

- **A：Console 直读 Core 内部 SQLite/索引文件** — 拒绝：误操作风险 + 绑死未版本化 schema + 破坏 SDD 边界。
- **B：Console 嵌入 Core SDK 紧耦合** — 拒绝：绑死 Core 内部实现拖慢迭代、无法 Mock 回归。

## Consequences

（init 初稿，待 owner 复核）正面：feature 与 Core 解耦、可 Mock 并行开发与回归、Core 可独立演进。负面/成本：需维护 Contract v1 版本与四个 Adapter 实现；任何 Core 能力都要先在 Contract 表达，短期增加 adapter 层样板代码；Mock 与真实 Adapter 行为需 conformance test 守一致（见 R4 / ADR-008）。

## Rollback Or Migration Plan

（init 初稿，待 owner 复核）该决策是架构基石，回滚成本极高。若 Contract v1 抽象被证伪：以新 Contract v2 并存方式迁移（adapter 层吸收，不强升），逐 feature 切换；不回退到直连 Core 内部存储。

## Follow-ups

- PRD §Open Questions：Contract v1 定稿主导权与节奏（需 PM / Core owner 确认）
- 关联 ADR-008（Contract v1 + 四 Adapter 兼容性）；conformance test 见 task-7.1
