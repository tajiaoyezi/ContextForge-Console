import { describe, it, expect, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";
import DashboardPage from "./page";

// useQuery + subscribeSSE → 须 QueryProvider 包裹 + SSE mock 防 jsdom EventSource missing
vi.mock("@/lib/api/sse", () => ({
  subscribeSSE: () => () => {},
}));
vi.mock("@/lib/api/core-health", () => ({
  getCoreHealth: () => new Promise(() => {}),
}));
vi.mock("@/lib/api/jobs", () => ({
  listJobs: () => new Promise(() => {}),
}));
// PR-B (v0.8 2026-05-27): 4 占位真接 BFF — 3 新 client 须 mock 防 fetch fail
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

// SCEN-1.5.1 / AC1 (i18n 2026-05-24: Dashboard → 仪表盘)
describe("TEST-1.5.1: Dashboard page renders without error", () => {
  it("renders 仪表盘 text", () => {
    render(<DashboardPage />, { wrapper });
    expect(screen.getByTestId("dashboard-page")).toHaveTextContent("仪表盘");
  });
});
