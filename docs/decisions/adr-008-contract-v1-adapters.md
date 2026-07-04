# ADR `008`: 兼容性 — 锚定 Core Integration Contract v1 + 四 Adapter 形态

**Status**: Accepted
**Category**: 兼容性
**Date**: 2026-05-17
**Decided By**: tajiaoyezi
**Related**: PRD `docs/prds/contextforge-console.prd.md` §Decisions Log D8

## Context

Core 实际接口尚需"反向推动稳定"（PRD §Open Questions / §Technical Risks R1）。Console 必须明确兼容对象，避免兼容成本无界与绑死 Core 迭代（PRD §Constraints 兼容性 / 反指标）。

## Decision

兼容对象是版本化 Core Integration Contract v1（实现 Contract v1 的 Core），非 Core 内部实现；v1.0 至少支持 HTTP Adapter、gRPC Adapter、CLI Adapter、Mock Adapter；Console 元数据走 DB migration，领域持久化数据带 `schema_version`；不承诺兼容历史原型版本。

## Rationale

未版本化 schema 兼容成本无界且绑死 Core 迭代（违反反指标"不绑死 Core 内部实现"）；Contract v1 给清晰边界并允许 Mock/CLI 多形态适配，破坏性变更走 Contract v2 不强升 v1。

## Alternatives

- **兼容所有历史 Core 原型** — 拒绝：兼容成本无界。
- **耦合某一 Core 内部 schema** — 拒绝：绑死 Core 内部实现、拖慢迭代、无法 Mock。

## Consequences

（init 初稿，待 owner 复核）正面：边界清晰、多 Adapter 形态灵活、可 Mock 回归。负面/成本：须维护 Contract v1 字段分级（must/should/optional）与 conformance test（Mock↔真实，task-7.1）；Core 未提供 must-have 字段时 UI 须优雅降级 + 明确标注"Core 未提供"（R7）。

> **v1.0 实际 adapter 形态**：四 adapter 中 Mock（`mock.go`）与 HTTP（`http_adapter.go`）真实现；**gRPC Adapter v1.0 仅 scaffold**（struct + interface 全实现但全部返 `ErrNotImplemented`，见 `grpc_adapter.go`，详 SPEC-DRIFT-task-7.1 变通 B）；**CLI Adapter v1.0 未实现**（工厂 `config.go` 直接 `return nil, ErrNotImplemented`，spec §3 Out-of-Scope）。mTLS 认证同样留 v1.x（`http_adapter.go` 的 AuthMode=mtls 显式报错）。完整 gRPC / CLI / mTLS 接入留 v1.x。

## Rollback Or Migration Plan

（init 初稿，待 owner 复核）破坏性变更引入 Contract v2 与 v1 并存，adapter 层吸收，按 feature 渐进迁移；不回退到耦合 Core 内部 schema。

## Follow-ups

- PRD §Open Questions：可视化字段齐备性（与 Core owner 核对 Contract v1 must-have 字段）；Contract v1 定稿主导权
- 关联 ADR-001（单一边界）/ R1 / R4 / R7 / task-1.2 / task-7.1（conformance）
