// task-6.1 §5.3 <MetricsTable>：name | value 排序表。
export interface MetricsTableProps {
  metrics: Record<string, number>;
}

export function MetricsTable({ metrics }: MetricsTableProps) {
  const sorted = Object.entries(metrics).sort(([a], [b]) => a.localeCompare(b));
  if (sorted.length === 0) {
    return (
      <p className="text-xs italic text-gray-500" data-testid="metrics-empty">
        Core 未提供 metrics（运行中或失败）
      </p>
    );
  }
  return (
    <table
      className="min-w-full border border-gray-200 text-sm"
      data-testid="metrics-table"
    >
      <thead>
        <tr className="bg-gray-50">
          <th className="border-b px-3 py-1.5 text-left font-medium">Metric</th>
          <th className="border-b px-3 py-1.5 text-right font-medium">Value</th>
        </tr>
      </thead>
      <tbody>
        {sorted.map(([k, v]) => (
          <tr key={k}>
            <td className="border-b px-3 py-1 font-mono text-xs">{k}</td>
            <td className="border-b px-3 py-1 text-right font-mono text-xs">{v.toFixed(4)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
