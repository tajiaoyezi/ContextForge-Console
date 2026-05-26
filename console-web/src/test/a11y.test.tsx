// a11y baseline (PR-9): 主要组件跑 axe-core scan 守门 a11y 违规。
// 注：jsdom 不渲染 paint，axe color-contrast / focus-visible 等视觉规则会跳过；
// 本 test 主要守 aria attribute / role hierarchy / label 缺失类 violations。
import { describe, it, expect, vi } from "vitest";
import { render } from "@testing-library/react";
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
  getCoreHealth: () => new Promise(() => {}),
}));
vi.mock("@/lib/api/jobs", () => ({
  listJobs: () => new Promise(() => {}),
}));

function wrapper({ children }: { children: ReactNode }) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return <QueryClientProvider client={qc}>{children}</QueryClientProvider>;
}

describe("a11y baseline · 主要组件 axe-core scan", () => {
  it("Sidebar 无 a11y violation", async () => {
    const { container } = render(<Sidebar />, { wrapper });
    const results = await axe(container);
    expect(results.violations).toEqual([]);
  });

  it("Dashboard page 无 a11y violation", async () => {
    const { container } = render(<DashboardPage />, { wrapper });
    const results = await axe(container);
    expect(results.violations).toEqual([]);
  });

  it("CommandPalette open 无 a11y violation", async () => {
    const { container } = render(<CommandPalette open onOpenChange={() => {}} />);
    const results = await axe(container);
    expect(results.violations).toEqual([]);
  });
});
