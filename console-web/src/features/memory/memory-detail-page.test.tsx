// task-5.1 §7 TEST-5.1.2~5.1.4 + 5.1.6-fe: MemoryDetailPage 治理操作 +
// ConfirmDialog 双因子注入 + content_preview 空时显示"Preview 已禁用"占位。
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, waitFor, fireEvent } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";
import MemoryDetailPage from "./memory-detail-page";

function wrapper({ children }: { children: ReactNode }) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;
}

const mockMemoryPreviewOff = {
  memory_id: "mem-mock-1",
  agent_scope: "agent-mock/global",
  content_preview: "", // preview off → 空（task-2.1 PreviewMiddleware / MaybeRedactPreview 清空）
  source_type: "conversation",
  source_ref: "session-mock-1",
  created_at: "2026-01-02T03:04:05.000Z",
  updated_at: "2026-01-02T03:04:05.000Z",
  hit_count: 5,
  status: "active",
};

const mockMemoryPreviewOn = {
  ...mockMemoryPreviewOff,
  content_preview: "remembered: prefer table-driven tests",
};

function mockGetReturn(mem: typeof mockMemoryPreviewOff) {
  return async (url: string | URL | Request, init?: RequestInit) => {
    const u = url.toString();
    if (u.includes("/api/v1/memory/mem-mock-1") && (!init || init.method === undefined || init.method === "GET")) {
      return {
        ok: true,
        status: 200,
        text: async () => "",
        json: async () => mem,
      } as Response;
    }
    if (u.includes("/api/v1/memory/mem-mock-1/pin") && init?.method === "POST") {
      return { ok: true, status: 200, text: async () => "", json: async () => ({ status: "pinned" }) } as Response;
    }
    if (u.includes("/api/v1/memory/mem-mock-1/deprecate") && init?.method === "POST") {
      return { ok: true, status: 200, text: async () => "", json: async () => ({ status: "deprecated" }) } as Response;
    }
    if (u.includes("/api/v1/memory/mem-mock-1/soft-delete") && init?.method === "POST") {
      return { ok: true, status: 200, text: async () => "", json: async () => ({ status: "soft_deleted" }) } as Response;
    }
    // PR-D (v0.8 2026-05-27 ADR-021): events client mock — memory-detail-page 当前不直消费
    // events，留此 mock 防未来该页加 per-memory 操作历史 section 时 jsdom 拒 fetch 报噪。
    if (u.includes("/api/v1/observability/events")) {
      return {
        ok: true,
        status: 200,
        text: async () => "",
        json: async () => [],
      } as Response;
    }
    throw new Error(`unexpected fetch: ${u}`);
  };
}

describe("TEST-5.1.2-fe: MemoryDetailPage 渲染 source + 三按钮 (AC2)", () => {
  beforeEach(() => {
    global.fetch = vi.fn(mockGetReturn(mockMemoryPreviewOff)) as unknown as typeof fetch;
  });
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("渲染 source_type / source_ref + 三按钮 (pin/deprecate/soft-delete)", async () => {
    render(<MemoryDetailPage params={{ id: "mem-mock-1" }} />, { wrapper });
    await waitFor(() => {
      expect(screen.getByText("conversation")).toBeInTheDocument();
      expect(screen.getByText("session-mock-1")).toBeInTheDocument();
    });
    expect(screen.getByTestId("memory-pin-btn")).toBeInTheDocument();
    expect(screen.getByTestId("memory-deprecate-btn")).toBeInTheDocument();
    expect(screen.getByTestId("memory-soft-delete-btn")).toBeInTheDocument();
  });
});

describe("TEST-5.1.3-fe: Pin button 不弹 ConfirmDialog (非破坏性)", () => {
  beforeEach(() => {
    global.fetch = vi.fn(mockGetReturn(mockMemoryPreviewOff)) as unknown as typeof fetch;
  });
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("点 Pin 按钮 → 直接 POST /memory/:id/pin → 不弹 ConfirmDialog + 不带 X-Confirm/?confirm=true", async () => {
    render(<MemoryDetailPage params={{ id: "mem-mock-1" }} />, { wrapper });
    await waitFor(() => expect(screen.getByTestId("memory-pin-btn")).toBeInTheDocument());

    fireEvent.click(screen.getByTestId("memory-pin-btn"));

    // ConfirmDialog 不弹
    await new Promise((r) => setTimeout(r, 50));
    expect(screen.queryByTestId("confirm-dialog")).toBeNull();

    await waitFor(() => {
      const fetchMock = global.fetch as unknown as ReturnType<typeof vi.fn>;
      const calls = fetchMock.mock.calls as Array<[string | URL, RequestInit | undefined]>;
      const pinCall = calls.find(
        (c) => c[1]?.method === "POST" && String(c[0]).includes("/memory/mem-mock-1/pin")
      );
      expect(pinCall).toBeDefined();
      const [url, init] = pinCall!;
      // pin 不应带 X-Confirm 或 confirm=true（非破坏性）
      expect(String(url)).not.toContain("confirm=true");
      const headers = (init?.headers ?? {}) as Record<string, string>;
      expect(headers["X-Confirm"]).toBeUndefined();
    });
  });
});

describe("TEST-5.1.4-fe: Deprecate 按钮 → ConfirmDialog → 确认后 POST 带双因子 (AC4)", () => {
  beforeEach(() => {
    global.fetch = vi.fn(mockGetReturn(mockMemoryPreviewOff)) as unknown as typeof fetch;
  });
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("点 Deprecate → 弹 ConfirmDialog → 确认 → POST /deprecate 带 X-Confirm + ?confirm=true", async () => {
    render(<MemoryDetailPage params={{ id: "mem-mock-1" }} />, { wrapper });
    await waitFor(() => expect(screen.getByTestId("memory-deprecate-btn")).toBeInTheDocument());

    fireEvent.click(screen.getByTestId("memory-deprecate-btn"));

    await waitFor(() => {
      expect(screen.getByTestId("confirm-dialog")).toBeInTheDocument();
    });

    fireEvent.click(screen.getByTestId("confirm-dialog-confirm"));

    await waitFor(() => {
      const fetchMock = global.fetch as unknown as ReturnType<typeof vi.fn>;
      const calls = fetchMock.mock.calls as Array<[string | URL, RequestInit | undefined]>;
      const postCall = calls.find(
        (c) => c[1]?.method === "POST" && String(c[0]).includes("/memory/mem-mock-1/deprecate")
      );
      expect(postCall).toBeDefined();
      const [url, init] = postCall!;
      expect(String(url)).toContain("confirm=true");
      const headers = (init?.headers ?? {}) as Record<string, string>;
      expect(headers["X-Confirm"]).toBe("yes");
    });
  });

  it("点 Deprecate → 取消 ConfirmDialog → 不发 POST", async () => {
    render(<MemoryDetailPage params={{ id: "mem-mock-1" }} />, { wrapper });
    await waitFor(() => expect(screen.getByTestId("memory-deprecate-btn")).toBeInTheDocument());

    fireEvent.click(screen.getByTestId("memory-deprecate-btn"));
    await waitFor(() => expect(screen.getByTestId("confirm-dialog")).toBeInTheDocument());

    fireEvent.click(screen.getByTestId("confirm-dialog-cancel"));

    await new Promise((r) => setTimeout(r, 50));
    const fetchMock = global.fetch as unknown as ReturnType<typeof vi.fn>;
    const calls = fetchMock.mock.calls as Array<[string | URL, RequestInit | undefined]>;
    const postCall = calls.find(
      (c) => c[1]?.method === "POST" && String(c[0]).includes("/deprecate")
    );
    expect(postCall).toBeUndefined();
  });
});

describe("TEST-5.1.6-fe: content_preview 空 → 显示 'Preview 已禁用' 占位 (AC6)", () => {
  beforeEach(() => {
    global.fetch = vi.fn(mockGetReturn(mockMemoryPreviewOff)) as unknown as typeof fetch;
  });
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("PreviewMiddleware off (content_preview='') → 显示 memory-preview-disabled 占位", async () => {
    render(<MemoryDetailPage params={{ id: "mem-mock-1" }} />, { wrapper });
    await waitFor(() => {
      expect(screen.getByTestId("memory-preview-disabled")).toBeInTheDocument();
      expect(screen.queryByTestId("memory-content-preview")).toBeNull();
    });
  });
});

describe("TEST-5.1.6-fe-on: content_preview 非空 → 显示原始 preview 内容", () => {
  beforeEach(() => {
    global.fetch = vi.fn(mockGetReturn(mockMemoryPreviewOn)) as unknown as typeof fetch;
  });
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("PreviewMiddleware on (content_preview 非空) → 显示 memory-content-preview", async () => {
    render(<MemoryDetailPage params={{ id: "mem-mock-1" }} />, { wrapper });
    await waitFor(() => {
      expect(screen.getByTestId("memory-content-preview")).toBeInTheDocument();
      expect(screen.queryByTestId("memory-preview-disabled")).toBeNull();
    });
    expect(screen.getByText("remembered: prefer table-driven tests")).toBeInTheDocument();
  });
});
