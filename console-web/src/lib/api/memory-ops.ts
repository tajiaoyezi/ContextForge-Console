// task-5.1 §5.3 lib/api/memory-ops.ts — 消费 GET /api/v1/memory-ops/history。
// 列 operation records（按 memory_id / op_type / time window / limit 过滤）；
// Zod schema 镜像 contractv1.MemoryOperation 8 字段 + 容忍 metadata / availability。
import { z } from "zod";
import { apiFetch } from "./_fetch";

// 镜像 contractv1.MemoryOperation must-have（spec §5.3 contractv1 新增段）：
// id / memory_id / op_type / actor / created_at / schema_version + 可选
// metadata / field_availability（后端透明经过；UI 不强约束）。
export const MemoryOperationSchema = z.object({
  id: z.string(),
  memory_id: z.string(),
  op_type: z.string(),
  actor: z.string(),
  created_at: z.string(),
  schema_version: z.string(),
  metadata: z.record(z.unknown()).optional(),
  field_availability: z
    .object({
      object: z.string(),
      missing_must_have_fields: z.array(z.string()).nullable().optional(),
    })
    .optional(),
});
export type MemoryOperation = z.infer<typeof MemoryOperationSchema>;

export interface OpsHistoryFilter {
  memory_id?: string;
  op_type?: "pin" | "deprecate" | "soft_delete";
  since?: string;
  until?: string;
  limit?: number;
}

function buildHistoryQuery(filter?: OpsHistoryFilter): string {
  if (!filter) return "";
  const q = new URLSearchParams();
  if (filter.memory_id) q.set("memory_id", filter.memory_id);
  if (filter.op_type) q.set("op_type", filter.op_type);
  if (filter.since) q.set("since", filter.since);
  if (filter.until) q.set("until", filter.until);
  if (filter.limit !== undefined) q.set("limit", String(filter.limit));
  const s = q.toString();
  return s ? `?${s}` : "";
}

/** GET /api/v1/memory-ops/history — 列 memory operation records。 */
export async function listOperationHistory(
  filter?: OpsHistoryFilter
): Promise<MemoryOperation[]> {
  return apiFetch(`/memory-ops/history${buildHistoryQuery(filter)}`, z.array(MemoryOperationSchema));
}
