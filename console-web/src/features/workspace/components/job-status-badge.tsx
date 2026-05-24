// task-3.2 §5.3 共享组件：5 状态 → 5 颜色 badge（i18n 2026-05-24 加 zh-CN label 映射）。
import type { IndexJob } from "@/lib/api/jobs";

export interface JobStatusBadgeProps {
  status: IndexJob["status"];
}

const STATUS_STYLE: Record<IndexJob["status"], string> = {
  queued: "bg-[var(--idle-soft)] text-[var(--fg-2)]",
  running: "bg-[var(--accent-soft)] text-[var(--accent-hi)]",
  succeeded: "bg-[var(--ok-soft)] text-[var(--ok)]",
  failed: "bg-[var(--err-soft)] text-[var(--err)]",
  cancelled: "bg-[var(--warn-soft)] text-[var(--warn)]",
};

const STATUS_LABEL: Record<IndexJob["status"], string> = {
  queued: "排队中",
  running: "运行中",
  succeeded: "已完成",
  failed: "已失败",
  cancelled: "已取消",
};

export function JobStatusBadge({ status }: JobStatusBadgeProps) {
  const cls = STATUS_STYLE[status] ?? "bg-[var(--bg-2)] text-[var(--fg-3)]";
  const label = STATUS_LABEL[status] ?? status;
  return (
    <span
      data-testid="job-status-badge"
      className={`inline-block rounded px-2 py-0.5 text-xs font-medium ${cls}`}
    >
      {label}
    </span>
  );
}
