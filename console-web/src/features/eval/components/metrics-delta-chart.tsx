// task-6.1 §5.3 <MetricsDeltaChart>：Tailwind table 自绘指标对比（不引 Recharts）。
import type { MetricChange } from "@/lib/api/eval";

export interface MetricsDeltaChartProps {
  changes: MetricChange[];
  runIDs: string[];
}

export function MetricsDeltaChart({ changes, runIDs }: MetricsDeltaChartProps) {
  if (changes.length === 0) {
    return (
      <p className="text-[11px] italic text-[var(--fg-4)]" data-testid="metrics-delta-empty">
        无可对比指标
      </p>
    );
  }
  return (
    <div className="overflow-x-auto rounded-[var(--radius-md)] border border-[var(--line-1)]" data-testid="metrics-delta-chart">
      <table className="min-w-full text-[11px]">
        <thead>
          <tr className="bg-[var(--bg-2)] text-[10px] uppercase tracking-wider text-[var(--fg-4)]">
            <th className="border-b border-[var(--line-1)] px-3 py-2 text-left font-medium">指标</th>
            {runIDs.map((id, i) => (
              <th key={id} className="border-b border-[var(--line-1)] px-3 py-2 text-right font-medium">
                {i === 0 ? "基线" : `对比 ${id.slice(0, 10)}`}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y divide-[var(--line-1)]">
          {changes.map((mc) => (
            <tr key={mc.metric} className="bg-[var(--bg-1)]">
              <td className="mono px-3 py-1.5 text-[var(--fg-1)]">{mc.metric}</td>
              {mc.values.map((v, i) => {
                const delta = i === 0 ? 0 : mc.delta[i - 1];
                const arrow = i === 0 ? "" : delta > 0 ? "↑" : delta < 0 ? "↓" : "→";
                const cls =
                  i === 0
                    ? "text-[var(--fg-1)]"
                    : delta > 0
                      ? "text-[var(--ok)]"
                      : delta < 0
                        ? "text-[var(--err)]"
                        : "text-[var(--fg-4)]";
                return (
                  <td
                    key={i}
                    className={`num px-3 py-1.5 text-right ${cls}`}
                  >
                    {v.toFixed(4)}
                    {i > 0 ? (
                      <span className="ml-1">
                        {arrow}({delta >= 0 ? "+" : ""}
                        {delta.toFixed(4)})
                      </span>
                    ) : null}
                  </td>
                );
              })}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
