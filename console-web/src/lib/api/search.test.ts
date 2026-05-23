// task-4.1 §6 AC4-AC5 + §5.3：Zod schema fail-closed 行为测
//
// TEST-4.1.4 / 4.1.5 schema fail-closed：
//   - SearchResultSchema 缺 must-have 字段 → safeParse fail
//   - CitationSchema 缺字段 → fail
//   - SearchRequestSchema retrieval_method 非 enum 值 → fail
import { describe, it, expect } from "vitest";
import {
  SearchRequestSchema,
  SearchResultSchema,
  CitationSchema,
} from "./search";

describe("CitationSchema (task-4.1 / AC3)", () => {
  it("TEST-4.1.3a: 合规 Citation 通过", () => {
    const ok = CitationSchema.safeParse({
      citation_id: "c-1",
      source_file_path: "src/foo.go",
      chunk_id: "chunk-1",
      line_start: 10,
      line_end: 20,
      confidence: 0.91,
    });
    expect(ok.success).toBe(true);
  });

  it("TEST-4.1.3b: 缺 citation_id 失败", () => {
    const r = CitationSchema.safeParse({
      source_file_path: "src/foo.go",
      chunk_id: "chunk-1",
      line_start: 10,
      line_end: 20,
      confidence: 0.91,
    });
    expect(r.success).toBe(false);
  });
});

describe("SearchResultSchema (task-4.1 / AC3 / AC4 fail-closed)", () => {
  const base = {
    result_id: "r-1",
    query_id: "q-1",
    workspace_id: "ws-1",
    source_file_path: "src/main.go",
    source_file_type: "go",
    chunk_id: "chunk-1",
    chunk_text_preview: "func main() {}",
    line_start: 1,
    line_end: 10,
    score: 0.87,
    rank_before_rerank: 3,
    rank_after_rerank: 1,
    retrieval_method: "hybrid",
    reason: "match",
    citation: {
      citation_id: "c-1",
      source_file_path: "src/main.go",
      chunk_id: "chunk-1",
      line_start: 1,
      line_end: 10,
      confidence: 0.9,
    },
  };

  it("TEST-4.1.3c: 完整 SearchResult 通过", () => {
    const r = SearchResultSchema.safeParse(base);
    expect(r.success).toBe(true);
  });

  it("TEST-4.1.4a: chunk_text_preview='' 通过（preview disabled 占位）", () => {
    const r = SearchResultSchema.safeParse({ ...base, chunk_text_preview: "" });
    expect(r.success).toBe(true);
  });

  it("TEST-4.1.4b: rank_after_rerank=null 通过（未 rerank）", () => {
    const r = SearchResultSchema.safeParse({ ...base, rank_after_rerank: null });
    expect(r.success).toBe(true);
  });

  it("TEST-4.1.5a: 缺 must-have score 字段失败（fail-closed）", () => {
    const { score: _, ...without } = base;
    void _;
    const r = SearchResultSchema.safeParse(without);
    expect(r.success).toBe(false);
  });

  it("TEST-4.1.5b: citation 为 null 通过（v1.0 兜底，少数 mock 数据可能不含）", () => {
    const r = SearchResultSchema.safeParse({ ...base, citation: null });
    expect(r.success).toBe(true);
  });
});

describe("SearchRequestSchema (task-4.1 / AC1 / AC2)", () => {
  it("TEST-4.1.1a: 合规 SearchRequest 通过 + default top_k=10", () => {
    const r = SearchRequestSchema.safeParse({
      query: "hello",
      workspace_id: "ws-1",
      retrieval_method: "hybrid",
    });
    expect(r.success).toBe(true);
    if (r.success) {
      expect(r.data.top_k).toBe(10);
    }
  });

  it("TEST-4.1.2a: retrieval_method=vector/keyword/hybrid 通过", () => {
    for (const m of ["vector", "keyword", "hybrid"] as const) {
      const r = SearchRequestSchema.safeParse({
        query: "h",
        workspace_id: "w",
        retrieval_method: m,
      });
      expect(r.success).toBe(true);
    }
  });

  it("TEST-4.1.2b: retrieval_method=invalid 失败", () => {
    const r = SearchRequestSchema.safeParse({
      query: "h",
      workspace_id: "w",
      retrieval_method: "random",
    });
    expect(r.success).toBe(false);
  });

  it("TEST-4.1.1b: query 空字符串失败", () => {
    const r = SearchRequestSchema.safeParse({
      query: "",
      workspace_id: "w",
      retrieval_method: "hybrid",
    });
    expect(r.success).toBe(false);
  });

  it("TEST-4.1.1c: top_k > 2000 失败（phase-4-done chore：4.2 虚拟滚动需上限 ≤2000）", () => {
    const r = SearchRequestSchema.safeParse({
      query: "h",
      workspace_id: "w",
      retrieval_method: "hybrid",
      top_k: 2001,
    });
    expect(r.success).toBe(false);
  });

  it("TEST-4.1.1d: top_k=1000 通过（task-4.2 VirtualResultList 演示）", () => {
    const r = SearchRequestSchema.safeParse({
      query: "h",
      workspace_id: "w",
      retrieval_method: "hybrid",
      top_k: 1000,
    });
    expect(r.success).toBe(true);
  });
});
