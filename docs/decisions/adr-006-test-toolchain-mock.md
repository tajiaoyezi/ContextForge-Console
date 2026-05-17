# ADR `006`: 测试工具链 — Vitest+Playwright / Go test+testify / Mock Adapter 作 Core 替身

**Status**: Accepted
**Category**: 测试工具链
**Date**: 2026-05-17
**Decided By**: tajiaoyezi
**Related**: PRD `docs/prds/contextforge-console.prd.md` §Decisions Log D6

## Context

前后端分离 monorepo（Go `console-api/` + Next.js `console-web/`）需统一可执行的测试工具链；Phase 3-6 需在无真实 Core 时并行开发与回归（ADR-001：Mock Adapter 是前提）。目标平台含多浏览器（PRD §Constraints 平台）。

## Decision

前端 Vitest（单元）+ Playwright（E2E）；后端 Go test + testify；Mock Adapter 作契约测试与 E2E 的 Core 替身。三个聚合脚本 `tools/s2v-{install,typecheck,unit-test}.sh` 适配单工具链槽位（目录不存在跳过、存在则失败非零）。

## Rationale

Vitest 与 Next/Vite 生态对齐、启动快；Playwright 多浏览器优于 Cypress（对齐 PRD §Constraints 平台）；Mock Adapter 复用为 fixture 支撑 Phase 3-6 无真实 Core 并行开发与回归；聚合脚本是 adapter.md 对前后端分离项目的官方推荐绕过（单槽位无命令矩阵）。

## Alternatives

- **Jest + Cypress** — 拒绝：Vitest 与 Vite/Next 生态更贴、启动更快；Playwright 多浏览器优于 Cypress。
- **只手测** — 拒绝：违反 S2V TDD Iron Law 与 §9 Verification 强制 unit-test。

## Consequences

（init 初稿，待 owner 复核）正面：Mock Adapter 双用（替身 + fixture）支撑并行；聚合脚本适配分阶段 greenfield。负面/成本：Mock 与真实 Adapter 须 conformance test 守一致（R4 / ADR-008 / task-7.1）；聚合脚本语义错误会致后续 phase 基线绿误判（task-1.1 须自测 4 种目录组合）。

## Rollback Or Migration Plan

（init 初稿，待 owner 复核）测试框架可逐 area 替换（feature 隔离）；聚合脚本是 S2V verify 入口，变更须同步 adapter §Commands 注释并重跑 init 步 5a 自检；per-area 命令矩阵为 S2V 后续版本目标。

## Follow-ups

- 关联 task-1.1-tooling（聚合脚本）/ task-1.2 + task-7.1（Mock↔真实 conformance）
- adapter §Commands：Install/Typecheck/Unit Test = bash tools/s2v-*.sh
