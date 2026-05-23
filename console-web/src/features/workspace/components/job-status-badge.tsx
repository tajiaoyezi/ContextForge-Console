// task-3.2 §5.3 共享组件：5 状态 → 5 颜色 badge。
import type { IndexJob } from "@/lib/api/jobs";

export interface JobStatusBadgeProps {
  status: IndexJob["status"];
}

export function JobStatusBadge({ status }: JobStatusBadgeProps) {
  // RED 占位：GREEN 阶段填 5 状态 → 5 Tailwind 颜色 class
  return <span data-testid="job-status-badge">{status}</span>;
}
