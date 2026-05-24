// task-5.1 §7 TEST-5.1.5-fe (AC5): MemoryOpsHistoryPage 渲染 operation records
// 每条含 schema_version "v1" badge。
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";
import MemoryOpsHistoryPage from "./memory-ops-history-page";

function wrapper({ children }: { children: ReactNode }) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;
}

const mockRecords = [
  {
    id: "memop-1",
    memory_id: "mem-mock-1",
    op_type: "pin",
    actor: "console-local",
    created_at: "2026-01-02T03:04:05.000Z",
    schema_version: "v1",
    metadata: {},
  },
  {
    id: "memop-2",
    memory_id: "mem-mock-2",
    op_type: "deprecate",
    actor: "console-local",
    created_at: "2026-01-02T03:04:06.000Z",
    schema_version: "v1",
    metadata: {},
  },
  {
    id: "memop-3",
    memory_id: "mem-mock-1",
    op_type: "soft_delete",
    actor: "console-local",
    created_at: "2026-01-02T03:04:07.000Z",
    schema_version: "v1",
    metadata: {},
  },
];

describe("TEST-5.1.5-fe: MemoryOpsHistoryPage 列 records + schema_version badge (AC5)", () => {
  beforeEach(() => {
    global.fetch = vi.fn(async (url: string | URL | Request) => {
      const u = url.toString();
      if (u.includes("/api/v1/memory-ops/history")) {
        return {
          ok: true,
          status: 200,
          text: async () => "",
          json: async () => mockRecords,
        } as Response;
      }
      throw new Error(`unexpected fetch: ${u}`);
    }) as unknown as typeof fetch;
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("mount → 调 GET /memory-ops/history → 渲染 3 个 operation-history-item", async () => {
    render(<MemoryOpsHistoryPage />, { wrapper });
    await waitFor(() => {
      const items = screen.getAllByTestId("operation-history-item");
      expect(items).toHaveLength(3);
    });
  });

  it("每条 record 渲染 schema_version 'v1' badge", async () => {
    render(<MemoryOpsHistoryPage />, { wrapper });
    await waitFor(() => {
      const badges = screen.getAllByTestId("schema-version-badge");
      expect(badges).toHaveLength(3);
      badges.forEach((b) => {
        expect(b.textContent).toContain("v1");
      });
    });
  });

  it("op_type 三种颜色：pin / deprecate / soft_delete 文本均渲染（i18n 后中文 label）", async () => {
    render(<MemoryOpsHistoryPage />, { wrapper });
    await waitFor(() => {
      expect(screen.getByText(/置顶|pin/i)).toBeInTheDocument();
      expect(screen.getByText(/^(弃用|deprecate)$/i)).toBeInTheDocument();
      expect(screen.getByText(/软删除|soft_delete/i)).toBeInTheDocument();
    });
  });
});
