# Task `7.4`: `dashboard-sse`

**Status**: Done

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

observability dashboard 去掉 `refetchInterval:5000`，改 `refetchInterval:30000`（慢兜底，覆盖 SSE 重连缺口 / 聚合时间窗老化）+ 加 `subscribeSSE` 订阅：收到**真实链路事件**即 `queryClient.invalidateQueries({queryKey:["observability","aggregated"]})` 触发即时 refetch（React Query 自动去重突发事件）；卸载时 unsub。**须按 `event_type` 过滤掉每 10s 广播的 `mock-heartbeat` keepalive**（`sse_hub.go` runMockHeartbeat，EventType="mock-heartbeat" / Source="observability"）—— 否则空闲也每 10s 触发 refetch，"空闲少打（30s 兜底）"的收益名不副实（变成 ~10s）。镜像 `index-jobs-page.tsx` 既有 `subscribeSSE`（按 `event_type` 过滤）→ `invalidateQueries` 模式。顺带更新 header badge `自动刷新 · 5s` → `SSE · 实时`（反映新刷新机制，不再误导）。

## 3. Scope

### In Scope

- **`console-web/src/features/observability/observability-dashboard-page.tsx`**：
  - `useQuery` 的 `refetchInterval: 5000` → `30000`（慢兜底）。
  - 加 `const qc = useQueryClient()` + `useEffect(() => { const unsub = subscribeSSE((evt) => { if (evt.event_type === "mock-heartbeat") return; qc.invalidateQueries({ queryKey: ["observability", "aggregated"] }); }); return unsub; }, [qc])`（订阅 → **非 heartbeat 真实事件** invalidate → refetch；cleanup unsub）。
  - import `useEffect` / `useQueryClient` / `subscribeSSE`。
  - header badge `自动刷新 · 5s`（约 L60-62）→ `SSE · 实时`（文本改，反映新机制）。
- **单测** `console-web/src/features/observability/observability-dashboard-page.test.tsx`（新建）：**测试机制须显式**（无现成 SSE-refetch 测试可镜像 —— `page.test.tsx` 只把 `subscribeSSE` mock 成 no-op、`index-jobs-page.test.tsx` 根本不测 SSE；仅复用其 QueryClientProvider wrapper + subscribeSSE-mock 套路）：
  - `vi.mock("@/lib/api/sse")` 把 `subscribeSSE` mock 成 `(h) => { capturedHandler = h; return unsubSpy; }`（**捕获 handler**）；
  - `vi.mock` `getAggregated` 为 `vi.fn().mockResolvedValue({ chains: {} })`（**须 resolve 合法 AggregatedView** —— 否则 query 永 loading、无 active observer，invalidate 不触发 refetch）；
  - QueryClient `defaultOptions.queries.retry=false`；
  - TEST-7.4.1：render → `await waitFor(() => expect(getAggregated).toHaveBeenCalledTimes(1))` → `act(() => capturedHandler(realEvt))`（real chain 事件）→ `await waitFor(() => expect(getAggregated).toHaveBeenCalledTimes(2))`；
  - TEST-7.4.2：`act(() => capturedHandler(heartbeatEvt))`（event_type="mock-heartbeat"）→ 断 `getAggregated` **不**再被调（仍 1 次；heartbeat 被过滤）；
  - TEST-7.4.3：`unmount()` → 断 `unsubSpy` 被调（清理）。

### Out Of Scope

- ❌ 改 `subscribeSSE` client（已完备：unsub + 指数退避重连 + schema fail-closed）。
- ❌ 抽 `<EventStream>` 共享组件（task-7.2 §5.3 可选第二半，本 task 不做）。
- ❌ 按 5 链路 source 白名单精细过滤（**只排除 `mock-heartbeat` keepalive 即够** —— 其余真实事件均可能改变聚合 snapshot，全放行；不引入 source 白名单的耦合 / 漏事件风险。仅 heartbeat 是每 10s 必发的"噪声"，必须滤）。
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
  const unsub = subscribeSSE((evt) => {
    // 排除每 10s 的 mock-heartbeat keepalive（不改聚合 snapshot；否则空闲也每 10s refetch）。
    if (evt.event_type === "mock-heartbeat") return;
    // 真实链路事件可能改变聚合 snapshot → invalidate 触发即时 refetch
    // （React Query 对 in-flight refetch 期间的重复 invalidate 自然去重，无需 debounce）。
    qc.invalidateQueries({ queryKey: ["observability", "aggregated"] });
  });
  return unsub;
}, [qc]);

// header badge：「自动刷新 · 5s」→「SSE · 实时」
```

## 6. Acceptance Criteria

<!-- 模式 A：已基于 index-jobs-page 既有模式 + 2026-05-30 审计推导完整写出。review 发现偏差直接改，勿混合 <TBD>。 -->

- [ ] **AC1** (SSE 真实事件驱动即时刷新): dashboard 经 `subscribeSSE` 订阅；收到一个**非 heartbeat 真实事件**后触发 `getAggregated` refetch（invalidate `["observability","aggregated"]`）。TEST-7.4.1：mock `subscribeSSE` 捕获 handler + `getAggregated` `mockResolvedValue({chains:{}})` → render → `await waitFor` 初次调用 1 次 → `act` 触发 real 事件 → `await waitFor` `getAggregated` 被调 2 次。
- [ ] **AC2** (heartbeat 过滤 / 空闲不刷): `event_type==="mock-heartbeat"` 事件**不**触发 refetch（否则空闲每 10s 打后端，"30s 兜底"收益名不副实）。TEST-7.4.2：`act` 触发 heartbeat 事件 → 断 `getAggregated` 仍 1 次（未因 heartbeat refetch）。
- [ ] **AC3** (订阅清理): 组件卸载调 `subscribeSSE` 返回的 unsub（释放 EventSource，无泄漏）。TEST-7.4.3：mock subscribeSSE 返回 spy unsub → `unmount()` → 断 unsub 被调。
- [ ] **AC4** (5s→30s + badge + 无回归 / 无新依赖): `refetchInterval` 由 `5000` 改 `30000`（不再固定 5s 高频轮询）；header badge `自动刷新 · 5s` → `SSE · 实时`（不再误导）；初次渲染仍正常拉取并渲染 5 链路聚合（渲染 / 数据 shape 不变，既有 dashboard 渲染单测不破）；`tsc --noEmit` 过 + vitest 全绿 + `pnpm build` 过（dashboard 路由编译）；**无新依赖、pnpm-lock 不变**。

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-7.4.1 | TEST-7.4.1 | - | unit-test | Done |
| AC2 | SCEN-7.4.1 | TEST-7.4.2 | - | unit-test | Done |
| AC3 | SCEN-7.4.1 | TEST-7.4.3 | - | unit-test | Done |
| AC4 | - | - | tsc + pnpm build | typecheck + runtime-smoke | Done |

## 8. Risks

- **R-heartbeat**（heartbeat 致空闲负载收益落空，spec review 实证 + 已缓解）：SSE Hub `runMockHeartbeat` 每 10s 广播 `mock-heartbeat` 事件（`sse_hub.go:84-92`，EventType="mock-heartbeat" / Source="observability"），经 schema 校验后到达 handler。若不过滤 → "invalidate on any event" 使**空闲也每 10s refetch**，"30s 兜底 vs 5s" 的核心收益名不副实（实为 ~10s）。**缓解（本 task 必做）**：handler 内 `if (evt.event_type === "mock-heartbeat") return` 先过滤（AC2 / TEST-7.4.2 守门）→ 空闲仅 30s 兜底刷新，真实事件即时刷新。
- **R-refetch-storm**（突发事件 refetch 风暴，已评估）：高频真实事件下每事件 invalidate。**缓解**：React Query `invalidateQueries` 在 in-flight refetch 期间不叠加新 fetch（自然去重）；聚合 endpoint 是进程内 snapshot（廉价）；不引入 debounce 复杂度（§3 Out-of-Scope）。
- **R-aging**（聚合时间窗老化，已缓解）：若 aggregator 用时间窗 rolling buffer，snapshot 可能无新事件也变（旧事件老化出窗）→ 纯 SSE 会漏。**缓解**：保留 30s 慢兜底 `refetchInterval` 覆盖之 + SSE 重连缺口。
- **R-test-eventsource**（jsdom 无 EventSource，已知）：测试须 mock `subscribeSSE`（同 `page.test.tsx`），否则 jsdom `EventSource undefined`；`subscribeSSE` 本身 SSR/测试无 EventSource 静默跳过，但单测仍 mock 之以捕获 handler 做断言。
- **R-default-render**（渲染不回归）：仅改刷新触发机制，渲染 / 数据 shape 不变；AC2/AC4 守门既有 dashboard 渲染单测 + build 不破。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh  <!-- AC4：go vet + tsc -->
- **Unit**: bash tools/s2v-unit-test.sh  <!-- AC1/AC2/AC3：SSE 驱动 refetch + 慢兜底 + unsub 清理 -->
- **Runtime smoke**: `pnpm -C console-web build` 过（dashboard 路由 `/observability` 编译）；另默认起 console-api + console-web dev / build 预览手动核对 dashboard 仍渲染 5 链路（渲染不回归）  <!-- AC4；主 Agent 跑 build 留证据 -->

## 10. Completion Notes

- **完成日期**：2026-05-30
- **改动文件**：
  - `console-web/src/features/observability/observability-dashboard-page.tsx`（修改：import `useEffect`/`useQueryClient`/`subscribeSSE`；`refetchInterval` 5000→30000；加 `useEffect` SSE 订阅（过滤 `mock-heartbeat`）→ `invalidateQueries`；header badge `自动刷新 · 5s`→`SSE · 实时`）
  - `console-web/src/features/observability/observability-dashboard-page.test.tsx`（新增：TEST-7.4.1/7.4.2/7.4.3 —— 真实事件 refetch / heartbeat 过滤 / 卸载 unsub）
- **commit 列表**：
  - `d3d6e50` test(observability): 加 TEST-7.4.1~7.4.3 dashboard SSE 刷新 RED 测试
  - `492da82` feat(observability): dashboard SSE 事件驱动刷新（过滤 heartbeat）+ 5s→30s 慢兜底 + badge
- **§9 Verification 结果**：
  - install: ✅（bash tools/s2v-install.sh — pnpm install 4.2s 全过；**pnpm-lock 零改**，无新依赖）
  - typecheck: ✅（bash tools/s2v-typecheck.sh — go vet ./... + console-web tsc --noEmit，exit 0；新 useQueryClient/subscribeSSE import 类型面通过）
  - unit-test: ✅ console-web vitest **25 文件 / 110 passed**（含 TEST-7.4.1/2/3；较前 24/107 增 1 文件 3 测）+ console-api go test 全包 ok（无 Go 改动）
  - runtime-smoke: ✅ `pnpm -C console-web build` 过，dashboard 路由 `/observability` 编译出（渲染不回归；既有 dashboard 渲染单测 + a11y 测全绿）
- **剩余风险 / 未做项**：无（纯前端刷新机制改造）；`<EventStream>` 共享组件抽取（task-7.2 §5.3 可选第二半）仍留 v1.x；push-P95<1s 性能 smoke 属 task-7.3 范畴
- **下游 task 影响**：无（仅改 dashboard 刷新触发机制，不改 `subscribeSSE` client / `getAggregated` / 聚合数据 shape / 其余 SSE 消费方）
