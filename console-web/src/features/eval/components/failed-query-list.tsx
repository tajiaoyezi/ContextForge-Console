// task-6.1 §5.3 <FailedQueryList>：聚合 passed=false 的 query（去重）。
import type { CaseResult } from "@/lib/api/eval";

export interface FailedQueryListProps {
  cases: CaseResult[];
}

export function FailedQueryList({ cases }: FailedQueryListProps) {
  const failed = cases.filter((c) => !c.passed);
  if (failed.length === 0) {
    return (
      <p className="text-[11px] italic text-[var(--fg-4)]" data-testid="failed-query-empty">
        无失败用例（全部通过）
      </p>
    );
  }
  // 去重 query（保留首次顺序）
  const seen = new Set<string>();
  const unique = failed.filter((c) => {
    if (seen.has(c.query)) return false;
    seen.add(c.query);
    return true;
  });
  return (
    <ul className="flex flex-col gap-1 text-[12px]" data-testid="failed-query-list">
      {unique.map((c) => (
        <li
          key={c.case_id}
          className="mono rounded-[var(--radius-sm)] border border-[var(--err)] bg-[var(--err-soft)] px-3 py-1 text-[var(--fg-1)]"
        >
          {c.query}
        </li>
      ))}
    </ul>
  );
}
