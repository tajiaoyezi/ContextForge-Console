// task-3.2 §5.3 共享组件：阶段进度条 + {processed}/{total} 文件（i18n 2026-05-24）。
import type { IndexJob } from "@/lib/api/jobs";

export interface JobStageProgressProps {
  stage: IndexJob["stage"];
  processed: number;
  total: number;
}

const STAGE_LABEL: Record<string, string> = {
  parse: "解析",
  chunk: "分块",
  embed: "嵌入",
  index: "索引",
  queued: "排队中",
};

export function JobStageProgress({ stage, processed, total }: JobStageProgressProps) {
  const pct = total > 0 ? Math.min(100, Math.round((processed / total) * 100)) : 0;
  const rawLabel = stage ?? "queued";
  const label = STAGE_LABEL[rawLabel.toLowerCase()] ?? rawLabel;
  return (
    <div data-testid="job-stage-progress" className="space-y-1">
      <div className="flex items-center justify-between text-[12px]">
        <span className="font-medium text-[var(--fg-1)]">{label}</span>
        <span className="num text-[var(--fg-3)]">
          {processed}/{total} 文件
        </span>
      </div>
      <div className="h-1.5 w-full overflow-hidden rounded-[var(--radius-sm)] bg-[var(--bg-3)]">
        <div
          className="h-full bg-[var(--accent)] transition-all"
          style={{ width: `${pct}%` }}
          aria-label="进度"
        />
      </div>
    </div>
  );
}
