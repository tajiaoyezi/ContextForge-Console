// task-5.1 §7 TEST-5.1.1-fe (AC1): MemoryListPage mount → listMemory mock →
// 渲染 N 个 MemoryListItem；filter 含 agent_id 必填。
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";
import MemoryListPage from "./memory-list-page";

function wrapper({ children }: { children: ReactNode }) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;
}

const mockMemoryA = {
  memory_id: "mem-mock-1",
  agent_scope: "agent-mock/global",
  content_preview: "",
  source_type: "conversation",
  source_ref: "session-mock-1",
  created_at: "2026-01-02T03:04:05.000Z",
  updated_at: "2026-01-02T03:04:05.000Z",
  hit_count: 5,
  status: "active",
};
const mockMemoryB = { ...mockMemoryA, memory_id: "mem-mock-2", hit_count: 2 };

describe("TEST-5.1.1-fe: MemoryListPage 列表 (AC1)", () => {
  beforeEach(() => {
    global.fetch = vi.fn(async (url: string | URL | Request) => {
      const u = url.toString();
      if (u.includes("/api/v1/memory") && u.includes("agent_id=")) {
        return {
          ok: true,
          status: 200,
          text: async () => "",
          json: async () => [mockMemoryA, mockMemoryB],
        } as Response;
      }
      throw new Error(`unexpected fetch: ${u}`);
    }) as unknown as typeof fetch;
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("mount 后调 GET /api/v1/memory?agent_id=... 并渲染 2 个 MemoryListItem", async () => {
    render(<MemoryListPage />, { wrapper });

    await waitFor(() => {
      const items = screen.getAllByTestId("memory-list-item");
      expect(items).toHaveLength(2);
    });

    const fetchMock = global.fetch as unknown as ReturnType<typeof vi.fn>;
    const calls = fetchMock.mock.calls as Array<[string | URL, RequestInit | undefined]>;
    const getCall = calls.find((c) => String(c[0]).includes("/api/v1/memory") && (!c[1] || c[1].method === undefined));
    expect(getCall).toBeDefined();
    expect(String(getCall![0])).toContain("agent_id=");
    expect(String(getCall![0])).toContain("scope=session");
  });

  it("列表渲染 memory_id 链接（点击跳详情）+ status badge", async () => {
    render(<MemoryListPage />, { wrapper });
    await waitFor(() => {
      expect(screen.getByText("mem-mock-1")).toBeInTheDocument();
    });
    // status badge 渲染 active 文本（badge 由 MemoryListItem 渲染；i18n 后 → "活跃"）
    const activeBadges = screen.getAllByText(/活跃|active/i);
    expect(activeBadges.length).toBeGreaterThanOrEqual(1);
  });
});
