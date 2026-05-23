// task-3.2 §7 TEST-3.2.2 (AC2): WorkspaceDetailPage workspace 内文件 allow/deny
// glob 编辑 + ConfirmDialog 双因子自动注入 X-Confirm/?confirm=true
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, waitFor, fireEvent } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";
import WorkspaceDetailPage from "./workspace-detail-page";

function wrapper({ children }: { children: ReactNode }) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;
}

const mockWorkspace = {
  workspace_id: "ws-1",
  name: "test-ws",
  root_path: "/tmp/test",
  status: "ready",
  config_snapshot: { allowlist: ["**/*.go"], denylist: ["**/vendor/**"] },
  created_at: "2026-01-02T03:04:05.000Z",
  updated_at: "2026-01-02T03:04:05.000Z",
};

describe("TEST-3.2.2: WorkspaceDetailPage allow/deny glob 编辑 + ConfirmDialog 双因子 (AC2)", () => {
  beforeEach(() => {
    global.fetch = vi.fn(async (url: string | URL | Request, init?: RequestInit) => {
      const u = url.toString();
      if (u.includes("/api/v1/workspaces/ws-1") && u.includes("/config") === false && init?.method !== "PATCH") {
        return { ok: true, status: 200, text: async () => "", json: async () => mockWorkspace } as Response;
      }
      if (u.includes("/api/v1/workspaces/ws-1/config") && init?.method === "PATCH") {
        return { ok: true, status: 200, text: async () => "", json: async () => mockWorkspace } as Response;
      }
      if (u.includes("/api/v1/jobs")) {
        return { ok: true, status: 200, text: async () => "", json: async () => [] } as Response;
      }
      throw new Error(`unexpected fetch: ${u}`);
    }) as unknown as typeof fetch;
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("渲染 workspace 内文件 allow/deny glob list (来自 config_snapshot)", async () => {
    render(<WorkspaceDetailPage params={{ id: "ws-1" }} />, { wrapper });
    await waitFor(() => {
      expect(screen.getByText("**/*.go")).toBeInTheDocument();
      expect(screen.getByText("**/vendor/**")).toBeInTheDocument();
    });
  });

  it("点保存 → ConfirmDialog 出现；取消 → fetch PATCH 不被调", async () => {
    render(<WorkspaceDetailPage params={{ id: "ws-1" }} />, { wrapper });
    await waitFor(() => expect(screen.getByText("**/*.go")).toBeInTheDocument());

    const saveBtn = screen.getByRole("button", { name: /保存|save/i });
    fireEvent.click(saveBtn);

    await waitFor(() => {
      expect(screen.getByTestId("confirm-dialog")).toBeInTheDocument();
    });

    const cancelBtn = screen.getByTestId("confirm-dialog-cancel");
    fireEvent.click(cancelBtn);

    await new Promise((r) => setTimeout(r, 50));
    const fetchMock = global.fetch as unknown as ReturnType<typeof vi.fn>;
    const calls = fetchMock.mock.calls as Array<[string | URL, RequestInit | undefined]>;
    const patchCall = calls.find((c) => c[1]?.method === "PATCH");
    expect(patchCall).toBeUndefined();
  });

  it("点保存 → 确认 → fetch PATCH /workspaces/ws-1/config 带 X-Confirm + ?confirm=true (双因子)", async () => {
    render(<WorkspaceDetailPage params={{ id: "ws-1" }} />, { wrapper });
    await waitFor(() => expect(screen.getByText("**/*.go")).toBeInTheDocument());

    const saveBtn = screen.getByRole("button", { name: /保存|save/i });
    fireEvent.click(saveBtn);

    await waitFor(() => expect(screen.getByTestId("confirm-dialog")).toBeInTheDocument());

    const confirmBtn = screen.getByTestId("confirm-dialog-confirm");
    fireEvent.click(confirmBtn);

    await waitFor(() => {
      const fetchMock = global.fetch as unknown as ReturnType<typeof vi.fn>;
      const calls = fetchMock.mock.calls as Array<[string | URL, RequestInit | undefined]>;
      const patchCall = calls.find((c) => c[1]?.method === "PATCH");
      expect(patchCall).toBeDefined();
      const [url, init] = patchCall!;
      expect(String(url)).toContain("/api/v1/workspaces/ws-1/config");
      expect(String(url)).toContain("confirm=true");
      const headers = init?.headers as Record<string, string>;
      expect(headers["X-Confirm"]).toBe("yes");
    });
  });
});
