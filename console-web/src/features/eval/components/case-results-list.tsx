// task-6.1 §5.3 <CaseResultsList>：列表 case_id / query / score / passed badge。
import type { CaseResult } from "@/lib/api/eval";

export interface CaseResultsListProps {
  cases: CaseResult[];
  onCaseClick?: (c: CaseResult) => void;
}

export function CaseResultsList({ cases, onCaseClick }: CaseResultsListProps) {
  if (cases.length === 0) {
    return (
      <p className="text-xs italic text-gray-500" data-testid="case-results-empty">
        无 case_results（运行中 / 或 dataset 为空）
      </p>
    );
  }
  return (
    <ol className="space-y-1" data-testid="case-results-list">
      {cases.map((c) => (
        <li key={c.case_id}>
          <button
            type="button"
            onClick={() => onCaseClick?.(c)}
            className="flex w-full items-center gap-3 rounded border border-gray-200 bg-white px-3 py-2 text-left text-xs hover:bg-gray-50"
          >
            <span className="font-mono text-gray-500">{c.case_id}</span>
            <span className="flex-1 truncate font-mono text-gray-800">{c.query}</span>
            <span className="font-mono text-gray-600">{c.score.toFixed(3)}</span>
            <span
              className={`rounded px-1.5 py-0.5 font-medium ${
                c.passed
                  ? "bg-green-100 text-green-800"
                  : "bg-red-100 text-red-800"
              }`}
            >
              {c.passed ? "passed" : "failed"}
            </span>
          </button>
        </li>
      ))}
    </ol>
  );
}
