// task-4.2 §6 AC3 TEST-4.2.3: <VirtualResultList> 1000 条虚拟滚动 — 视口内渲染
// 子集而非全集 (R6 内存压力缓解)
import { describe, it, expect } from "vitest";
import { render, screen } from "@testing-library/react";
import { VirtualResultList } from "./virtual-result-list";
import type { SearchResult } from "@/lib/api/search";

function makeResult(i: number): SearchResult {
  return {
    result_id: `res-${i}`,
    query_id: "q-1",
    workspace_id: "ws-1",
    source_file_path: `src/file-${i}.go`,
    source_file_type: "go",
    chunk_id: `chunk-${i}`,
    chunk_text_preview: `func foo${i}() {}`,
    line_start: i,
    line_end: i + 10,
    score: 1 - i * 0.001,
    rank_before_rerank: i + 1,
    rank_after_rerank: i + 1,
    retrieval_method: "hybrid",
    reason: "",
    citation: null,
  };
}

describe("TEST-4.2.3: VirtualResultList (AC3 R6 缓解)", () => {
  it("1000 条结果 — 渲染卡片数 << 1000（虚拟滚动只渲染视口内）", () => {
    const results = Array.from({ length: 1000 }, (_, i) => makeResult(i));
    render(<VirtualResultList results={results} />);
    const cards = screen.queryAllByTestId("search-result-card");
    // jsdom 没有真实视口高度，TanStack Virtual 默认 estimate=200px + window 高度
    // 仍应渲染 << 1000；这里保守断言 < 100（实际 ~10-20）
    expect(cards.length).toBeLessThan(100);
    expect(cards.length).toBeGreaterThan(0);
  });

  it("少量结果 (50 条) — 仍走虚拟滚动（视口内卡片数 ≤ 总数）", () => {
    const results = Array.from({ length: 50 }, (_, i) => makeResult(i));
    render(<VirtualResultList results={results} />);
    const cards = screen.queryAllByTestId("search-result-card");
    expect(cards.length).toBeLessThanOrEqual(50);
    expect(cards.length).toBeGreaterThan(0);
  });
});
