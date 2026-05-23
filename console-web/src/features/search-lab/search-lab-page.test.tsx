// task-4.1 §7 TEST-4.1.1 / 4.1.3 / 4.1.4 — SearchLabPage 表单提交 + 结果渲染 + preview 占位
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, waitFor, fireEvent } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";
import SearchLabPage from "./search-lab-page";

function wrapper({ children }: { children: ReactNode }) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return <QueryClientProvider client={qc}>{children}</QueryClientProvider>;
}

const mockResult = (idx: number, opts: { preview?: string } = {}) => ({
  result_id: `res-${idx}`,
  query_id: "q-1",
  workspace_id: "ws-1",
  source_file_path: `src/file-${idx}.go`,
  source_file_type: "go",
  chunk_id: `chunk-${idx}`,
  chunk_text_preview: opts.preview ?? `func foo${idx}() {}`,
  line_start: 1 + idx,
  line_end: 10 + idx,
  score: 0.9 - idx * 0.1,
  rank_before_rerank: idx + 1,
  rank_after_rerank: idx + 1,
  retrieval_method: "hybrid",
  reason: "match",
  citation: {
    citation_id: `c-${idx}`,
    source_file_path: `src/file-${idx}.go`,
    chunk_id: `chunk-${idx}`,
    line_start: 1 + idx,
    line_end: 10 + idx,
    confidence: 0.9,
  },
});

describe("TEST-4.1: SearchLabPage (AC1 / AC2 / AC3 / AC4)", () => {
  beforeEach(() => {
    global.fetch = vi.fn(async (url: string | URL | Request, init?: RequestInit) => {
      const u = url.toString();
      if (u.includes("/api/v1/search") && init?.method === "POST") {
        const body = init.body ? JSON.parse(String(init.body)) : {};
        const topK = (body.top_k as number) ?? 10;
        const previewDisabled = (body.workspace_id as string) === "ws-preview-off";
        const results = Array.from({ length: Math.min(topK, 3) }, (_, i) =>
          mockResult(i, previewDisabled ? { preview: "" } : {}),
        );
        return {
          ok: true,
          status: 200,
          text: async () => "",
          json: async () => results,
        } as Response;
      }
      throw new Error(`unexpected fetch: ${u}`);
    }) as unknown as typeof fetch;
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("TEST-4.1.1: 渲染 query textarea + workspace_id input + retrieval_method radios + 搜索 button", () => {
    render(<SearchLabPage />, { wrapper });
    expect(screen.getByLabelText(/query/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/workspace/i)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /搜索|search/i })).toBeInTheDocument();
    // 三 retrieval_method（默认 hybrid 选中）
    expect(screen.getByLabelText(/vector/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/keyword/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/hybrid/i)).toBeInTheDocument();
  });

  it("TEST-4.1.1d / AC1+AC2: 填表 + 选 method=hybrid + 提交 → POST /api/v1/search with body", async () => {
    render(<SearchLabPage />, { wrapper });
    const query = screen.getByLabelText(/query/i);
    fireEvent.change(query, { target: { value: "为什么 foo 搜不到" } });
    const wsInput = screen.getByLabelText(/workspace/i);
    fireEvent.change(wsInput, { target: { value: "ws-1" } });
    const submit = screen.getByRole("button", { name: /搜索|search/i });
    fireEvent.click(submit);

    await waitFor(() => {
      const fmock = global.fetch as unknown as ReturnType<typeof vi.fn>;
      const post = (fmock.mock.calls as Array<[string | URL, RequestInit | undefined]>).find(
        (c) => c[1]?.method === "POST" && String(c[0]).includes("/api/v1/search"),
      );
      expect(post).toBeDefined();
      const body = JSON.parse(String(post![1]!.body));
      expect(body.query).toBe("为什么 foo 搜不到");
      expect(body.workspace_id).toBe("ws-1");
      expect(body.retrieval_method).toBe("hybrid");
    });
  });

  it("TEST-4.1.3 / AC3: 结果列表按 score 降序渲染 + 显示 source_file_path + chunk_text_preview", async () => {
    render(<SearchLabPage />, { wrapper });
    fireEvent.change(screen.getByLabelText(/query/i), { target: { value: "hello" } });
    fireEvent.change(screen.getByLabelText(/workspace/i), { target: { value: "ws-1" } });
    fireEvent.click(screen.getByRole("button", { name: /搜索|search/i }));

    // 等结果卡片渲染（mock 返 3 条）
    await waitFor(() => {
      expect(screen.getAllByTestId("search-result-card")).toHaveLength(3);
    });
    // file path 在 h3 + citation 中各出现一次，故 getAllByText
    expect(screen.getAllByText("src/file-0.go").length).toBeGreaterThan(0);
    expect(screen.getAllByText("src/file-1.go").length).toBeGreaterThan(0);
    expect(screen.getAllByText("src/file-2.go").length).toBeGreaterThan(0);
    // chunk_text_preview 内容可见（PreviewEnabled=true 路径）
    expect(screen.getByText(/func foo0/)).toBeInTheDocument();
    // 按 score 降序：第 1 张卡片应是 score 最高的 file-0（score=0.9）
    const cards = screen.getAllByTestId("search-result-card");
    expect(cards[0].textContent).toContain("src/file-0.go");
    expect(cards[2].textContent).toContain("src/file-2.go");
  });

  it("TEST-4.1.4 / AC4: preview disabled 时 SourceChunkPreview 显占位 '已禁用'", async () => {
    render(<SearchLabPage />, { wrapper });
    fireEvent.change(screen.getByLabelText(/query/i), { target: { value: "hello" } });
    // workspace_id=ws-preview-off → mock 返 chunk_text_preview=""（模拟 D5 redaction）
    fireEvent.change(screen.getByLabelText(/workspace/i), { target: { value: "ws-preview-off" } });
    fireEvent.click(screen.getByRole("button", { name: /搜索|search/i }));

    await waitFor(() => {
      // 至少 1 个 SourceChunkPreview 显占位
      const placeholders = screen.getAllByText(/preview 已禁用|已禁用/i);
      expect(placeholders.length).toBeGreaterThan(0);
    });
  });

  it("TEST-4.1.1c: query 为空时 RHF + Zod 校验拒绝（不发 POST）", async () => {
    render(<SearchLabPage />, { wrapper });
    // 不填 query；填 workspace_id（保 workspace_id 不为校验先 trigger 项）
    fireEvent.change(screen.getByLabelText(/workspace/i), { target: { value: "ws-1" } });
    fireEvent.click(screen.getByRole("button", { name: /搜索|search/i }));

    await new Promise((r) => setTimeout(r, 50));
    const fmock = global.fetch as unknown as ReturnType<typeof vi.fn>;
    const calls = fmock.mock.calls as Array<[string | URL, RequestInit | undefined]>;
    const post = calls.find((c) => c[1]?.method === "POST" && String(c[0]).includes("/api/v1/search"));
    expect(post).toBeUndefined();
  });
});
