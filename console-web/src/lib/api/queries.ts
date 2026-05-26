// PR-B (v0.8): lib/api/queries.ts — 消费 BFF /api/v1/queries (P1 #5)
// Dashboard "最近搜索查询" panel 真接。Source: in-memory TraceStore，daemon restart 丢。
import { z } from "zod";
import { apiFetch } from "./_fetch";

export const QueryRecordSchema = z.object({
  query_id: z.string(),
  query: z.string(),
  ts_unix: z.number().int().nonnegative(),
  workspace_id: z.string(),
});
export type QueryRecord = z.infer<typeof QueryRecordSchema>;

/** GET /api/v1/queries — 最近搜索查询列表（limit default 20 / max 100，server clamp）。 */
export async function listRecentQueries(limit?: number): Promise<QueryRecord[]> {
  const qs = limit !== undefined ? `?limit=${limit}` : "";
  return apiFetch(`/queries${qs}`, z.array(QueryRecordSchema));
}
