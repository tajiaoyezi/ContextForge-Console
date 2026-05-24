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
        className="inline-flex items-center rounded-[var(--radius-sm)] border border-[var(--line-1)] bg-[var(--bg-2)] px-2 py-0.5 text-[11px] text-[var(--fg-4)]"
        data-testid="rerank-rank-badge"
      >
        - (无重排数据)
      </span>
    );
  }
  let cls = "bg-[var(--bg-2)] text-[var(--fg-3)] border-[var(--line-1)]"; // 相等
  let arrow = "→";
  if (after < before) {
    cls = "bg-[var(--ok-soft)] text-[var(--ok)] border-[var(--ok)]"; // 提升
    arrow = "↑";
  } else if (after > before) {
    cls = "bg-[var(--err-soft)] text-[var(--err)] border-[var(--err)]"; // 降权
    arrow = "↓";
  }
  return (
    <span
      className={`mono inline-flex items-center gap-1 rounded-[var(--radius-sm)] border px-2 py-0.5 text-[11px] font-medium ${cls}`}
      data-testid="rerank-rank-badge"
    >
      <span>{before}</span>
      <span>{arrow}</span>
      <span>{after}</span>
    </span>
  );
}
