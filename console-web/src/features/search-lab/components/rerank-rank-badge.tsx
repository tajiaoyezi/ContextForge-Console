// task-4.2 §5.3 <RerankRankBadge>：before → after 视觉变化（绿/红/灰 + null 占位）。
//
// AC2 / R7：before/after 任一 null → "-"（不静默零值）。
export interface RerankRankBadgeProps {
  before: number | null;
  after: number | null;
}

export function RerankRankBadge({ before, after }: RerankRankBadgeProps) {
  if (before === null || after === null) {
    return (
      <span
        className="inline-flex items-center rounded border border-gray-200 bg-gray-50 px-2 py-0.5 text-xs text-gray-500"
        data-testid="rerank-rank-badge"
      >
        - (rerank N/A)
      </span>
    );
  }
  let cls = "bg-gray-100 text-gray-700 border-gray-300"; // 相等
  let arrow = "→";
  if (after < before) {
    cls = "bg-green-100 text-green-800 border-green-300"; // 提升
    arrow = "↑";
  } else if (after > before) {
    cls = "bg-red-100 text-red-800 border-red-300"; // 降权
    arrow = "↓";
  }
  return (
    <span
      className={`inline-flex items-center gap-1 rounded border px-2 py-0.5 text-xs font-medium ${cls}`}
      data-testid="rerank-rank-badge"
    >
      <span>{before}</span>
      <span>{arrow}</span>
      <span>{after}</span>
    </span>
  );
}
