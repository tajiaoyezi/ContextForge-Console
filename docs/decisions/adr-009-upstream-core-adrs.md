# ADR-009：登记上游 ContextForge Core ADR 引用

**Status**: Accepted（v1.0 收口，2026-07-04）

## Context

ContextForge Console 的代码（`console-api/internal/` + `console-web/src/`）有多处注释引用 `ADR-017` / `ADR-020` / `ADR-021` / `ADR-022`（共 42 处）。这些 ADR 编号**不属于本仓**（本仓 `docs/decisions/` 仅 adr-001 ~ adr-008），而是**上游 ContextForge Core** 的架构决策。

代码注释已用 "ContextForge" / "Core" / "v0.x" 前缀消歧（如 `ContextForge v0.8 P2 #7 ADR-020`），但 ADR 编号本身在本仓无落点，读者搜索 `docs/decisions/` 找不到对应文件，易误以为是本仓遗漏的 ADR。

本 ADR 作为索引，登记这 4 个上游 Core ADR 的编号含义，让代码注释的引用有可追溯的落点。

## Decision

本仓不复制上游 Core ADR 全文（单一事实源归 Core 仓库），但在本 ADR 登记编号 → 含义映射，供本仓代码注释引用时查证。

## 上游 ContextForge Core ADR 登记表

| Core ADR | 含义 | 本仓引用场景 | 引用示例 |
|---|---|---|---|
| **Core ADR-017** | 破坏性操作 X-Confirm 双因子 gating | console-api HTTPAdapter 注入 `X-Confirm: yes` header（W4/M4/M5 破坏性路由） | `coreadapter/http_adapter.go:77` |
| **Core ADR-020** | `?detailed=true` 时附 Components map（5 链路细分）+ TotalLatencyMs | CoreHealth 的 Components/TotalLatencyMs 字段；`/api/v1/health/core/detailed` 端点；UI poll ≥ 30s | `contractv1.go:276/287/290/299`、`platform/v8_handlers.go:67`、`sidebar.tsx:119` |
| **Core ADR-021** | memory.* event 桥接（MemoryOps 操作历史主路径切 events?event_type=memory.*） | memory-ops-history 页面、observability events 查询的 event_type 前缀匹配 | `observability/aggregator.go:151`、`memory-ops-history-page.tsx`、`lib/api/observability.ts` |
| **Core ADR-022** | MemoryItem.is_pinned add-only 字段（v0.10+ 真字段；v0.9 及更早缺 key 时 fallback false） | MemoryItem.IsPinned 字段、UI pin 排序/icon/badge、兼容路径 | `contractv1.go:189`、`mock.go:188/458`、`memory-list-page.tsx:110`、`lib/api/memory.ts` |

## Consequences

- 本仓代码注释的 `ADR-0xx`（0xx > 008）引用现可通过本 ADR 查证含义，不再悬空
- 上游 Core ADR 全文仍在 Core 仓库（若需完整决策上下文，查 Core 仓库的 ADR 文档）
- 若未来上游 Core 新增被本仓引用的 ADR，应在本表追加登记

## Follow-ups

- 关联 ADR-001（coreadapter 单一边界 —— 上游 Core ADR 经 adapter 层吸收，不直接渗透到 Console 业务层）
- 关联 ADR-008（Contract v1 —— Core ADR-020/022 影响契约字段定义）
