// a11y baseline (PR-9): 主要组件跑 axe-core scan 守门 a11y 违规。
// 注：jsdom 不渲染 paint，axe color-contrast / focus-visible 等视觉规则会跳过；
// 本 test 主要守 aria attribute / role hierarchy / label 缺失类 violations。
import { describe, it, expect, vi } from "vitest";
import { render, act } from "@testing-library/react";
import { axe } from "vitest-axe";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";

import { Sidebar } from "@/components/layout/sidebar";
import { CommandPalette } from "@/components/layout/command-palette";
import DashboardPage from "@/app/page";

// 直接 assert violations 数组（避开 vitest-axe matchers re-export 与 isolatedModules 冲突）

vi.mock("next/navigation", () => ({
  useRouter: () => ({ push: vi.fn() }),
  usePathname: () => "/",
}));
vi.mock("next-themes", () => ({
  useTheme: () => ({ setTheme: vi.fn() }),
}));
vi.mock("@/lib/api/sse", () => ({
  subscribeSSE: () => () => {},
}));
vi.mock("@/lib/api/core-health", () => ({
  // Sidebar 与 DashboardPage 均消费 core-health；两个查询都需 never-resolving，
  // 否则走真实 fetch → isError → 异步 settle 触发 act() 告警。
  getCoreHealth: () => new Promise(() => {}),
  getDetailedCoreHealth: () => new Promise(() => {}),
}));
vi.mock("@/lib/api/jobs", () => ({
  listJobs: () => new Promise(() => {}),
}));
// DashboardPage 还消费 chunk-stats / queries / eval 三个 api；与 core-health/jobs 同款
// never-resolving promise 让所有 query 永远 pending，避免 axe 扫描期间触发 refetch/retry
// 的状态更新（act 告警的根因之一，配合下方 renderInAct / axeInAct 彻底消除）。
vi.mock("@/lib/api/chunk-stats", () => ({
  getChunkStats: () => new Promise(() => {}),
}));
vi.mock("@/lib/api/queries", () => ({
  listRecentQueries: () => new Promise(() => {}),
}));
vi.mock("@/lib/api/eval", () => ({
  listRecentEvalRuns: () => new Promise(() => {}),
}));

function wrapper({ children }: { children: ReactNode }) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return <QueryClientProvider client={qc}>{children}</QueryClientProvider>;
}

// renderInAct 包裹 render + flush 微任务，避免 Next Link / react-query mount 后的
// 异步状态更新在测试函数返回后才 settle，触发 "not wrapped in act()" 告警。
async function renderInAct(ui: React.ReactElement) {
  // act 的 async 回调 return 值会作为 act 的返回值，避免中间变量的显式泛型标注
  // （testing-library render 的 Queries 泛型推断与 RenderResult 默认泛型不兼容）
  return await act(async () => {
    const rendered = render(ui, { wrapper });
    // flush microtask queue：让 react-query / Next Link mount 期的异步状态更新 settle
    await new Promise((r) => setTimeout(r, 0));
    return rendered;
  });
}

// axeInAct 包裹 axe 扫描：axe-core 异步遍历 DOM 期间可能触发 react-query refetch
// 调度的状态更新，同样需 act 包裹避免告警。
async function axeInAct(container: HTMLElement) {
  return await act(async () => {
    return await axe(container);
  });
}

describe("a11y baseline · 主要组件 axe-core scan", () => {
  it("Sidebar 无 a11y violation", async () => {
    const { container } = await renderInAct(<Sidebar />);
    const results = await axeInAct(container);
    expect(results.violations).toEqual([]);
  });

  it("Dashboard page 无 a11y violation", async () => {
    const { container } = await renderInAct(<DashboardPage />);
    const results = await axeInAct(container);
    expect(results.violations).toEqual([]);
  });

  it("CommandPalette open 无 a11y violation", async () => {
    const { container } = await renderInAct(<CommandPalette open onOpenChange={() => {}} />);
    const results = await axeInAct(container);
    expect(results.violations).toEqual([]);
  });
});
