// task-6.1 §6 TEST-6.1.2 / 6.1.5: EvalRunSchema + ComparisonSchema fail-closed
import { describe, it, expect } from "vitest";
import {
  EvalRunSchema,
  EvalRunCreateSchema,
  ComparisonSchema,
  CaseDiffSchema,
} from "./eval";

describe("EvalRunSchema (task-6.1 / AC2 / AC3)", () => {
  const base = {
    eval_run_id: "eval-1",
    workspace_id: "ws-1",
    status: "succeeded" as const,
    config_snapshot: { top_k: 10 },
    started_at: "2026-05-24T00:00:00Z",
    finished_at: "2026-05-24T00:05:00Z",
    metrics: { "recall@10": 0.82 },
    case_results: [
      { case_id: "c1", query: "q1", expected_chunks: ["a"], actual_chunks: ["a"], score: 0.95, passed: true },
    ],
    schema_version: "v1" as const,
  };

  it("TEST-6.1.2: 完整 EvalRun 通过 + schema_version=v1 enforced", () => {
    const r = EvalRunSchema.safeParse(base);
    expect(r.success).toBe(true);
  });

  it("TEST-6.1.2b: schema_version != 'v1' fail-closed", () => {
    const r = EvalRunSchema.safeParse({ ...base, schema_version: "v2" });
    expect(r.success).toBe(false);
  });

  it("TEST-6.1.3a: status 必须在 enum 内", () => {
    const r = EvalRunSchema.safeParse({ ...base, status: "weird" });
    expect(r.success).toBe(false);
  });

  it("TEST-6.1.3b: finished_at=null 通过（running 时）", () => {
    const r = EvalRunSchema.safeParse({ ...base, status: "running", finished_at: null });
    expect(r.success).toBe(true);
  });
});

describe("EvalRunCreateSchema (task-6.1 / AC1)", () => {
  it("TEST-6.1.1: workspace_id 必填 + config_snapshot 默认 {}", () => {
    const r = EvalRunCreateSchema.safeParse({ workspace_id: "ws-1" });
    expect(r.success).toBe(true);
    if (r.success) {
      expect(r.data.config_snapshot).toEqual({});
    }
  });

  it("TEST-6.1.1b: workspace_id 空字符串 fail", () => {
    const r = EvalRunCreateSchema.safeParse({ workspace_id: "" });
    expect(r.success).toBe(false);
  });
});

describe("ComparisonSchema (task-6.1 / AC5)", () => {
  it("TEST-6.1.5: regressions + fixes + stable_count 全字段", () => {
    const r = ComparisonSchema.safeParse({
      run_ids: ["eval-1", "eval-2"],
      metric_changes: [
        { metric: "recall@10", values: [0.8, 0.85], delta: [0.05] },
      ],
      regressions: [
        { case_id: "c1", query: "q1", statuses: ["passed", "failed"], kind: "regression" },
      ],
      fixes: [],
      stable_count: 3,
    });
    expect(r.success).toBe(true);
  });

  it("TEST-6.1.5b: CaseDiff.kind 非 enum 值 fail", () => {
    const r = CaseDiffSchema.safeParse({
      case_id: "c1",
      query: "q1",
      statuses: ["passed", "failed"],
      kind: "weird",
    });
    expect(r.success).toBe(false);
  });

  it("TEST-6.1.5c: run_ids < 2 fail", () => {
    const r = ComparisonSchema.safeParse({
      run_ids: ["eval-1"],
      metric_changes: [],
      regressions: [],
      fixes: [],
      stable_count: 0,
    });
    expect(r.success).toBe(false);
  });
});
