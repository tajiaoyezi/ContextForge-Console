# ADR `005`: 安全 — secure-by-default 默认收敛

**Status**: Accepted
**Category**: 安全
**Date**: 2026-05-17
**Decided By**: tajiaoyezi
**Related**: PRD `docs/prds/contextforge-console.prd.md` §Decisions Log D5

## Context

Console 可视化读取源代码 / 内部文档 / 日志 / Agent memory / source chunk / citation / workspace 本地路径等敏感数据（PRD §Constraints 安全 / §Problem Statement 反对者：安全团队）。v1.0 不承诺 SOC2/GDPR/等保，但反指标明确"不能为易用性牺牲本地安全默认收敛"。

## Decision

安全默认收敛（secure-by-default）：默认绑定 localhost(`127.0.0.1`)、启用 local access token（首次启动输出一次性访问链接，basic auth 可选）、不默认外发遥测、workspace allowlist、继承 Core secret redaction（失败 fail-closed）、可关闭 source/memory/log preview、支持只读模式、CORS 默认收敛、破坏性操作（soft delete memory / 取消任务 / 改配置）二次确认。

## Rationale

Console 可视化读取敏感数据，默认开放即数据泄露面（R3，安全反对者顾虑）；反指标明确安全默认收敛不得为易用性默认关闭；v1.0 不承诺合规但必须 secure-by-default。

## Alternatives

- **默认 0.0.0.0 + 无认证（图本地便利）** — 拒绝：直接构成数据泄露面，违反反指标。
- **安全项全部默认关，按需开启** — 拒绝：违反 secure-by-default 原则与反指标。

## Consequences

（init 初稿，待 owner 复核）正面：默认即安全，降低本地数据泄露面（R3 主要缓解）。负面/成本：本地开发者首次访问需经 token 链接，UX 稍重（R8——首次启动一次性链接 + basic auth 可选缓解）；团队多用户/RBAC/审计/SSO 推迟到 v1.x。

## Rollback Or Migration Plan

（init 初稿，待 owner 复核）安全默认值不回滚放宽；团队场景的 RBAC/审计/SSO 作为 v1.x 增量能力叠加，不削弱 v1.0 默认收敛基线。

## Follow-ups

- PRD §Open Questions：最小认证形态已定（local token，basic auth 可选）；Core 连接认证方式待 Phase 7 前确认
- 关联 task-2.1-security（落地）/ R3 / R8；preview·redaction 贯穿 task-4.1 / task-5.1 / task-7.3
