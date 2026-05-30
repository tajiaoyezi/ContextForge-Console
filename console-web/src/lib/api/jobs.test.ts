// Regression for the failed_files/skipped_files contract drift found via live
// functional testing against the real ContextForge daemon (2026-05-30):
// the BFF (console-api contractv1.IndexJob) serializes failed_files/skipped_files
// as integer COUNTS, but IndexJobSchema previously declared them z.array(z.string()).
// Because apiFetch is fail-closed, EVERY real job failed Zod validation and /jobs
// silently rendered "暂无任务" (the bug was masked while the list stayed empty —
// an empty [] happens to satisfy z.array). Lock the integer-count contract here.
import { describe, it, expect } from "vitest";
import { IndexJobSchema } from "./jobs";

// the exact shape the live BFF returns from GET /api/v1/jobs for a fresh job
const bffJob = {
  job_id: "job-1",
  workspace_id: "live-test-ws",
  trigger_source: "console",
  status: "queued",
  stage: "",
  processed_files: 0,
  total_files: 0,
  failed_files: 0,
  skipped_files: 0,
  error_message: null,
  started_at: null,
  finished_at: null,
  last_heartbeat_at: null,
};

describe("IndexJobSchema — failed_files/skipped_files are integer counts", () => {
  it("accepts the real BFF job shape (numeric counts)", () => {
    const parsed = IndexJobSchema.parse(bffJob);
    expect(parsed.failed_files).toBe(0);
    expect(parsed.skipped_files).toBe(0);
    expect(typeof parsed.failed_files).toBe("number");
  });

  it("accepts non-zero counts", () => {
    const parsed = IndexJobSchema.parse({ ...bffJob, failed_files: 2, skipped_files: 3 });
    expect(parsed.failed_files).toBe(2);
    expect(parsed.skipped_files).toBe(3);
  });

  it("rejects the stale array shape (guards against re-introducing the drift)", () => {
    const r = IndexJobSchema.safeParse({ ...bffJob, failed_files: [], skipped_files: [] });
    expect(r.success).toBe(false);
  });
});
