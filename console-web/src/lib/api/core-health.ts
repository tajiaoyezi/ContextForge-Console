// task-3.2 §5.3 lib/api/core-health.ts — 消费 task-2.2 BFF endpoint
// /api/v1/health/core 返 HealthState snapshot（status / last_success /
// last_error / updated_at）。CoreHealthPanel 用此渲染 R5 异常流 UI。
import { z } from "zod";
import { apiFetch } from "./_fetch";

export const CoreHealthSchema = z.object({
  status: z.enum(["online", "offline", "unknown"]),
  last_success: z.string(),
  last_error: z.string(),
  updated_at: z.string(),
});
export type CoreHealth = z.infer<typeof CoreHealthSchema>;

/** GET /api/v1/health/core — 拉 probe Snapshot（task-2.2）。 */
export async function getCoreHealth(): Promise<CoreHealth> {
  // RED 占位
  throw new Error("getCoreHealth not implemented (RED)");
}

void apiFetch;
