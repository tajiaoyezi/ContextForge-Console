# ADR `007`: 部署发布 — v1.0 主发布 Docker Compose 本地/私有化

**Status**: Accepted
**Category**: 部署发布
**Date**: 2026-05-17
**Decided By**: tajiaoyezi
**Related**: PRD `docs/prds/contextforge-console.prd.md` §Decisions Log D7

## Context

v1.0 本地/私有化优先，不提供公网 SaaS（PRD §Constraints 发布 / §Problem Statement）。多服务依赖（console-web / console-api / PostgreSQL / Redis + Core 配置，见 ADR-003），运维顾虑多部署成本（PRD §Problem Statement 反对者：运维）。

## Decision

v1.0 主发布方式为 Docker Compose 本地启动（默认 console-web / console-api / PostgreSQL / Redis + Core Server 或 Core Adapter 配置）；开发模式 `pnpm dev`（前端）+ `go run ./cmd/console-api`（后端），依赖经 docker compose 提供。回滚：版本化 compose + Contract 版本固定，回退到上一个已知良好 compose tag。

## Rationale

v1.0 本地/私有化优先，多服务依赖（PG/Redis）用 compose 编排 + 健康检查最直接，并回应运维反对者；单二进制 / all-in-one 镜像作为后续形态（v1.0 主分发仍为 Docker Compose）；公网 SaaS 不在 v1.0 范围。

## Alternatives

- **单二进制 / all-in-one 镜像** — 拒绝（v1.0 主分发）：作为后续版本形态演进。
- **npm / PyPI** — 拒绝：与 Go+前端多服务依赖形态不匹配。
- **公网 SaaS** — 拒绝：不在 v1.0 范围（本地/私有化优先）。

## Consequences

（init 初稿，待 owner 复核）正面：一键起 + 健康检查回应运维顾虑；私有化友好。负面/成本：需维护 compose 编排与各服务镜像；docker compose 首启（不含镜像拉取）目标 < 60s 是性能约束（task-7.3 验收）；后续 all-in-one/单二进制为额外形态需独立维护。

## Rollback Or Migration Plan

（init 初稿，待 owner 复核）回退到上一个已知良好的版本化 compose tag + 固定 Contract 版本；后续形态（all-in-one 镜像 / 单二进制 / `contextforge console` 集成）为增量发布通道，不替换 compose 基线。

## Follow-ups

- 关联 task-7.3-integration（docker compose up -d 一键起 + 健康检查 + 首启 < 60s 基准）
- PRD §Constraints 发布 / 回滚策略
