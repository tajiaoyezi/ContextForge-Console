// task-6.1 §5.3 <CaseResultsList>：列表 case_id / query / score / passed badge。
import type { CaseResult } from "@/lib/api/eval";

export interface CaseResultsListProps {
  cases: CaseResult[];
  onCaseClick?: (c: CaseResult) => void;
}

export function CaseResultsList({ cases, onCaseClick }: CaseResultsListProps) {
  if (cases.length === 0) {
    return (
      <p className="text-[11px] italic text-[var(--fg-4)]" data-testid="case-results-empty">
        无用例结果（运行中 / 或数据集为空）
      </p>
    );
  }
  return (
    <ol className="flex flex-col gap-1" data-testid="case-results-list">
      {cases.map((c) => (
        <li key={c.case_id}>
          <button
            type="button"
            onClick={() => onCaseClick?.(c)}
            className="flex w-full items-center gap-3 rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-1)] px-3 py-2 text-left text-[12px] transition-colors hover:border-[var(--line-2)] hover:bg-[var(--bg-2)]"
          >
            <span className="mono text-[var(--fg-4)]">{c.case_id}</span>
            <span className="mono flex-1 truncate text-[var(--fg-2)]">{c.query}</span>
            <span className="num text-[var(--fg-3)]">{c.score.toFixed(3)}</span>
            <span
              className={`rounded-[var(--radius-sm)] px-1.5 py-0.5 text-[10px] font-medium ${
                c.passed
                  ? "bg-[var(--ok-soft)] text-[var(--ok)]"
                  : "bg-[var(--err-soft)] text-[var(--err)]"
              }`}
            >
              {c.passed ? "通过" : "失败"}
            </span>
          </button>
        </li>
      ))}
    </ol>
  );
}
