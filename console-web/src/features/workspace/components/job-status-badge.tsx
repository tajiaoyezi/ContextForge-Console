// task-3.2 §5.3 共享组件：5 状态 → 5 颜色 badge（i18n 2026-05-24 加 zh-CN label 映射）。
import type { IndexJob } from "@/lib/api/jobs";

export interface JobStatusBadgeProps {
  status: IndexJob["status"];
}

const STATUS_STYLE: Record<IndexJob["status"], string> = {
  queued: "bg-gray-200 text-gray-800",
  running: "bg-blue-200 text-blue-800",
  succeeded: "bg-green-200 text-green-800",
  failed: "bg-red-200 text-red-800",
  cancelled: "bg-orange-200 text-orange-800",
};

const STATUS_LABEL: Record<IndexJob["status"], string> = {
  queued: "排队中",
  running: "运行中",
  succeeded: "已完成",
  failed: "已失败",
  cancelled: "已取消",
};

export function JobStatusBadge({ status }: JobStatusBadgeProps) {
  const cls = STATUS_STYLE[status] ?? "bg-gray-100 text-gray-600";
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
