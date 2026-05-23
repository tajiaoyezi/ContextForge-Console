// task-6.1 §5.3 lib/api/eval.ts — Zod schemas + fetch wrappers（D1：经 BFF；
// fail-closed schema 不匹配 → SchemaValidationError throw）。
import { z } from "zod";
import { apiFetch } from "./_fetch";

export const CaseResultSchema = z.object({
  case_id: z.string(),
  query: z.string(),
  expected_chunks: z.array(z.string()),
  actual_chunks: z.array(z.string()),
  score: z.number(),
  passed: z.boolean(),
});
export type CaseResult = z.infer<typeof CaseResultSchema>;

// EvalRunSchema 镜像 contractv1.EvalRun must-have 字段（task-6.1 v5 prereq 加 status）
export const EvalRunSchema = z.object({
  eval_run_id: z.string(),
  workspace_id: z.string(),
  status: z.enum(["running", "succeeded", "failed", "cancelled"]),
  config_snapshot: z.record(z.unknown()),
  started_at: z.string(),
  finished_at: z.string().nullable(),
  metrics: z.record(z.number()),
  case_results: z.array(CaseResultSchema),
  schema_version: z.literal("v1"), // AC2 D3
});
export type EvalRun = z.infer<typeof EvalRunSchema>;

export const EvalRunCreateSchema = z.object({
  workspace_id: z.string().min(1, "请选择 workspace"),
  config_snapshot: z.record(z.unknown()).default({}),
  dataset_ref: z.string().optional(),
});
export type EvalRunCreate = z.infer<typeof EvalRunCreateSchema>;

// Comparison schemas
export const MetricChangeSchema = z.object({
  metric: z.string(),
  values: z.array(z.number()),
  delta: z.array(z.number()),
});
export type MetricChange = z.infer<typeof MetricChangeSchema>;

export const CaseDiffSchema = z.object({
  case_id: z.string(),
  query: z.string(),
  statuses: z.array(z.enum(["passed", "failed", "missing"])),
  kind: z.enum(["regression", "fix", "stable"]),
});
export type CaseDiff = z.infer<typeof CaseDiffSchema>;

export const ComparisonSchema = z.object({
  run_ids: z.array(z.string()).min(2),
  metric_changes: z.array(MetricChangeSchema),
  regressions: z.array(CaseDiffSchema),
  fixes: z.array(CaseDiffSchema),
  stable_count: z.number().int().nonnegative(),
});
export type Comparison = z.infer<typeof ComparisonSchema>;

// ────────── API ──────────

/** POST /api/v1/eval-runs — 触发新 eval run。 */
export async function triggerEvalRun(req: EvalRunCreate): Promise<EvalRun> {
  return apiFetch("/eval-runs", EvalRunSchema, { method: "POST", body: req });
}

/** GET /api/v1/eval-runs — 列最近 N runs（默认 5）。 */
export async function listRecentEvalRuns(workspaceID?: string, n?: number): Promise<EvalRun[]> {
  const params = new URLSearchParams();
  if (workspaceID) params.set("workspace_id", workspaceID);
  if (n !== undefined) params.set("n", String(n));
  const qs = params.toString();
  const path = qs ? `/eval-runs?${qs}` : `/eval-runs`;
  return apiFetch(path, z.array(EvalRunSchema));
}

/** GET /api/v1/eval-runs/:id — 详情。 */
export async function getEvalRun(id: string): Promise<EvalRun> {
  return apiFetch(`/eval-runs/${encodeURIComponent(id)}`, EvalRunSchema);
}

/** GET /api/v1/eval-runs/compare?run_ids=a,b,c — 跨 run 比较。 */
export async function compareEvalRuns(runIDs: string[]): Promise<Comparison> {
  const qs = `run_ids=${runIDs.map(encodeURIComponent).join(",")}`;
  return apiFetch(`/eval-runs/compare?${qs}`, ComparisonSchema);
}

/** GET /api/v1/eval-runs/:id/cases?only_failed=true|false — 单 run case 列表。 */
export async function listCaseResults(runID: string, onlyFailed: boolean): Promise<CaseResult[]> {
  const qs = `only_failed=${onlyFailed ? "true" : "false"}`;
  return apiFetch(
    `/eval-runs/${encodeURIComponent(runID)}/cases?${qs}`,
    z.array(CaseResultSchema),
  );
}
