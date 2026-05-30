// task-7.4 (审计 P3) —— dashboard SSE 事件驱动刷新单测。
// SCEN-7.4.1 覆盖 AC1（真实事件→refetch）/ AC2（heartbeat 过滤不刷）/ AC3（卸载 unsub）。
// 无现成 SSE-refetch 测试可镜像：捕获 subscribeSSE handler + getAggregated mockResolvedValue
// （须 resolve 合法 AggregatedView 使 query 有 active observer，否则 invalidate 不触发 refetch）。

import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, waitFor, act } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";
import type { SSEHandler, ObservabilityEvent } from "@/lib/api/sse";

import ObservabilityDashboardPage from "./observability-dashboard-page";
import { getAggregated } from "@/lib/api/observability";

let capturedHandler: SSEHandler | undefined;
const unsubSpy = vi.fn();

vi.mock("@/lib/api/sse", () => ({
  subscribeSSE: vi.fn((h: SSEHandler) => {
    capturedHandler = h;
    return unsubSpy;
  }),
}));
vi.mock("@/lib/api/observability", () => ({
  getAggregated: vi.fn(),
}));

function wrapper({ children }: { children: ReactNode }) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return <QueryClientProvider client={qc}>{children}</QueryClientProvider>;
}

function evt(event_type: string): ObservabilityEvent {
  return {
    event_id: "e1",
    event_type,
    severity: "info",
    source: "jobs",
    message: "m",
    timestamp: "2026-05-30T10:00:00Z",
    trace_id: null,
    job_id: null,
  };
}

const mockGetAggregated = getAggregated as ReturnType<typeof vi.fn>;

describe("task-7.4: dashboard SSE 事件驱动刷新", () => {
  beforeEach(() => {
    capturedHandler = undefined;
    unsubSpy.mockClear();
    mockGetAggregated.mockReset();
    mockGetAggregated.mockResolvedValue({ chains: {} });
  });

  it("TEST-7.4.1: 真实链路事件触发 getAggregated refetch", async () => {
    render(<ObservabilityDashboardPage />, { wrapper });
    await waitFor(() => expect(mockGetAggregated).toHaveBeenCalledTimes(1));
    expect(capturedHandler).toBeTypeOf("function"); // 组件已订阅 SSE
    act(() => capturedHandler!(evt("job_completed")));
    await waitFor(() => expect(mockGetAggregated).toHaveBeenCalledTimes(2));
  });

  it("TEST-7.4.2: mock-heartbeat 事件不触发 refetch（空闲不打后端）", async () => {
    render(<ObservabilityDashboardPage />, { wrapper });
    await waitFor(() => expect(mockGetAggregated).toHaveBeenCalledTimes(1));
    expect(capturedHandler).toBeTypeOf("function");
    act(() => capturedHandler!(evt("mock-heartbeat")));
    // 等一拍确认无额外 refetch
    await new Promise((r) => setTimeout(r, 50));
    expect(mockGetAggregated).toHaveBeenCalledTimes(1);
  });

  it("TEST-7.4.3: 卸载调 unsub 清理订阅", async () => {
    const { unmount } = render(<ObservabilityDashboardPage />, { wrapper });
    await waitFor(() => expect(mockGetAggregated).toHaveBeenCalledTimes(1));
    unmount();
    expect(unsubSpy).toHaveBeenCalled();
  });
});
