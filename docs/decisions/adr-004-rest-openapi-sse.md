# ADR `004`: 协议接口 — BFF REST+OpenAPI，实时推送 SSE（非 WebSocket）

**Status**: Accepted
**Category**: 协议接口
**Date**: 2026-05-17
**Decided By**: tajiaoyezi
**Related**: PRD `docs/prds/contextforge-console.prd.md` §Decisions Log D4

## Context

v1.0 是 Local Console / 单用户本地形态（PRD §Problem Statement / §Constraints）。需要前端↔BFF 的 API 风格与实时通道（任务进度/日志/状态/可观测事件）方案。

## Decision

BFF 对前端用 REST + OpenAPI 契约；v1.0 实时推送用 SSE（单向服务端推送）；WebSocket 作为 v1.x 可选增强，不进入 v1.0 默认协议。

## Rationale

v1.0 单用户本地，SSE 单向推送（日志/进度/状态）足够且实现/调试/代理穿透简单；WebSocket 双向/重连复杂度对 v1.0 过度（保留为 v1.x 可选）；GraphQL 增前端复杂度与缓存成本；gRPC-web 直暴露破坏 BFF 编排与安全收敛层（违反 ADR-001 / ADR-005）。

## Alternatives

- **GraphQL** — 拒绝：增前端复杂度与缓存成本，REST+OpenAPI 对工具链/Mock/CLI 生成更直接。
- **WebSocket 双向** — 拒绝（v1.0）：双向/重连复杂度过度；保留为 v1.x 可选增强。
- **gRPC-web 直暴露** — 拒绝：破坏 BFF 编排与安全收敛层。

## Consequences

（init 初稿，待 owner 复核）正面：SSE 实现/调试简单，OpenAPI 利于前端类型生成与 Mock；与安全收敛层（ADR-005）兼容。负面/成本：SSE 单向——前端→后端交互仍走 REST；大量并发 SSE 连接非 v1.0 设计目标（单用户本地可接受）；后续需双向交互时引入 WebSocket 为增量协议。

## Rollback Or Migration Plan

（init 初稿，待 owner 复核）SSE→WebSocket 为 v1.x 增量增强（并存，不替换 REST）；OpenAPI 契约版本化，破坏性变更走新版本端点。

## Follow-ups

- 关联 task-2.2-observability（SSE 基础设施）/ task-7.2（跨链路聚合经 SSE）
- 推送延迟基准 P95 < 1s（PRD §Constraints 性能），最终在 task-7.3 验收
