// task-3.2 §5.3 共享组件：5 状态 → 5 颜色 badge。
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

export function JobStatusBadge({ status }: JobStatusBadgeProps) {
  const cls = STATUS_STYLE[status] ?? "bg-gray-100 text-gray-600";
  return (
    <span
      data-testid="job-status-badge"
      className={`inline-block rounded px-2 py-0.5 text-xs font-medium ${cls}`}
    >
      {status}
    </span>
  );
}
