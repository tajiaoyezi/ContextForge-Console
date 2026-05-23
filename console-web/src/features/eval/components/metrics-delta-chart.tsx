// task-6.1 §5.3 <MetricsDeltaChart>：Tailwind table 自绘指标对比（不引 Recharts）。
import type { MetricChange } from "@/lib/api/eval";

export interface MetricsDeltaChartProps {
  changes: MetricChange[];
  runIDs: string[];
}

export function MetricsDeltaChart({ changes, runIDs }: MetricsDeltaChartProps) {
  if (changes.length === 0) {
    return (
      <p className="text-xs italic text-gray-500" data-testid="metrics-delta-empty">
        无可对比 metric
      </p>
    );
  }
  return (
    <div className="overflow-x-auto" data-testid="metrics-delta-chart">
      <table className="min-w-full border border-gray-200 text-xs">
        <thead>
          <tr className="bg-gray-50">
            <th className="border-b px-3 py-1.5 text-left font-medium">Metric</th>
            {runIDs.map((id, i) => (
              <th key={id} className="border-b px-3 py-1.5 text-right font-medium">
                {i === 0 ? "baseline" : `vs ${id.slice(0, 10)}`}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {changes.map((mc) => (
            <tr key={mc.metric}>
              <td className="border-b px-3 py-1 font-mono">{mc.metric}</td>
              {mc.values.map((v, i) => {
                const delta = i === 0 ? 0 : mc.delta[i - 1];
                const arrow = i === 0 ? "" : delta > 0 ? "↑" : delta < 0 ? "↓" : "→";
                const cls =
                  i === 0
                    ? "text-gray-900"
                    : delta > 0
                      ? "text-green-700"
                      : delta < 0
                        ? "text-red-700"
                        : "text-gray-500";
                return (
                  <td
                    key={i}
                    className={`border-b px-3 py-1 text-right font-mono ${cls}`}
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
