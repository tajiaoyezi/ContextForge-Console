// task-6.1 §5.3 <CaseDiffTable>：双列 regression / fix + 底部 stable 计数。
import type { CaseDiff } from "@/lib/api/eval";

export interface CaseDiffTableProps {
  regressions: CaseDiff[];
  fixes: CaseDiff[];
  stableCount: number;
}

export function CaseDiffTable({ regressions, fixes, stableCount }: CaseDiffTableProps) {
  return (
    <div className="grid grid-cols-2 gap-4" data-testid="case-diff-table">
      <section>
        <h3 className="text-sm font-medium text-red-800">
          Regressions ({regressions.length})
        </h3>
        {regressions.length === 0 ? (
          <p className="text-xs italic text-gray-500">无 regression</p>
        ) : (
          <ul className="space-y-1">
            {regressions.map((d) => (
              <li
                key={d.case_id}
                className="rounded border border-red-200 bg-red-50 px-2 py-1 text-xs"
              >
                <div className="font-mono text-red-900">{d.case_id}</div>
                <div className="truncate text-gray-700">{d.query}</div>
                <div className="text-gray-500">{d.statuses.join(" → ")}</div>
              </li>
            ))}
          </ul>
        )}
      </section>
      <section>
        <h3 className="text-sm font-medium text-green-800">
          Fixes ({fixes.length})
        </h3>
        {fixes.length === 0 ? (
          <p className="text-xs italic text-gray-500">无 fix</p>
        ) : (
          <ul className="space-y-1">
            {fixes.map((d) => (
              <li
                key={d.case_id}
                className="rounded border border-green-200 bg-green-50 px-2 py-1 text-xs"
              >
                <div className="font-mono text-green-900">{d.case_id}</div>
                <div className="truncate text-gray-700">{d.query}</div>
                <div className="text-gray-500">{d.statuses.join(" → ")}</div>
              </li>
            ))}
          </ul>
        )}
      </section>
      <p className="col-span-2 text-xs italic text-gray-500">
        stable (无变化): {stableCount}
      </p>
    </div>
  );
}
