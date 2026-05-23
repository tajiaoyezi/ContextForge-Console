// task-7.2 §6 TEST-7.2.1 / 7.2.2 / 7.2.5: Zod schemas fail-closed
import { describe, it, expect } from "vitest";
import {
  ObservabilityEventSchema,
  AggregatedViewSchema,
  ChainSummarySchema,
} from "./observability";

describe("ObservabilityEventSchema (task-7.2 / AC1)", () => {
  it("TEST-7.2.1: 完整 ObservabilityEvent 通过", () => {
    const r = ObservabilityEventSchema.safeParse({
      event_id: "ev-1",
      event_type: "job_completed",
      severity: "info",
      source: "jobs",
      message: "ok",
      timestamp: "2026-05-24T00:00:00Z",
      trace_id: null,
      job_id: "job-1",
    });
    expect(r.success).toBe(true);
  });

  it("TEST-7.2.1b: trace_id 缺失 → 接受 (optional / nullable)", () => {
    const r = ObservabilityEventSchema.safeParse({
      event_id: "ev-2",
      event_type: "search_completed",
      severity: "info",
      source: "search",
      message: "done",
      timestamp: "2026-05-24T00:01:00Z",
    });
    expect(r.success).toBe(true);
  });

  it("TEST-7.2.5: 缺 event_id fail-closed", () => {
    const r = ObservabilityEventSchema.safeParse({
      event_type: "x",
      severity: "info",
      source: "jobs",
      message: "x",
      timestamp: "2026-05-24T00:00:00Z",
    });
    expect(r.success).toBe(false);
  });
});

describe("AggregatedViewSchema (task-7.2 / AC1)", () => {
  it("TEST-7.2.1c: 5 链路 chains record 通过", () => {
    const r = AggregatedViewSchema.safeParse({
      chains: {
        jobs: { recent_events: [], error_count: 0, average_millis: 0, sample_count: 0 },
        search: { recent_events: [], error_count: 2, average_millis: 50, sample_count: 10 },
        memory: { recent_events: [], error_count: 0, average_millis: 0, sample_count: 0 },
        eval: { recent_events: [], error_count: 0, average_millis: 0, sample_count: 0 },
        agent: { recent_events: [], error_count: 1, average_millis: 0, sample_count: 5 },
      },
    });
    expect(r.success).toBe(true);
  });

  it("TEST-7.2.5b: ChainSummary error_count 负数 fail", () => {
    const r = ChainSummarySchema.safeParse({
      recent_events: [],
      error_count: -1,
      average_millis: 0,
      sample_count: 0,
    });
    expect(r.success).toBe(false);
  });
});
