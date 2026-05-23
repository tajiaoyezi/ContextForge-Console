// task-6.1 §5.3 <FailedQueryList>：聚合 passed=false 的 query（去重）。
import type { CaseResult } from "@/lib/api/eval";

export interface FailedQueryListProps {
  cases: CaseResult[];
}

export function FailedQueryList({ cases }: FailedQueryListProps) {
  const failed = cases.filter((c) => !c.passed);
  if (failed.length === 0) {
    return (
      <p className="text-xs italic text-gray-500" data-testid="failed-query-empty">
        无失败 case（全部 passed）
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
    <ul className="space-y-1 text-xs" data-testid="failed-query-list">
      {unique.map((c) => (
        <li
          key={c.case_id}
          className="rounded border border-red-200 bg-red-50 px-3 py-1 font-mono text-red-800"
        >
          {c.query}
        </li>
      ))}
    </ul>
  );
}
