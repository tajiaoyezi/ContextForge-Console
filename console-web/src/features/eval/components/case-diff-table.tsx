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
        <h3 className="mb-2 text-[12px] font-medium text-[var(--err)]">
          回归（{regressions.length}）
        </h3>
        {regressions.length === 0 ? (
          <p className="text-[11px] italic text-[var(--fg-4)]">无回归</p>
        ) : (
          <ul className="flex flex-col gap-1">
            {regressions.map((d) => (
              <li
                key={d.case_id}
                className="rounded-[var(--radius-sm)] border border-[var(--err)] bg-[var(--err-soft)] px-2 py-1 text-[11px]"
              >
                <div className="mono text-[var(--fg-1)]">{d.case_id}</div>
                <div className="truncate text-[var(--fg-2)]">{d.query}</div>
                <div className="text-[var(--fg-4)]">{d.statuses.join(" → ")}</div>
              </li>
            ))}
          </ul>
        )}
      </section>
      <section>
        <h3 className="mb-2 text-[12px] font-medium text-[var(--ok)]">
          修复（{fixes.length}）
        </h3>
        {fixes.length === 0 ? (
          <p className="text-[11px] italic text-[var(--fg-4)]">无修复</p>
        ) : (
          <ul className="flex flex-col gap-1">
            {fixes.map((d) => (
              <li
                key={d.case_id}
                className="rounded-[var(--radius-sm)] border border-[var(--ok)] bg-[var(--ok-soft)] px-2 py-1 text-[11px]"
              >
                <div className="mono text-[var(--fg-1)]">{d.case_id}</div>
                <div className="truncate text-[var(--fg-2)]">{d.query}</div>
                <div className="text-[var(--fg-4)]">{d.statuses.join(" → ")}</div>
              </li>
            ))}
          </ul>
        )}
      </section>
      <p className="col-span-2 text-[11px] italic text-[var(--fg-4)]">
        稳定（无变化）：{stableCount}
      </p>
    </div>
  );
}
