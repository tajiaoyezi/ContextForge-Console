// task-7.2 §5.3 ObservabilityDashboardPage — 5 链路面板 + 错误日志 + 性能指标。
// v1.0 redesign (PR #73): PageHead + 5 链路 grid + ErrorEventList with design tokens
"use client";

import { useQuery } from "@tanstack/react-query";
import { CheckCircle2 } from "lucide-react";

import { getAggregated, type ChainSummary } from "@/lib/api/observability";
import { Badge, type BadgeProps } from "@/components/ui/badge";
import { LinkBadge, type ChainKey } from "./components/link-badge";

const CHAINS: ChainKey[] = ["jobs", "search", "memory", "eval", "agent"];

const SEVERITY_TONE: Record<string, BadgeProps["tone"]> = {
  error: "err",
  warning: "warn",
  info: "accent",
};

export default function ObservabilityDashboardPage() {
  const { data, error, isLoading } = useQuery({
    queryKey: ["observability", "aggregated"],
    queryFn: getAggregated,
    refetchInterval: 5000, // 5s 自动刷新
  });

  if (isLoading) {
    return (
      <p className="p-6 text-[12px] text-[var(--fg-3)]">
        加载 observability 聚合中…
      </p>
    );
  }
  if (error || !data) {
    return (
      <div className="-m-6 p-6">
        <p
          className="rounded-[var(--radius-md)] border border-[var(--err)] bg-[var(--err-soft)] p-3 text-[12.5px] text-[var(--fg-1)]"
          role="alert"
        >
          加载失败：
          {(error as Error | undefined)?.message ?? "aggregated 不可用"}
        </p>
      </div>
    );
  }

  return (
    <div
      data-testid="observability-dashboard-page"
      className="-m-6 flex h-[calc(100vh-3rem)] flex-col"
    >
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="text-[15px] font-semibold leading-tight">Observability</h1>
          <p className="text-[11px] text-[var(--fg-3)]">
            5 链路 (jobs / search / memory / eval / agent) 聚合视图 + 错误日志 + 性能指标
          </p>
        </div>
        <Badge tone="ok" className="mono">
          auto-refresh · 5s
        </Badge>
      </header>

      <div className="scroll-y flex-1 p-4">
        <section className="mb-4 grid grid-cols-1 gap-3 md:grid-cols-2 lg:grid-cols-5">
          {CHAINS.map((chain) => {
            const c = data.chains[chain] ?? emptyChain();
            return <ChainPanel key={chain} chain={chain} summary={c} />;
          })}
        </section>

        <section>
          <h2 className="mb-2 text-[12px] font-medium text-[var(--fg-2)]">
            Recent Errors / Warnings
          </h2>
          <ErrorEventList chains={data.chains} />
        </section>
      </div>
    </div>
  );
}

function emptyChain(): ChainSummary {
  return {
    recent_events: [],
    error_count: 0,
    average_millis: 0,
    sample_count: 0,
  };
}

function ChainPanel({
  chain,
  summary,
}: {
  chain: ChainKey;
  summary: ChainSummary;
}) {
  return (
    <article
      data-testid={`chain-panel-${chain}`}
      className="flex flex-col gap-2 rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] p-3"
    >
      <header className="flex items-center justify-between">
        <LinkBadge chain={chain} />
        <span className="num text-[11px] text-[var(--fg-4)]">
          samples: {summary.sample_count}
        </span>
      </header>
      <div className="flex flex-col gap-0.5 text-[11.5px]">
        <div className="flex items-center justify-between">
          <span className="text-[var(--fg-3)]">错误</span>
          <span
            className={
              summary.error_count > 0
                ? "num font-medium text-[var(--err)]"
                : "num text-[var(--fg-2)]"
            }
          >
            {summary.error_count}
          </span>
        </div>
        <div className="flex items-center justify-between">
          <span className="text-[var(--fg-3)]">平均耗时</span>
          <span className="num text-[var(--fg-2)]">
            {summary.average_millis.toFixed(1)} ms
          </span>
        </div>
      </div>
      <div className="border-t border-[var(--line-1)] pt-1.5">
        <p className="mb-1 text-[10px] uppercase tracking-wider text-[var(--fg-4)]">
          最近 {summary.recent_events.length} 事件
        </p>
        <ul className="flex flex-col gap-0.5">
          {summary.recent_events
            .slice(-3)
            .reverse()
            .map((ev) => (
              <li
                key={ev.event_id}
                className="mono truncate text-[10.5px] text-[var(--fg-3)]"
                title={ev.message}
              >
                <span
                  className={
                    ev.severity === "error"
                      ? "text-[var(--err)]"
                      : ev.severity === "warning"
                      ? "text-[var(--warn)]"
                      : "text-[var(--fg-4)]"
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

function ErrorEventList({
  chains,
}: {
  chains: Record<string, ChainSummary>;
}) {
  const allErrors = Object.values(chains)
    .flatMap((c) => c.recent_events)
    .filter((ev) => ev.severity === "error" || ev.severity === "warning")
    .sort((a, b) => b.timestamp.localeCompare(a.timestamp))
    .slice(0, 20);

  if (allErrors.length === 0) {
    return (
      <div
        data-testid="errors-empty"
        className="flex items-center gap-2 rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] px-3 py-2.5 text-[12px] text-[var(--fg-3)]"
      >
        <CheckCircle2 size={14} className="text-[var(--ok)]" />
        无错误事件 — 全链路 healthy
      </div>
    );
  }

  return (
    <ul
      data-testid="error-event-list"
      className="flex flex-col divide-y divide-[var(--line-1)] rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]"
    >
      {allErrors.map((ev) => (
        <li
          key={ev.event_id}
          className="flex items-center gap-2.5 px-3 py-1.5 text-[12px]"
        >
          <LinkBadge chain={ev.source} />
          <Badge tone={SEVERITY_TONE[ev.severity] ?? "idle"}>{ev.severity}</Badge>
          <span className="flex-1 truncate text-[var(--fg-2)]">{ev.message}</span>
          <span className="mono text-[11px] text-[var(--fg-4)]">
            {ev.timestamp.slice(11, 19)}
          </span>
        </li>
      ))}
    </ul>
  );
}
