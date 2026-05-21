import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { renderHook, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useHealthQuery } from "./use-health-query";
import type { ReactNode } from "react";

function wrapper({ children }: { children: ReactNode }) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  );
}

// SCEN-1.5.2 / AC2
// task-1.3 尚未 merge，先用 mock 验证 TanStack Query 链路
// TODO: task-1.3 merge 后替换为真实 console-api 调用测试
describe("TEST-1.5.2: useHealthQuery fetches from console-api", () => {
  beforeEach(() => {
    global.fetch = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ status: "ok" }),
    });
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("returns health data on success", async () => {
    const { result } = renderHook(() => useHealthQuery(), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toEqual({ status: "ok" });
    expect(global.fetch).toHaveBeenCalledWith(
      expect.stringContaining("/healthz")
    );
  });
});
