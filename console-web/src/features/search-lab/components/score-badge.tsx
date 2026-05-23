// task-4.1 §5.3 <ScoreBadge>：score 视觉强度（≥0.8 绿 / 0.5-0.8 黄 / <0.5 灰）
export interface ScoreBadgeProps {
  score: number;
}

export function ScoreBadge({ score }: ScoreBadgeProps) {
  const cls =
    score >= 0.8
      ? "bg-green-100 text-green-800 border-green-300"
      : score >= 0.5
        ? "bg-yellow-100 text-yellow-800 border-yellow-300"
        : "bg-gray-100 text-gray-700 border-gray-300";
  return (
    <span
      className={`inline-flex items-center rounded border px-2 py-0.5 text-xs font-medium ${cls}`}
      data-testid="score-badge"
    >
      {score.toFixed(3)}
    </span>
  );
}
