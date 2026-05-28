// task-5.1 §5.3 lib/api/memory.ts — 消费 task-5.1 memory handler /api/v1/memory/*
// 5 端点（GET /memory + GET /memory/:id + POST /memory/:id/pin +
// POST /memory/:id/deprecate + POST /memory/:id/soft-delete）。
// deprecate/soft-delete 自动注入双因子 X-Confirm + ?confirm=true；
// pin 非破坏性不注入。
//
// D5 安全语义（task-2.1 / spec §3）：content_preview 字段经 PreviewMiddleware /
// MaybeRedactPreview helper 在后端清空（CONSOLE_API_PREVIEW=false 默认），
// 前端 schema 用 z.string() 但允许空串；UI 层根据空串渲染"Preview 已禁用"占位。
import { z } from "zod";
import { apiFetch, apiFetchVoid } from "./_fetch";

// 镜像 contractv1.MemoryItem must-have 9 字段（PRD §Technical Approach +
// spec §5.3 注释）：memory_id / agent_scope / content_preview / source_type /
// source_ref / created_at / updated_at / hit_count / status。
//
// is_pinned 系 ADR-022 D1 add-only 扩展。ContextForge v0.10+ daemon 响应带真值；
// v0.9 及更早响应缺 key → `.default(false)` 让 Zod 接受 undefined → false，避免
// fail-closed 把"老 daemon + 新 web"组合拒掉（ADR-022 D4 兼容路径）。
export const MemoryItemSchema = z.object({
  memory_id: z.string(),
  agent_scope: z.string(),
  content_preview: z.string(),
  source_type: z.string(),
  source_ref: z.string(),
  created_at: z.string(),
  updated_at: z.string(),
  hit_count: z.number().int().nonnegative(),
  status: z.string(),
  is_pinned: z.boolean().default(false),
});
export type MemoryItem = z.infer<typeof MemoryItemSchema>;

export interface ListMemoryParams {
  agent_id: string;
  scope?: string;
  namespace?: string;
  include_deleted?: boolean;
}

function buildListQuery(params: ListMemoryParams): string {
  const q = new URLSearchParams();
  q.set("agent_id", params.agent_id);
  if (params.scope) q.set("scope", params.scope);
  if (params.namespace) q.set("namespace", params.namespace);
  if (params.include_deleted) q.set("include_deleted", "true");
  return `?${q.toString()}`;
}

/** GET /api/v1/memory — 按 agent scope 列 memory item。 */
export async function listMemory(params: ListMemoryParams): Promise<MemoryItem[]> {
  return apiFetch(`/memory${buildListQuery(params)}`, z.array(MemoryItemSchema));
}

/** GET /api/v1/memory/:id — 详情（含 source_type / source_ref / content_preview）。 */
export async function getMemory(id: string): Promise<MemoryItem> {
  return apiFetch(`/memory/${encodeURIComponent(id)}`, MemoryItemSchema);
}

/** POST /api/v1/memory/:id/pin — 标记重要（非破坏性，不注入双因子）。 */
export async function pinMemory(id: string): Promise<void> {
  await apiFetchVoid(`/memory/${encodeURIComponent(id)}/pin`, {
    method: "POST",
  });
}

/** POST /api/v1/memory/:id/deprecate — 标记过期/污染（破坏性，自动双因子）。 */
export async function deprecateMemory(id: string): Promise<void> {
  await apiFetchVoid(`/memory/${encodeURIComponent(id)}/deprecate`, {
    method: "POST",
    confirm: true,
  });
}

/** POST /api/v1/memory/:id/soft-delete — 软删除（破坏性，自动双因子；不触发 hard delete）。 */
export async function softDeleteMemory(id: string): Promise<void> {
  await apiFetchVoid(`/memory/${encodeURIComponent(id)}/soft-delete`, {
    method: "POST",
    confirm: true,
  });
}
