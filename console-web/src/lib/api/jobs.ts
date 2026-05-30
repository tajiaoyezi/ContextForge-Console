// task-3.2 §5.3 lib/api/jobs.ts — 消费 task-3.1 jobs handler /api/v1/jobs/*
// 5 端点（POST /jobs / GET /jobs / GET /jobs/:id / POST /jobs/:id/cancel /
// POST /jobs/:id/retry）。cancelJob 自动注入双因子 X-Confirm + ?confirm。
import { z } from "zod";
import { apiFetch, apiFetchVoid } from "./_fetch";

// 镜像 contractv1.IndexJob must-have 字段 13 项（PRD §Technical Approach）
export const IndexJobSchema = z.object({
  job_id: z.string(),
  workspace_id: z.string(),
  trigger_source: z.string(),
  status: z.enum(["queued", "running", "succeeded", "failed", "cancelled"]),
  stage: z.string().nullable(),
  processed_files: z.number().int().nonnegative(),
  total_files: z.number().int().nonnegative(),
  failed_files: z.number().int().nonnegative(),
  skipped_files: z.number().int().nonnegative(),
  error_message: z.string().nullable(),
  started_at: z.string().nullable(),
  finished_at: z.string().nullable(),
  last_heartbeat_at: z.string().nullable(),
});
export type IndexJob = z.infer<typeof IndexJobSchema>;

export interface JobsListFilter {
  workspace_id?: string;
  status?: IndexJob["status"];
  page?: number;
  size?: number;
}

function buildQuery(filter?: JobsListFilter): string {
  if (!filter) return "";
  const params = new URLSearchParams();
  if (filter.workspace_id) params.set("workspace_id", filter.workspace_id);
  if (filter.status) params.set("status", filter.status);
  if (filter.page !== undefined) params.set("page", String(filter.page));
  if (filter.size !== undefined) params.set("size", String(filter.size));
  const s = params.toString();
  return s ? `?${s}` : "";
}

/** GET /api/v1/jobs — 列表（query: workspace_id / status / page / size）。 */
export async function listJobs(filter?: JobsListFilter): Promise<IndexJob[]> {
  return apiFetch(`/jobs${buildQuery(filter)}`, z.array(IndexJobSchema));
}

/** POST /api/v1/jobs — 创建索引任务（trigger_source 由 task-3.1 handler 注入 "console"）。 */
export async function createJob(workspaceID: string): Promise<IndexJob> {
  return apiFetch("/jobs", IndexJobSchema, {
    method: "POST",
    body: { workspace_id: workspaceID },
  });
}

/** POST /api/v1/jobs/:id/cancel — 取消（自动双因子）。 */
export async function cancelJob(jobID: string): Promise<void> {
  await apiFetchVoid(`/jobs/${encodeURIComponent(jobID)}/cancel`, {
    method: "POST",
    confirm: true,
  });
}

/** POST /api/v1/jobs/:id/retry — 重试失败任务。 */
export async function retryJob(jobID: string): Promise<IndexJob> {
  return apiFetch(`/jobs/${encodeURIComponent(jobID)}/retry`, IndexJobSchema, {
    method: "POST",
  });
}

/** GET /api/v1/jobs/:id — 详情。 */
export async function getJob(jobID: string): Promise<IndexJob> {
  return apiFetch(`/jobs/${encodeURIComponent(jobID)}`, IndexJobSchema);
}
