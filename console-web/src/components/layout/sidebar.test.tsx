import { describe, it, expect, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { Sidebar } from "./sidebar";

vi.mock("next/navigation", () => ({
  usePathname: () => "/",
}));

// Sidebar 内 CoreHealthCard 真接 BFF 后用 useQuery → 必须 QueryProvider 包裹（reskin 2026-05-24）
function wrapper({ children }: { children: ReactNode }) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return <QueryClientProvider client={qc}>{children}</QueryClientProvider>;
}

// SCEN-1.5.5 / AC5 — task-5.1 加 Memory 链接（8 项；reviewer PR #47 n-2: 删除冗余 /memory-ops legacy 入口，已 redirect 至 /memory/ops-history）。
// 用 aria-label 而非 textContent 校核 — redesign 后 Link 内含 icon + label + kbd 三段，
// textContent 会拼成 "仪表盘1" 等。aria-label 是 SR 真正读出的 nav 名，是契约的 spirit。
// i18n 2026-05-24: 8 项 label 全 zh-CN。
describe("TEST-1.5.5: Sidebar contains 8 navigation entries (含 task-5.1 Memory，删除 /memory-ops legacy)", () => {
  it("renders all 8 page links", () => {
    render(<Sidebar />, { wrapper });
    const links = screen.getAllByRole("link");
    expect(links).toHaveLength(8);
    expect(links.map((l) => l.getAttribute("aria-label"))).toEqual([
      "仪表盘",
      "工作区",
      "索引任务",
      "搜索实验室",
      "记忆",
      "评测报告",
      "可观测性",
      "设置",
    ]);
  });
});
