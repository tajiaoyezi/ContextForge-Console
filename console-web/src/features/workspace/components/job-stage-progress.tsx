// task-3.2 §5.3 共享组件：阶段进度条 + {processed}/{total} files。
import type { IndexJob } from "@/lib/api/jobs";

export interface JobStageProgressProps {
  stage: IndexJob["stage"];
  processed: number;
  total: number;
}

export function JobStageProgress({ stage, processed, total }: JobStageProgressProps) {
  // RED 占位
  return (
    <div data-testid="job-stage-progress">
      {stage ?? "Queued"} {processed}/{total}
    </div>
  );
}
