// task-6.1 §5.3 <MetricsTable>：name | value 排序表。
export interface MetricsTableProps {
  metrics: Record<string, number>;
}

export function MetricsTable({ metrics }: MetricsTableProps) {
  const sorted = Object.entries(metrics).sort(([a], [b]) => a.localeCompare(b));
  if (sorted.length === 0) {
    return (
      <p className="text-[11px] italic text-[var(--fg-4)]" data-testid="metrics-empty">
        核心未提供指标（运行中或失败）
      </p>
    );
  }
  return (
    <table
      className="min-w-full overflow-hidden rounded-[var(--radius-md)] border border-[var(--line-1)] text-[12px]"
      data-testid="metrics-table"
    >
      <thead>
        <tr className="bg-[var(--bg-2)] text-[10px] uppercase tracking-wider text-[var(--fg-4)]">
          <th className="border-b border-[var(--line-1)] px-3 py-2 text-left font-medium">指标</th>
          <th className="border-b border-[var(--line-1)] px-3 py-2 text-right font-medium">数值</th>
        </tr>
      </thead>
      <tbody className="divide-y divide-[var(--line-1)]">
        {sorted.map(([k, v]) => (
          <tr key={k} className="bg-[var(--bg-1)]">
            <td className="mono px-3 py-1.5 text-[11px] text-[var(--fg-1)]">{k}</td>
            <td className="num px-3 py-1.5 text-right text-[11px] text-[var(--fg-2)]">{v.toFixed(4)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
