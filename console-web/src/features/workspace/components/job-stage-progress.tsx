// task-3.2 §5.3 共享组件：阶段进度条 + {processed}/{total} files。
import type { IndexJob } from "@/lib/api/jobs";

export interface JobStageProgressProps {
  stage: IndexJob["stage"];
  processed: number;
  total: number;
}

export function JobStageProgress({ stage, processed, total }: JobStageProgressProps) {
  const pct = total > 0 ? Math.min(100, Math.round((processed / total) * 100)) : 0;
  const label = stage ?? "Queued";
  return (
    <div data-testid="job-stage-progress" className="space-y-1">
      <div className="flex items-center justify-between text-sm">
        <span className="font-medium">{label}</span>
        <span className="text-gray-600">
          {processed}/{total} files
        </span>
      </div>
      <div className="h-2 w-full overflow-hidden rounded bg-gray-200">
        <div
          className="h-full bg-blue-500 transition-all"
          style={{ width: `${pct}%` }}
          aria-label="progress"
        />
      </div>
    </div>
  );
}
