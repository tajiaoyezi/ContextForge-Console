// task-5.1 §3 共享组件：MemoryListItem — 一条 memory 摘要（memory_id /
// status badge / hit_count / source_type / updated_at）+ 点 row 跳详情。
// i18n 2026-05-24: status enum 显示中文 label，不破坏 test（test 用 OR 匹配）。
"use client";

import Link from "next/link";
import { Pin } from "lucide-react";
import type { MemoryItem } from "@/lib/api/memory";

export interface MemoryListItemProps {
  memory: MemoryItem;
}

// statusBadgeStyle 根据 status 选 Tailwind 颜色（无第三方 badge 库依赖）。
function statusBadgeStyle(status: string): string {
  switch (status) {
    case "active":
      return "bg-[var(--ok-soft)] text-[var(--ok)]";
    case "deprecated":
      return "bg-[var(--warn-soft)] text-[var(--warn)]";
    case "soft_deleted":
      return "bg-[var(--bg-3)] text-[var(--fg-4)]";
    default:
      return "bg-[var(--bg-2)] text-[var(--fg-3)]";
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
    <li
      data-testid="memory-list-item"
      data-pinned={memory.is_pinned ? "true" : "false"}
      className="flex items-center justify-between gap-3 px-3 py-2 text-[12px]"
    >
      <div className="flex min-w-0 items-center gap-1.5">
        {memory.is_pinned ? (
          <Pin
            size={11}
            className="shrink-0 text-[var(--accent-hi)]"
            aria-label="已置顶"
          />
        ) : null}
        <Link
          href={`/memory/${encodeURIComponent(memory.memory_id)}`}
          className="mono truncate text-[var(--accent)] hover:text-[var(--accent-hi)]"
        >
          {memory.memory_id}
        </Link>
      </div>
      <div className="flex shrink-0 items-center gap-3 text-[11px] text-[var(--fg-3)]">
        <span className={`inline-block rounded-[var(--radius-sm)] px-1.5 py-0.5 text-[10px] font-medium ${statusBadgeStyle(memory.status)}`}>
          {statusLabel(memory.status)}
        </span>
        <span className="mono" title="命中次数">命中：{memory.hit_count}</span>
        <span className="mono" title="来源类型">来源：{memory.source_type}</span>
        <span className="mono text-[var(--fg-4)]" title="最后更新">{new Date(memory.updated_at).toLocaleString()}</span>
      </div>
    </li>
  );
}
