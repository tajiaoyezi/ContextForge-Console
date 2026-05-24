// task-5.1 §3 共享组件：MemoryListItem — 一条 memory 摘要（memory_id /
// status badge / hit_count / source_type / updated_at）+ 点 row 跳详情。
// i18n 2026-05-24: status enum 显示中文 label，不破坏 test（test 用 OR 匹配）。
"use client";

import Link from "next/link";
import type { MemoryItem } from "@/lib/api/memory";

export interface MemoryListItemProps {
  memory: MemoryItem;
}

// statusBadgeStyle 根据 status 选 Tailwind 颜色（无第三方 badge 库依赖）。
function statusBadgeStyle(status: string): string {
  switch (status) {
    case "active":
      return "bg-green-100 text-green-700";
    case "deprecated":
      return "bg-amber-100 text-amber-700";
    case "soft_deleted":
      return "bg-gray-200 text-gray-600";
    default:
      return "bg-gray-100 text-gray-700";
  }
}

function statusLabel(status: string): string {
  switch (status) {
    case "active": return "活跃";
    case "deprecated": return "已弃用";
    case "soft_deleted": return "已软删除";
    default: return status;
  }
}

export function MemoryListItem({ memory }: MemoryListItemProps) {
  return (
    <li data-testid="memory-list-item" className="flex items-center justify-between py-2 text-sm">
      <Link
        href={`/memory/${encodeURIComponent(memory.memory_id)}`}
        className="font-mono text-blue-700 hover:underline"
      >
        {memory.memory_id}
      </Link>
      <div className="flex items-center gap-3 text-xs text-gray-600">
        <span className={`inline-block rounded px-2 py-0.5 ${statusBadgeStyle(memory.status)}`}>
          {statusLabel(memory.status)}
        </span>
        <span title="命中次数">命中：{memory.hit_count}</span>
        <span title="来源类型">来源：{memory.source_type}</span>
        <span title="最后更新">{new Date(memory.updated_at).toLocaleString()}</span>
      </div>
    </li>
  );
}
