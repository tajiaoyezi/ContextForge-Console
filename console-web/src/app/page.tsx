// v1.0 redesign (PR #74): Dashboard 完整布局 4 KPI + 2 list + Trend + Live events
// PR #93 (2026-05-26): 5/8 panel 真接 BFF；ContextForge v0.7.2 contract 未暴露的 3 KPI
// + 2 panel（已索引块 / 记忆条目 / 平均召回率 / 最近查询 / 召回趋势）打 "—" 占位。
// 详 docs/integration/contextforge-http-checklist.md §6.4。
// 保 data-testid="dashboard-page" + textContent 含 "仪表盘" 保 TEST-1.5.1 契约。
"use client";

import { useEffect, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Activity, Brain, Database, Layers, Search } from "lucide-react";
import Link from "next/link";

import { getCoreHealth } from "@/lib/api/core-health";
import { listJobs, type IndexJob } from "@/lib/api/jobs";
import { subscribeSSE, type ObservabilityEvent } from "@/lib/api/sse";

export default function DashboardPage() {
  return (
    <div
      data-testid="dashboard-page"
      className="-m-6 flex h-[calc(100vh-3rem)] flex-col"
    >
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="text-[15px] font-semibold leading-tight">仪表盘</h1>
          <p className="text-[11px] text-[var(--fg-3)]">
            核心摘要 · 任务 · 搜索活动 · 实时事件
          </p>
        </div>
        <Link
          href="/search-lab"
          className="inline-flex h-7 items-center gap-1.5 rounded-[var(--radius)] bg-[var(--accent)] px-3 text-[12px] font-medium text-[var(--accent-fg)] hover:bg-[var(--accent-hi)]"
        >
          <Search size={13} /> 打开搜索实验室
        </Link>
      </header>

      <div className="scroll-y flex-1 space-y-4 p-4">
        <section className="grid grid-cols-1 gap-3 md:grid-cols-2 lg:grid-cols-5">
          <CoreCard />
          <ActiveJobsKpi />
          <Placeholder
            icon={Database}
            label="已索引块"
            tone="cyan"
            sub="ContextForge v0.8 expose 后接"
          />
          <Placeholder
            icon={Brain}
            label="记忆条目"
            tone="accent"
            sub="需 agent_id 上下文（仅详情页可推断）"
          />
          <Placeholder
            icon={Activity}
            label="平均召回率@10"
            tone="ok"
            sub="eval-runs 聚合留 v0.8"
          />
        </section>

        <section className="grid grid-cols-1 gap-3 lg:grid-cols-2">
          <RecentJobsCard />
          <RecentQueriesPlaceholder />
        </section>

        <section className="grid grid-cols-1 gap-3 lg:grid-cols-2">
          <TrendPlaceholder />
          <LiveEventsCard />
        </section>
      </div>
    </div>
  );
}

function CoreCard() {
  const { data, isLoading, isError } = useQuery({
    queryKey: ["core-health"],
    queryFn: getCoreHealth,
    refetchInterval: 15_000,
    retry: 1,
  });

  let dotClass = "bg-[var(--idle)]";
  let label = "加载中";
  let sub = "—";
  if (isLoading) {
    dotClass = "bg-[var(--idle)]";
    label = "加载中";
    sub = "正在拉取";
  } else if (isError) {
    dotClass = "bg-[var(--err)]";
    label = "错误";
    sub = "BFF 不可达";
  } else if (data) {
    if (data.status === "online") {
      dotClass = "bg-[var(--ok)] shadow-[0_0_0_3px_var(--ok-soft)]";
      label = "在线";
      sub = data.last_success ? new Date(data.last_success).toLocaleTimeString() : "—";
    } else if (data.status === "offline") {
      dotClass = "bg-[var(--err)]";
      label = "离线";
      sub = data.last_error || "未知";
    } else {
      dotClass = "bg-[var(--warn)]";
      label = "未知";
      sub = "—";
    }
  }

  return (
    <article className="flex flex-col gap-2 rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] p-3">
      <div className="flex items-center justify-between">
        <span className="text-[10px] font-semibold uppercase tracking-wider text-[var(--fg-4)]">
          核心
        </span>
        <span className={`relative inline-flex size-2 shrink-0 rounded-full ${dotClass}`}>
          {label === "在线" ? (
            <span className="absolute inset-0 rounded-full bg-[var(--ok)] opacity-40 motion-safe:animate-ping" />
          ) : null}
        </span>
      </div>
      <div className="text-[18px] font-semibold leading-none text-[var(--fg-1)]">
        {label}
      </div>
      <p className="mono text-[11px] text-[var(--fg-3)]" title={sub}>{sub}</p>
    </article>
  );
}

function ActiveJobsKpi() {
  const { data, isLoading, isError } = useQuery({
    queryKey: ["dashboard-jobs"],
    queryFn: () => listJobs(),
    refetchInterval: 30_000,
    retry: 1,
  });

  let value = "—";
  let sub = "加载中";
  if (isError) {
    sub = "BFF 不可达";
  } else if (!isLoading && data) {
    const active = data.filter((j) => j.status === "queued" || j.status === "running");
    const queued = active.filter((j) => j.status === "queued").length;
    const running = active.filter((j) => j.status === "running").length;
    value = String(active.length);
    sub = `${queued} 排队中 · ${running} 运行中`;
  }

  return (
    <article className="flex flex-col gap-2 rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] p-3">
      <div className="flex items-center justify-between">
        <span className="text-[10px] font-semibold uppercase tracking-wider text-[var(--fg-4)]">
          活跃任务
        </span>
        <Layers size={14} className="text-[var(--accent-hi)]" />
      </div>
      <div className="num text-[18px] font-semibold leading-none text-[var(--fg-1)]">
        {value}
      </div>
      <p className="text-[11px] text-[var(--fg-3)]">{sub}</p>
    </article>
  );
}

function Placeholder({
  icon: Icon,
  label,
  sub,
  tone,
}: {
  icon: typeof Activity;
  label: string;
  sub: string;
  tone: "accent" | "cyan" | "ok";
}) {
  const toneColor =
    tone === "ok"
      ? "text-[var(--ok)]"
      : tone === "cyan"
        ? "text-[var(--cyan)]"
        : "text-[var(--accent-hi)]";
  return (
    <article
      className="flex flex-col gap-2 rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] p-3"
      title={sub}
    >
      <div className="flex items-center justify-between">
        <span className="text-[10px] font-semibold uppercase tracking-wider text-[var(--fg-4)]">
          {label}
        </span>
        <Icon size={14} className={toneColor} />
      </div>
      <div className="num text-[18px] font-semibold leading-none text-[var(--fg-4)]">—</div>
      <p className="text-[11px] text-[var(--fg-3)] truncate">{sub}</p>
    </article>
  );
}

function statusLabel(status: string): string {
  if (status === "succeeded") return "已完成";
  if (status === "failed") return "已失败";
  if (status === "running") return "运行中";
  if (status === "queued") return "排队中";
  if (status === "cancelled") return "已取消";
  return status;
}

function statusClass(status: string): string {
  if (status === "succeeded") return "bg-[var(--ok-soft)] text-[var(--ok)]";
  if (status === "failed") return "bg-[var(--err-soft)] text-[var(--err)]";
  if (status === "running") return "bg-[var(--accent-soft)] text-[var(--accent-hi)]";
  if (status === "cancelled") return "bg-[var(--idle-soft)] text-[var(--fg-2)]";
  return "bg-[var(--idle-soft)] text-[var(--fg-2)]";
}

function deriveProgress(job: IndexJob): number {
  if (job.total_files === 0) return 0;
  return Math.round((job.processed_files / job.total_files) * 100);
}

function RecentJobsCard() {
  const { data, isLoading, isError } = useQuery({
    queryKey: ["dashboard-jobs"],
    queryFn: () => listJobs(),
    refetchInterval: 30_000,
    retry: 1,
  });

  const recent = (data ?? [])
    .slice()
    .sort((a, b) => {
      const ta = a.started_at ? new Date(a.started_at).getTime() : 0;
      const tb = b.started_at ? new Date(b.started_at).getTime() : 0;
      return tb - ta;
    })
    .slice(0, 5);

  return (
    <article className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
      <header className="flex items-center justify-between border-b border-[var(--line-1)] px-3 py-2.5">
        <div className="flex items-center gap-2">
          <Layers size={14} className="text-[var(--fg-3)]" />
          <h2 className="text-[12px] font-medium">最近索引任务</h2>
        </div>
        <Link
          href="/jobs"
          className="text-[11px] text-[var(--accent)] hover:text-[var(--accent-hi)]"
        >
          查看全部 →
        </Link>
      </header>
      {isLoading ? (
        <p className="px-3 py-3 text-[11.5px] text-[var(--fg-3)]">加载中...</p>
      ) : isError ? (
        <p className="px-3 py-3 text-[11.5px] text-[var(--err)]">加载失败</p>
      ) : recent.length === 0 ? (
        <p className="px-3 py-3 text-[11.5px] text-[var(--fg-3)]">暂无任务</p>
      ) : (
        <ul className="divide-y divide-[var(--line-1)]">
          {recent.map((j) => (
            <li
              key={j.job_id}
              className="flex items-center gap-3 px-3 py-2 text-[11.5px]"
            >
              <span className="mono text-[var(--fg-1)]">{j.job_id}</span>
              <span className="mono text-[var(--fg-3)]">{j.workspace_id}</span>
              <span
                className={`ml-auto rounded-[var(--radius-sm)] px-1.5 py-0.5 text-[10px] font-medium ${statusClass(j.status)}`}
              >
                {statusLabel(j.status)}
              </span>
              <span className="num w-10 text-right text-[var(--fg-4)]">
                {deriveProgress(j)}%
              </span>
            </li>
          ))}
        </ul>
      )}
    </article>
  );
}

function RecentQueriesPlaceholder() {
  return (
    <article className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
      <header className="flex items-center justify-between border-b border-[var(--line-1)] px-3 py-2.5">
        <div className="flex items-center gap-2">
          <Search size={14} className="text-[var(--fg-3)]" />
          <h2 className="text-[12px] font-medium">最近搜索查询</h2>
        </div>
        <Link
          href="/search-lab"
          className="text-[11px] text-[var(--accent)] hover:text-[var(--accent-hi)]"
        >
          打开实验室 →
        </Link>
      </header>
      <div className="flex h-[160px] flex-col items-center justify-center gap-1 px-3 text-center">
        <p className="text-[11.5px] text-[var(--fg-3)]">暂无数据</p>
        <p className="text-[10.5px] text-[var(--fg-4)]">
          ContextForge 当前不暴露 query history 列表
        </p>
      </div>
    </article>
  );
}

function TrendPlaceholder() {
  return (
    <article className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] p-3">
      <header className="mb-2 flex items-center justify-between">
        <div>
          <h2 className="text-[12px] font-medium">核心召回趋势</h2>
          <p className="text-[11px] text-[var(--fg-3)]">eval-runs 聚合留 v0.8</p>
        </div>
        <span className="num text-[14px] font-semibold text-[var(--fg-4)]">—</span>
      </header>
      <div className="flex h-16 items-center justify-center">
        <p className="text-[11px] text-[var(--fg-4)]">趋势数据待 ContextForge v0.8 expose</p>
      </div>
    </article>
  );
}

function sevLabel(sev: string): string {
  if (sev === "error") return "错误";
  if (sev === "warn") return "警告";
  return "信息";
}

const MAX_LIVE_EVENTS = 5;

function LiveEventsCard() {
  const [events, setEvents] = useState<ObservabilityEvent[]>([]);
  const [connected, setConnected] = useState(false);

  useEffect(() => {
    let active = true;
    const unsub = subscribeSSE(
      (ev) => {
        if (!active) return;
        setConnected(true);
        setEvents((prev) => [ev, ...prev].slice(0, MAX_LIVE_EVENTS));
      },
      () => {
        if (active) setConnected(false);
      }
    );
    return () => {
      active = false;
      unsub();
    };
  }, []);

  return (
    <article className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
      <header className="flex items-center justify-between border-b border-[var(--line-1)] px-3 py-2.5">
        <div className="flex items-center gap-2">
          <Activity size={14} className="text-[var(--fg-3)]" />
          <h2 className="text-[12px] font-medium">实时事件</h2>
        </div>
        <span
          className={`mono text-[10.5px] ${connected ? "text-[var(--ok)]" : "text-[var(--fg-4)]"}`}
        >
          SSE · {connected ? "已连接" : "等待中"}
        </span>
      </header>
      {events.length === 0 ? (
        <div className="flex h-[160px] items-center justify-center">
          <p className="text-[11.5px] text-[var(--fg-3)]">
            {connected ? "等待事件..." : "未连接 SSE"}
          </p>
        </div>
      ) : (
        <ul className="divide-y divide-[var(--line-1)]">
          {events.map((ev) => (
            <li
              key={ev.event_id}
              className="flex items-start gap-2 px-3 py-1.5 text-[11.5px]"
            >
              <span
                className={`mono shrink-0 rounded-[var(--radius-sm)] px-1.5 text-[10px] font-medium ${
                  ev.severity === "error"
                    ? "bg-[var(--err-soft)] text-[var(--err)]"
                    : ev.severity === "warn"
                      ? "bg-[var(--warn-soft)] text-[var(--warn)]"
                      : "bg-[var(--bg-2)] text-[var(--fg-3)]"
                }`}
              >
                {sevLabel(ev.severity)}
              </span>
              <span className="mono w-14 shrink-0 text-[var(--fg-4)]">{ev.source}</span>
              <span className="mono flex-1 truncate text-[var(--fg-2)]">{ev.message}</span>
            </li>
          ))}
        </ul>
      )}
    </article>
  );
}
