// PR-B (v0.8): lib/api/chunk-stats.ts — 消费 BFF /api/v1/stats/chunks (P1 #3)
// Dashboard "已索引块" KPI 真接。MemStore fallback → {total:0, today_delta:0}。
import { z } from "zod";
import { apiFetch } from "./_fetch";

export const ChunkStatsSchema = z.object({
  total: z.number().int().nonnegative(),
  today_delta: z.number().int(),
});
export type ChunkStats = z.infer<typeof ChunkStatsSchema>;

/** GET /api/v1/stats/chunks — chunks 总数 + 今日 delta（可选 workspace_id 过滤）。 */
export async function getChunkStats(workspaceID?: string): Promise<ChunkStats> {
  const qs = workspaceID ? `?workspace_id=${encodeURIComponent(workspaceID)}` : "";
  return apiFetch(`/stats/chunks${qs}`, ChunkStatsSchema);
}
