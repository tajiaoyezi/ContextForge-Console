// task-4.2 §6 AC1 / AC5 TEST-4.2.5: RetrievalTraceSchema Zod fail-closed
import { describe, it, expect } from "vitest";
import { RetrievalTraceSchema } from "./search";

describe("RetrievalTraceSchema (task-4.2 / AC1 / AC5)", () => {
  const base = {
    trace_id: "trace-1",
    query: "hello",
    expanded_query: null,
    candidate_generation_steps: ["step1", "step2"],
    lexical_candidates_count: 10,
    vector_candidates_count: 5,
    rerank_steps: ["rerank1"],
    scope_filter_result: { hit: 8, filtered: 2 },
    final_context_count: 8,
  };

  it("TEST-4.2.1: 完整 trace 通过", () => {
    const r = RetrievalTraceSchema.safeParse(base);
    expect(r.success).toBe(true);
  });

  it("TEST-4.2.1b: expanded_query null 通过", () => {
    const r = RetrievalTraceSchema.safeParse({ ...base, expanded_query: null });
    expect(r.success).toBe(true);
  });

  it("TEST-4.2.5: 缺 trace_id fail-closed", () => {
    const { trace_id: _, ...without } = base;
    void _;
    const r = RetrievalTraceSchema.safeParse(without);
    expect(r.success).toBe(false);
  });

  it("TEST-4.2.5b: candidate_generation_steps 非数组 fail-closed", () => {
    const r = RetrievalTraceSchema.safeParse({
      ...base,
      candidate_generation_steps: "not-array",
    });
    expect(r.success).toBe(false);
  });

  it("TEST-4.2.1c: candidate_generation_steps 空数组通过（R7 graceful degrade）", () => {
    const r = RetrievalTraceSchema.safeParse({
      ...base,
      candidate_generation_steps: [],
      rerank_steps: [],
    });
    expect(r.success).toBe(true);
  });
});
