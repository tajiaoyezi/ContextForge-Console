// task-7.2 §5.3 ObservabilityDashboardPage — 5 链路面板 + 错误日志 + 性能指标。
"use client";

import { useQuery } from "@tanstack/react-query";
import { getAggregated, type ChainSummary } from "@/lib/api/observability";
import { LinkBadge, type ChainKey } from "./components/link-badge";

const CHAINS: ChainKey[] = ["jobs", "search", "memory", "eval", "agent"];

export default function ObservabilityDashboardPage() {
  const { data, error, isLoading } = useQuery({
    queryKey: ["observability", "aggregated"],
    queryFn: getAggregated,
    refetchInterval: 5000, // 5s 自动刷新
  });

  if (isLoading) {
    return <p className="p-6 text-sm text-gray-600">加载 observability 聚合中...</p>;
  }
  if (error || !data) {
    return (
      <p className="m-6 rounded border border-red-300 bg-red-50 p-3 text-sm text-red-800">
        加载失败：{(error as Error | undefined)?.message ?? "aggregated 不可用"}
      </p>
    );
  }

  return (
    <main className="mx-auto max-w-6xl space-y-4 p-6" data-testid="observability-dashboard-page">
      <header>
        <h1 className="text-xl font-semibold">Observability</h1>
        <p className="text-xs text-gray-600">5 链路（jobs / search / memory / eval / agent）聚合视图 + 错误日志 + 性能指标</p>
      </header>

      <section className="grid grid-cols-1 gap-3 md:grid-cols-2 lg:grid-cols-5">
        {CHAINS.map((chain) => {
          const c = data.chains[chain] ?? emptyChain();
          return <ChainPanel key={chain} chain={chain} summary={c} />;
        })}
      </section>

      <section className="space-y-2">
        <h2 className="text-sm font-medium text-red-800">Recent Errors / Warnings</h2>
        <ErrorEventList chains={data.chains} />
      </section>
    </main>
  );
}

function emptyChain(): ChainSummary {
  return { recent_events: [], error_count: 0, average_millis: 0, sample_count: 0 };
}

function ChainPanel({ chain, summary }: { chain: ChainKey; summary: ChainSummary }) {
  return (
    <article
      className="space-y-1 rounded-lg border border-gray-200 bg-white p-3"
      data-testid={`chain-panel-${chain}`}
    >
      <header className="flex items-center justify-between">
        <LinkBadge chain={chain} />
        <span className="text-xs text-gray-500">samples: {summary.sample_count}</span>
      </header>
      <div className="text-xs">
        <div>
          <span className="text-gray-600">错误：</span>
          <span className={summary.error_count > 0 ? "font-medium text-red-700" : "text-gray-700"}>
            {summary.error_count}
          </span>
        </div>
        <div>
          <span className="text-gray-600">平均耗时：</span>
          <span className="font-mono text-gray-700">{summary.average_millis.toFixed(1)} ms</span>
        </div>
      </div>
      <div className="border-t pt-1">
        <p className="text-[10px] uppercase text-gray-400">最近 {summary.recent_events.length} 事件</p>
        <ul className="space-y-0.5">
          {summary.recent_events.slice(-3).reverse().map((ev) => (
            <li
              key={ev.event_id}
              className="truncate text-[11px] font-mono text-gray-600"
              title={ev.message}
            >
              <span
                className={
                  ev.severity === "error"
                    ? "text-red-600"
                    : ev.severity === "warning"
                      ? "text-amber-600"
                      : "text-gray-500"
                }
              >
                [{ev.severity}]
              </span>{" "}
              {ev.message}
            </li>
          ))}
        </ul>
      </div>
    </article>
  );
}

function ErrorEventList({ chains }: { chains: Record<string, ChainSummary> }) {
  const allErrors = Object.values(chains)
    .flatMap((c) => c.recent_events)
    .filter((ev) => ev.severity === "error" || ev.severity === "warning")
    .sort((a, b) => b.timestamp.localeCompare(a.timestamp))
    .slice(0, 20);
  if (allErrors.length === 0) {
    return (
      <p className="text-xs italic text-gray-500" data-testid="errors-empty">
        无错误事件 — 全链路 healthy
      </p>
    );
  }
  return (
    <ul className="space-y-1" data-testid="error-event-list">
      {allErrors.map((ev) => (
        <li
          key={ev.event_id}
          className="flex items-center gap-2 rounded border border-red-200 bg-red-50 px-2 py-1 text-xs"
        >
          <LinkBadge chain={ev.source} />
          <span
            className={`rounded px-1.5 py-0.5 font-medium ${
              ev.severity === "error" ? "bg-red-100 text-red-800" : "bg-amber-100 text-amber-800"
            }`}
          >
            {ev.severity}
          </span>
          <span className="flex-1 truncate text-gray-700">{ev.message}</span>
          <span className="text-gray-500">{ev.timestamp.slice(11, 19)}</span>
        </li>
      ))}
    </ul>
  );
}
