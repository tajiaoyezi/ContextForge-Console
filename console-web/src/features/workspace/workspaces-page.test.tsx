// task-3.2 §7 TEST-3.2.1 (AC1): WorkspacesPage 列表 + 创建/连接表单（RHF + Zod 校验）
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, waitFor, fireEvent } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";
import WorkspacesPage from "./workspaces-page";

function wrapper({ children }: { children: ReactNode }) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;
}

const mockWorkspace = {
  workspace_id: "ws-1",
  name: "test-ws",
  root_path: "/tmp/test",
  status: "ready",
  config_snapshot: { allowlist: [], denylist: [] },
  created_at: "2026-01-02T03:04:05.000Z",
  updated_at: "2026-01-02T03:04:05.000Z",
};

describe("TEST-3.2.1: WorkspacesPage 列表 + 创建/连接表单 (AC1)", () => {
  beforeEach(() => {
    global.fetch = vi.fn(async (url: string | URL | Request, init?: RequestInit) => {
      const u = url.toString();
      if (u.includes("/api/v1/workspaces") && (!init || init.method === undefined || init.method === "GET")) {
        return {
          ok: true,
          status: 200,
          text: async () => "",
          json: async () => [mockWorkspace],
        } as Response;
      }
      if (u.includes("/api/v1/workspaces") && init?.method === "POST") {
        return {
          ok: true,
          status: 201,
          text: async () => "",
          json: async () => ({ ...mockWorkspace, workspace_id: "ws-new", name: "new-ws" }),
        } as Response;
      }
      // /api/v1/jobs?workspace_id=... → 空数组
      if (u.includes("/api/v1/jobs")) {
        return { ok: true, status: 200, text: async () => "", json: async () => [] } as Response;
      }
      throw new Error(`unexpected fetch: ${u}`);
    }) as unknown as typeof fetch;
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("渲染 workspaces 列表 — 来自 GET /api/v1/workspaces", async () => {
    render(<WorkspacesPage />, { wrapper });
    await waitFor(() => {
      expect(screen.getByText("test-ws")).toBeInTheDocument();
    });
  });

  it("创建表单：填 name + root_path 后 submit 调 createWorkspace 走 POST /api/v1/workspaces", async () => {
    render(<WorkspacesPage />, { wrapper });
    await waitFor(() => expect(screen.getByText("test-ws")).toBeInTheDocument());

    const nameInput = screen.getByLabelText(/name/i) as HTMLInputElement;
    const rootInput = screen.getByLabelText(/root.path/i) as HTMLInputElement;
    fireEvent.change(nameInput, { target: { value: "new-ws" } });
    fireEvent.change(rootInput, { target: { value: "/tmp/new" } });

    const submitBtn = screen.getByRole("button", { name: /创建|create/i });
    fireEvent.click(submitBtn);

    await waitFor(() => {
      const fetchMock = global.fetch as unknown as ReturnType<typeof vi.fn>;
      const calls = fetchMock.mock.calls as Array<[string | URL, RequestInit | undefined]>;
      const postCall = calls.find((c) => c[1]?.method === "POST" && String(c[0]).includes("/workspaces"));
      expect(postCall).toBeDefined();
      expect(String(postCall![0])).toContain("/api/v1/workspaces");
    });
  });

  it("RHF + Zod 校验：name 空时 submit 不调 fetch POST", async () => {
    render(<WorkspacesPage />, { wrapper });
    await waitFor(() => expect(screen.getByText("test-ws")).toBeInTheDocument());

    const rootInput = screen.getByLabelText(/root.path/i) as HTMLInputElement;
    fireEvent.change(rootInput, { target: { value: "/tmp/new" } });
    // name 留空

    const submitBtn = screen.getByRole("button", { name: /创建|create/i });
    fireEvent.click(submitBtn);

    // 等一下让 RHF onSubmit 跑完（应被 Zod resolver 拒）
    await new Promise((r) => setTimeout(r, 50));
    const fetchMock = global.fetch as unknown as ReturnType<typeof vi.fn>;
    const calls = fetchMock.mock.calls as Array<[string | URL, RequestInit | undefined]>;
    const postCall = calls.find((c) => c[1]?.method === "POST" && String(c[0]).includes("/workspaces"));
    expect(postCall).toBeUndefined();
  });
});
