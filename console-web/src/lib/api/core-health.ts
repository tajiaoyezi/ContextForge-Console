// task-3.2 §5.3 lib/api/core-health.ts — 消费 task-2.2 BFF endpoint
// /api/v1/health/core 返 HealthState snapshot（status / last_success /
// last_error / updated_at）。CoreHealthPanel 用此渲染 R5 异常流 UI。
//
// PR-C (v0.8 2026-05-27): 加 getDetailedCoreHealth → /api/v1/health/core/detailed
// 直调 adapter.GetDetailedHealth 返 contractv1.CoreHealth (5 链路 Components +
// TotalLatencyMs)。Schema 与 probe-based 不同 — opt-in 用 sidebar 展开 Detail panel。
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
  return apiFetch("/health/core", CoreHealthSchema);
}

// ────────── v0.8 detailed (ADR-020 5 链路 ComponentHealth) ──────────

export const ComponentHealthSchema = z.object({
  name: z.string(),
  status: z.enum(["healthy", "degraded", "unreachable"]),
  latency_ms: z.number().int().nonnegative().optional(),
  error_reason: z.string().optional(),
});
export type ComponentHealth = z.infer<typeof ComponentHealthSchema>;

export const FieldAvailabilitySchema = z.object({
  object: z.string(),
  missing_must_have_fields: z.array(z.string()),
});

export const DetailedCoreHealthSchema = z.object({
  status: z.enum(["healthy", "degraded", "unreachable"]),
  contract_version: z.string(),
  last_connected_at: z.string().nullable(),
  error_reason: z.string().nullable(),
  missing_must_have_fields: z.array(FieldAvailabilitySchema),
  components: z.record(ComponentHealthSchema).optional(),
  total_latency_ms: z.number().int().nonnegative().nullable().optional(),
});
export type DetailedCoreHealth = z.infer<typeof DetailedCoreHealthSchema>;

/** GET /api/v1/health/core/detailed — ADR-020 5 链路 ComponentHealth 细分 (UI poll ≥ 30s)。 */
export async function getDetailedCoreHealth(): Promise<DetailedCoreHealth> {
  return apiFetch("/health/core/detailed", DetailedCoreHealthSchema);
}
