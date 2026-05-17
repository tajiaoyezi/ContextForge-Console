# ADR `002`: 技术栈选型 — 前端 Next.js/React 栈 + 后端 Go/Gin

**Status**: Accepted
**Category**: 依赖
**Date**: 2026-05-17
**Decided By**: tajiaoyezi
**Related**: PRD `docs/prds/contextforge-console.prd.md` §Decisions Log D2

## Context

Console 是复杂管理台 + Search Lab + Trace Viewer + 大表格调试场景；ContextForge Core 为 Go + Rust hybrid。前后端栈选型影响开发效率、与 Core 的序列化阻抗、运维分裂度（PRD §Technical Approach / §Problem Statement）。

## Decision

前端：Next.js + React + TypeScript + Tailwind CSS + shadcn/ui + Radix + TanStack Query/Table + Zustand + React Hook Form + Zod + Recharts/ECharts + Monaco Editor。后端：Go + Gin + OpenAPI。

## Rationale

Core 是 Go+Rust，后端用 Go 与 Core 同栈、可在 Adapter 内部复用 Go SDK、降低序列化阻抗与运维分裂；React + TanStack + shadcn/ui + Monaco 更适合本项目 v1.0 的复杂管理台 / Search Lab / Trace Viewer / 大表格调试场景。

## Alternatives

- **前端 Vue/Svelte 或纯 Vite SPA** — 拒绝：Vue/Svelte 亦可行，但本项目优先选择更适配上述调试场景的 React 生态。
- **后端 Python(FastAPI)/Node** — 拒绝：引入额外运行时与团队栈分裂，无法在 Adapter 内复用 Core Go SDK，增加与 Core 的序列化阻抗。

## Consequences

（init 初稿，待 owner 复核）正面：与 Core 同语言便于 Adapter 复用 SDK；前端生态成熟、调试组件齐备。负面/成本：前端依赖较多（Monaco/TanStack 体积），需关注前端重数据内存（R6）；Go 后端与 TS 前端为多工具链 monorepo，需聚合脚本（见 ADR-006 / task-1.1）。

## Rollback Or Migration Plan

（init 初稿，待 owner 复核）前端框架切换成本高但可控（feature 模块化隔离）；后端语言切换成本极高，不在 v1.x 计划内。依赖版本通过 `go.mod`/`toolchain` 与 `package.json engines` 锁定（PRD §Constraints），升级走专门依赖 PR（AGENTS R7）。

## Follow-ups

- 依赖锁定：Go 经 go.mod/toolchain/Dockerfile/CI；前端经 package.json engines/Dockerfile/CI（PRD §Constraints 运行时）
- 关联 ADR-006（测试工具链）/ ADR-007（部署发布）
