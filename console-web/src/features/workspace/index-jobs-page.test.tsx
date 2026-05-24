// task-3.2 §7 TEST-3.2.3 (AC3): IndexJobsPage 列表 + 详情 + SSE 订阅
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";
import IndexJobsPage from "./index-jobs-page";

function wrapper({ children }: { children: ReactNode }) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;
}

const mockJob = {
  job_id: "job-1",
  workspace_id: "ws-1",
  trigger_source: "console",
  status: "running" as const,
  stage: "parse",
  processed_files: 5,
  total_files: 100,
  failed_files: [],
  skipped_files: [],
  error_message: null,
  started_at: "2026-01-02T03:04:05.000Z",
  finished_at: null,
  last_heartbeat_at: "2026-01-02T03:04:05.000Z",
};

describe("TEST-3.2.3: IndexJobsPage 列表 + 详情 + SSE 订阅 (AC3)", () => {
  beforeEach(() => {
    global.fetch = vi.fn(async (url: string | URL | Request) => {
      const u = url.toString();
      if (u.includes("/api/v1/jobs")) {
        return { ok: true, status: 200, text: async () => "", json: async () => [mockJob] } as Response;
      }
      throw new Error(`unexpected fetch: ${u}`);
    }) as unknown as typeof fetch;
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("渲染 jobs 列表 + status badge + stage progress", async () => {
    render(<IndexJobsPage />, { wrapper });
    await waitFor(() => {
      expect(screen.getByText("job-1")).toBeInTheDocument();
      // status badge
      expect(screen.getAllByTestId("job-status-badge").length).toBeGreaterThan(0);
      // stage progress 含 stage 名 + 数字（i18n 后 "parse" → "解析"）
      const progress = screen.getAllByTestId("job-stage-progress")[0];
      expect(progress.textContent).toMatch(/解析|parse/i);
      expect(progress.textContent).toContain("5");
      expect(progress.textContent).toContain("100");
    });
  });
});
