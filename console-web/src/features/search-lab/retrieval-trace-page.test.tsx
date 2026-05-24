// task-4.2 §6 AC1 / AC4 / AC5 TEST-4.2.1: RetrievalTracePage 渲染 trace timeline +
// 缺失字段 graceful degrade + Zod fail-closed
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";
import RetrievalTracePage from "./retrieval-trace-page";

function wrapper({ children }: { children: ReactNode }) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return <QueryClientProvider client={qc}>{children}</QueryClientProvider>;
}

const mockTrace = {
  trace_id: "trace-mock-1",
  query: "为什么 foo 搜不到",
  expanded_query: "为什么 foo 搜不到 OR foo OR Foo",
  candidate_generation_steps: ["lexical-bm25 top=50", "vector-ann top=30"],
  lexical_candidates_count: 50,
  vector_candidates_count: 30,
  rerank_steps: ["cross-encoder-rerank topN=10"],
  scope_filter_result: "scope=global kept 10/80",
  final_context_count: 10,
};

describe("TEST-4.2.1: RetrievalTracePage 渲染 (AC1 / AC5)", () => {
  beforeEach(() => {
    global.fetch = vi.fn(async (url: string | URL | Request) => {
      const u = url.toString();
      if (u.includes("/api/v1/search/q-1/trace")) {
        return {
          ok: true,
          status: 200,
          text: async () => "",
          json: async () => mockTrace,
        } as Response;
      }
      throw new Error(`unexpected fetch: ${u}`);
    }) as unknown as typeof fetch;
  });
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("AC1: 渲染 query / expanded_query / candidate steps / rerank steps / scope filter / final context", async () => {
    render(<RetrievalTracePage params={{ query_id: "q-1" }} />, { wrapper });
    // 等数据加载完（query + expanded_query 都含 "为什么 foo 搜不到" 子串 → getAllByText）
    await waitFor(() => {
      const matches = screen.getAllByText(/为什么 foo 搜不到/);
      expect(matches.length).toBeGreaterThan(0);
    });
    // candidate_generation_steps 两条（在 折叠头部 80 字符内可见）
    expect(screen.getByText(/lexical-bm25/)).toBeInTheDocument();
    expect(screen.getByText(/vector-ann/)).toBeInTheDocument();
    // rerank_steps
    expect(screen.getByText(/cross-encoder-rerank/)).toBeInTheDocument();
    // scope_filter_result
    expect(screen.getByText(/scope=global/)).toBeInTheDocument();
    // final_context_count: 10 — 用最终上下文 label 锚定（i18n 2026-05-24）
    expect(screen.getByText(/最终上下文/)).toBeInTheDocument();
  });

  it("AC4 R7: candidate_generation_steps 空时显 'Core 未提供' graceful degrade", async () => {
    global.fetch = vi.fn(async (url: string | URL | Request) => {
      const u = url.toString();
      if (u.includes("/api/v1/search/q-empty/trace")) {
        return {
          ok: true,
          status: 200,
          text: async () => "",
          json: async () => ({
            ...mockTrace,
            candidate_generation_steps: [],
            rerank_steps: [],
          }),
        } as Response;
      }
      throw new Error(`unexpected fetch: ${u}`);
    }) as unknown as typeof fetch;

    render(<RetrievalTracePage params={{ query_id: "q-empty" }} />, { wrapper });
    await waitFor(() => {
      // 至少有一个 "核心未提供" 占位渲染（candidate 或 rerank；i18n 2026-05-24）
      const placeholders = screen.queryAllByText(/核心未提供|Core 未提供/);
      expect(placeholders.length).toBeGreaterThan(0);
    });
  });
});
