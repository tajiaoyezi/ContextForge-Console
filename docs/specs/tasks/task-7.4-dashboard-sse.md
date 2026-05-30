# Task `7.4`: `dashboard-sse`

**Status**: Ready

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-30（主 Agent 推 Draft→Ready —— task-7.2 observability dashboard 收口的小 UX 增量：把固定 5s 轮询换成 SSE 事件驱动刷新 + 慢兜底。AC 由 2026-05-30 backlog 审计推导；落地精确镜像已 ship 的 `index-jobs-page.tsx` 的 `subscribeSSE → qc.invalidateQueries` 模式）。

**Priority**: P3（v1.x；UX 增量，不阻塞主线，phase-7 已 Done）
**Owner**: `tajiaoyezi`（solo-autonomous tier = 主 Agent 自身）
**Related Phase**: Phase 7 (`docs/specs/phases/phase-7-integration.md`)
**Related Issue**: 无 —— 2026-05-30 backlog 审计项（observability dashboard 固定 5s 轮询，未用已存在的 `subscribeSSE` client 做事件驱动刷新）
**Dependencies**: task-7.2 observability（`observability-dashboard-page.tsx` + `getAggregated` + `AggregatedViewSchema` + SSE Hub + `subscribeSSE` client）；task-2.2（SSE Hub / `/api/v1/events`）

## 1. Background

task-7.2 的 observability dashboard 用 `useQuery({ queryKey:["observability","aggregated"], queryFn:getAggregated, refetchInterval:5000 })` 固定 5s 轮询拉 5 链路聚合 snapshot。而 `subscribeSSE`（`lib/api/sse.ts`，已在 header / index-jobs / home `LiveEventsCard` 验证）能事件驱动刷新。固定 5s 轮询：活跃时延迟（最坏 5s 才见新事件）、空闲时仍每 5s 打一次（无谓负载）。本 task 改为 **SSE 事件驱动即时刷新 + 慢兜底轮询**：有事件即刷（比 5s 更实时）、空闲少打（30s 兜底 vs 5s）。

## 2. Goal

observability dashboard 去掉 `refetchInterval:5000`，改 `refetchInterval:30000`（慢兜底，覆盖 SSE 重连缺口 / 聚合时间窗老化）+ 加 `subscribeSSE` 订阅：收到任一 observability 事件即 `queryClient.invalidateQueries({queryKey:["observability","aggregated"]})` 触发即时 refetch（React Query 自动去重突发事件）；卸载时 unsub。精确镜像 `index-jobs-page.tsx` 既有 `subscribeSSE → invalidateQueries` 模式。

## 3. Scope

### In Scope

- **`console-web/src/features/observability/observability-dashboard-page.tsx`**：
  - `useQuery` 的 `refetchInterval: 5000` → `30000`（慢兜底）。
  - 加 `const qc = useQueryClient()` + `useEffect(() => { const unsub = subscribeSSE(() => qc.invalidateQueries({ queryKey: ["observability", "aggregated"] })); return unsub; }, [qc])`（订阅 → 任一事件 invalidate → refetch；cleanup unsub）。
  - import `useEffect` / `useQueryClient` / `subscribeSSE`。
- **单测** `console-web/src/features/observability/observability-dashboard-page.test.tsx`（新建或扩既有）：mock `subscribeSSE` 捕获 handler + mock `getAggregated`（vi.fn）→ 渲染 → 断初次 fetch 1 次 → 经捕获 handler 触发一个事件 → 断 `getAggregated` 被再调（refetch；SSE 驱动）；并断卸载调 unsub（subscribeSSE 返回的 cleanup 被调）。

### Out Of Scope

- ❌ 改 `subscribeSSE` client（已完备：unsub + 指数退避重连 + schema fail-closed）。
- ❌ 抽 `<EventStream>` 共享组件（task-7.2 §5.3 可选第二半，本 task 不做）。
- ❌ 按 event source / type 过滤 invalidate（聚合 snapshot 覆盖全 5 链路 + 任一事件可能改变之 → 不过滤最简且正确；React Query 去重突发，heartbeat 触发的 refetch 无害）。
- ❌ debounce / 节流（React Query `invalidateQueries` 在 in-flight refetch 期间不叠加，自然去重；不引入额外 timer 复杂度）。
- ❌ push-P95<1s 性能 smoke（task-7.3 范畴，非本 task）。
- ❌ 后端 / aggregator 改动（纯前端接线）。

## 4. Users / Actors

- **运维 / 观测者**：dashboard 有真实活动时即时刷新（不再等最坏 5s）；空闲时少打后端（30s 兜底）。
- **既有 SSE 基建（task-2.2 / 7.2）**：复用 `/api/v1/events` + `subscribeSSE`，与 header / index-jobs 同款消费。

## 5. Behavior Contract

dashboard 初次 `getAggregated` 拉 snapshot；`subscribeSSE` 订阅 `/api/v1/events`，收到任一事件 → `invalidateQueries(["observability","aggregated"])` → React Query refetch（即时）；另有 30s `refetchInterval` 慢兜底（SSE 重连缺口 / 时间窗老化）；组件卸载调 unsub 释放 EventSource。**渲染内容 / 聚合数据 shape 不变**，仅刷新触发机制从固定 5s 轮询改为 SSE 驱动 + 慢兜底。

### 5.1 Required Reading

- 代码对照（**只读**）：
  - `console-web/src/features/observability/observability-dashboard-page.tsx`（现 `useQuery` + `refetchInterval:5000` 装配点）
  - `console-web/src/features/workspace/index-jobs-page.tsx`（**镜像模板** —— `useEffect(() => { const unsub = subscribeSSE((evt)=>{ if(...) qc.invalidateQueries({queryKey:["jobs"]}); }); return unsub; }, [qc])`）
  - `console-web/src/lib/api/sse.ts`（`subscribeSSE(handler, onError?) => unsubscribe`；handler `(evt: ObservabilityEvent)=>void`；SSR/测试无 EventSource 静默跳过）
  - `console-web/src/lib/api/observability.ts`（`getAggregated` + `AggregatedViewSchema`）
  - `console-web/src/app/page.test.tsx`（**测试模板** —— mock subscribeSSE + QueryClientProvider wrapper）

### 5.2 Imports

- `react`（`useEffect`）、`@tanstack/react-query`（`useQueryClient`，`useQuery` 已用）、`@/lib/api/sse`（`subscribeSSE`，已存在）。无新模块、pnpm-lock 不变。

### 5.3 函数签名

```tsx
// observability-dashboard-page.tsx（增量）
import { useEffect } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { subscribeSSE } from "@/lib/api/sse";

// 组件内：
const qc = useQueryClient();
const { data, error, isLoading } = useQuery({
  queryKey: ["observability", "aggregated"],
  queryFn: getAggregated,
  refetchInterval: 30000, // 慢兜底（SSE 重连缺口 / 聚合时间窗老化）；实时刷新走 SSE
});
useEffect(() => {
  // 任一 observability 事件可能改变聚合 snapshot → invalidate 触发即时 refetch
  // （React Query 对 in-flight refetch 期间的重复 invalidate 自然去重，无需 debounce）。
  const unsub = subscribeSSE(() => {
    qc.invalidateQueries({ queryKey: ["observability", "aggregated"] });
  });
  return unsub;
}, [qc]);
```

## 6. Acceptance Criteria

<!-- 模式 A：已基于 index-jobs-page 既有模式 + 2026-05-30 审计推导完整写出。review 发现偏差直接改，勿混合 <TBD>。 -->

- [ ] **AC1** (SSE 事件驱动刷新): dashboard 经 `subscribeSSE` 订阅；收到一个 observability 事件后，触发 `getAggregated` refetch（`queryKey:["observability","aggregated"]` invalidate）。单测：mock `subscribeSSE` 捕获 handler + mock `getAggregated`（vi.fn）→ 渲染 → 初次调用 1 次 → 经 handler 触发事件 → `getAggregated` 再被调（≥2 次）。
- [ ] **AC2** (固定 5s 轮询移除 + 慢兜底): `refetchInterval` 由 `5000` 改 `30000`（不再固定 5s 高频轮询）；初次渲染仍正常拉取并渲染 5 链路聚合（渲染 / 数据 shape 不变）。
- [ ] **AC3** (订阅清理): 组件卸载调 `subscribeSSE` 返回的 unsub（释放 EventSource，无泄漏）。单测：mock subscribeSSE 返回 spy unsub → unmount → 断 unsub 被调。
- [ ] **AC4** (无回归 / 无新依赖): `pnpm exec tsc --noEmit` 过 + 既有 dashboard 渲染单测不破；vitest 全绿；`pnpm build` 过（dashboard 路由编译）；**无新依赖、pnpm-lock 不变**。

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-7.4.1 | TEST-7.4.1 | - | unit-test | Not Started |
| AC2 | SCEN-7.4.1 | TEST-7.4.2 | - | unit-test | Not Started |
| AC3 | SCEN-7.4.1 | TEST-7.4.3 | - | unit-test | Not Started |
| AC4 | - | - | tsc + pnpm build | typecheck + runtime-smoke | Not Started |

## 8. Risks

- **R-refetch-storm**（突发事件 refetch 风暴，已评估）：高频事件下每事件 invalidate。**缓解**：React Query `invalidateQueries` 在 in-flight refetch 期间不叠加新 fetch（自然去重）；聚合 endpoint 是进程内 snapshot（廉价）；不引入 debounce 复杂度（§3 Out-of-Scope）。
- **R-aging**（聚合时间窗老化，已缓解）：若 aggregator 用时间窗 rolling buffer，snapshot 可能无新事件也变（旧事件老化出窗）→ 纯 SSE 会漏。**缓解**：保留 30s 慢兜底 `refetchInterval` 覆盖之 + SSE 重连缺口。
- **R-test-eventsource**（jsdom 无 EventSource，已知）：测试须 mock `subscribeSSE`（同 `page.test.tsx`），否则 jsdom `EventSource undefined`；`subscribeSSE` 本身 SSR/测试无 EventSource 静默跳过，但单测仍 mock 之以捕获 handler 做断言。
- **R-default-render**（渲染不回归）：仅改刷新触发机制，渲染 / 数据 shape 不变；AC2/AC4 守门既有 dashboard 渲染单测 + build 不破。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh  <!-- AC4：go vet + tsc -->
- **Unit**: bash tools/s2v-unit-test.sh  <!-- AC1/AC2/AC3：SSE 驱动 refetch + 慢兜底 + unsub 清理 -->
- **Runtime smoke**: `pnpm -C console-web build` 过（dashboard 路由 `/observability` 编译）；另默认起 console-api + console-web dev / build 预览手动核对 dashboard 仍渲染 5 链路（渲染不回归）  <!-- AC4；主 Agent 跑 build 留证据 -->

## 10. Completion Notes

- **完成日期**：<TBD-after-impl>
- **改动文件**：<TBD-after-impl>
- **commit 列表**：<TBD-after-impl>
- **§9 Verification 结果**：
  - install: <TBD-after-impl>
  - typecheck: <TBD-after-impl>
  - unit-test: <TBD-after-impl>
  - runtime-smoke: <TBD-after-impl>
- **剩余风险 / 未做项**：<TBD-after-impl>
- **下游 task 影响**：<TBD-after-impl>
