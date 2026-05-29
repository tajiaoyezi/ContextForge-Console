// ADR-022 D1 visual closure —— Memory 列表排序 util（从 memory-list-page 内联 sort
// 抽出，便于单测覆盖「混合 pinned/unpinned 数组排序」AC）。
import type { MemoryItem } from "@/lib/api/memory";

/**
 * 按 pin 状态 + 更新时间排序：
 *   - `is_pinned: true` 项排前；
 *   - 同 pin 状态内按 `updated_at` 降序（保 v1.0 既有时间倒序语义）。
 *
 * 纯函数 + 不可变（返回新数组，不改入参）。`is_pinned` 在老 daemon 响应缺 key 时由
 * Zod `.default(false)` fallback 到 `false`，此处视为非 pinned —— 合理 fallback，不 throw。
 */
export function sortMemoriesByPin(items: MemoryItem[]): MemoryItem[] {
  return [...items].sort((a, b) => {
    if (a.is_pinned !== b.is_pinned) return a.is_pinned ? -1 : 1;
    return b.updated_at.localeCompare(a.updated_at);
  });
}
