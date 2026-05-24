// task-4.1 §5.3 <ScoreBadge>：score 视觉强度（≥0.8 绿 / 0.5-0.8 黄 / <0.5 灰）
export interface ScoreBadgeProps {
  score: number;
}

export function ScoreBadge({ score }: ScoreBadgeProps) {
  const cls =
    score >= 0.8
      ? "bg-[var(--ok-soft)] text-[var(--ok)] border-[var(--ok)]"
      : score >= 0.5
        ? "bg-[var(--warn-soft)] text-[var(--warn)] border-[var(--warn)]"
        : "bg-[var(--bg-2)] text-[var(--fg-3)] border-[var(--line-1)]";
  return (
    <span
      className={`mono inline-flex items-center rounded-[var(--radius-sm)] border px-2 py-0.5 text-[11px] font-medium ${cls}`}
      data-testid="score-badge"
    >
      {score.toFixed(3)}
    </span>
  );
}
