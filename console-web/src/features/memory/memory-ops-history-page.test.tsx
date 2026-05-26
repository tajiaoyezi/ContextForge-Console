// task-5.1 §7 TEST-5.1.5-fe (AC5): MemoryOpsHistoryPage 渲染 operation records
// 每条含 schema_version "v1" badge。
//
// PR-D (v0.8 2026-05-27 ADR-021): 主数据源切到
// /api/v1/observability/events?event_type=memory.*；fallback 保 /memory-ops/history。
// 测试覆盖：
//   a) events 成功 → 渲染 3 项 (mapEventsToRecords payload_json.op 优先)
//   b) events 5xx → fallback 拉 /memory-ops/history 渲染同 3 项 + 显 fallback badge
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";
import MemoryOpsHistoryPage from "./memory-ops-history-page";

function wrapper({ children }: { children: ReactNode }) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;
}

// ADR-021 桥接事件 fixture：4 op types 各 1 (pin / unpin / deprecate / soft_delete)
const mockEvents = [
  {
    event_id: "evt-mem-1",
    event_type: "memory.pin",
    severity: "info",
    source: "memory",
    message: "memory pinned",
    timestamp: "2026-01-02T03:04:05.000Z",
    trace_id: null,
    job_id: null,
    payload_json: {
      op: "pin",
      memory_id: "mem-mock-1",
      actor: "console-local",
      schema_version: "v1",
    },
  },
  {
    event_id: "evt-mem-2",
    event_type: "memory.deprecate",
    severity: "info",
    source: "memory",
    message: "memory deprecated",
    timestamp: "2026-01-02T03:04:06.000Z",
    trace_id: null,
    job_id: null,
    payload_json: {
      op: "deprecate",
      memory_id: "mem-mock-2",
      actor: "console-local",
      schema_version: "v1",
    },
  },
  {
    event_id: "evt-mem-3",
    event_type: "memory.soft_delete",
    severity: "warn",
    source: "memory",
    message: "memory soft-deleted",
    timestamp: "2026-01-02T03:04:07.000Z",
    trace_id: null,
    job_id: null,
    payload_json: {
      op: "soft_delete",
      memory_id: "mem-mock-1",
      actor: "console-local",
      schema_version: "v1",
    },
  },
];

// memory-ops/history fixture (fallback 才用)
const mockHistoryRecords = [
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

describe("TEST-5.1.5-fe / PR-D: MemoryOpsHistoryPage events 主路径 (ADR-021)", () => {
  beforeEach(() => {
    global.fetch = vi.fn(async (url: string | URL | Request) => {
      const u = url.toString();
      if (u.includes("/api/v1/observability/events")) {
        // 主路径返 200 + 3 events
        return {
          ok: true,
          status: 200,
          text: async () => "",
          json: async () => mockEvents,
        } as Response;
      }
      if (u.includes("/api/v1/memory-ops/history")) {
        // 主路径成功时不应被调
        throw new Error("fallback memory-ops/history 不应被调用");
      }
      throw new Error(`unexpected fetch: ${u}`);
    }) as unknown as typeof fetch;
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("events 200 → 渲染 3 个 operation-history-item + 不调 fallback", async () => {
    render(<MemoryOpsHistoryPage />, { wrapper });
    await waitFor(() => {
      const items = screen.getAllByTestId("operation-history-item");
      expect(items).toHaveLength(3);
    });
    // 不应显 fallback badge
    expect(screen.queryByTestId("memory-history-fallback-badge")).toBeNull();
  });

  it("每条 record 渲染 schema_version 'v1' badge (payload_json.schema_version 透传)", async () => {
    render(<MemoryOpsHistoryPage />, { wrapper });
    await waitFor(() => {
      const badges = screen.getAllByTestId("schema-version-badge");
      expect(badges).toHaveLength(3);
      badges.forEach((b) => {
        expect(b.textContent).toContain("v1");
      });
    });
  });

  it("op_type 三种 zh-CN label：置顶 / 弃用 / 软删除（events.payload_json.op 优先）", async () => {
    render(<MemoryOpsHistoryPage />, { wrapper });
    await waitFor(() => {
      expect(screen.getByText("置顶")).toBeInTheDocument();
      expect(screen.getByText("弃用")).toBeInTheDocument();
      expect(screen.getByText("软删除")).toBeInTheDocument();
    });
  });
});

describe("PR-D fallback: events 5xx → /memory-ops/history 兜底", () => {
  beforeEach(() => {
    global.fetch = vi.fn(async (url: string | URL | Request) => {
      const u = url.toString();
      if (u.includes("/api/v1/observability/events")) {
        return {
          ok: false,
          status: 502,
          text: async () => "events bridge offline",
          json: async () => ({}),
        } as Response;
      }
      if (u.includes("/api/v1/memory-ops/history")) {
        return {
          ok: true,
          status: 200,
          text: async () => "",
          json: async () => mockHistoryRecords,
        } as Response;
      }
      throw new Error(`unexpected fetch: ${u}`);
    }) as unknown as typeof fetch;
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("events 失败 → fallback 拉 memory-ops/history → 渲染 3 项 + 显 fallback badge", async () => {
    render(<MemoryOpsHistoryPage />, { wrapper });
    await waitFor(() => {
      const items = screen.getAllByTestId("operation-history-item");
      expect(items).toHaveLength(3);
    });
    expect(screen.getByTestId("memory-history-fallback-badge")).toBeInTheDocument();
  });
});
