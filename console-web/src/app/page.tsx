// v1.0 redesign (PR #74): Dashboard 从空 stub 升到设计稿 PageDashboard 完整布局
//   - 4 KPI cards (Core / Active jobs / Indexed chunks / Avg recall)
//   - Recent index jobs + Recent search queries 双 list
//   - Core recall trend mock sparkline + Live events stream
// Mock 数据是静态 — 真接 BFF (SSE / getAggregated 等) 留下游 PR。
// 保 data-testid="dashboard-page" + textContent 含 "Dashboard" 保 TEST-1.5.1 契约。
import { Activity, Boxes, Brain, Database, FolderTree, Layers, Search } from "lucide-react";
import Link from "next/link";

export default function DashboardPage() {
  return (
    <div
      data-testid="dashboard-page"
      className="-m-6 flex h-[calc(100vh-3rem)] flex-col"
    >
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="text-[15px] font-semibold leading-tight">Dashboard</h1>
          <p className="text-[11px] text-[var(--fg-3)]">
            Core summary · jobs · search activity · live events
          </p>
        </div>
        <Link
          href="/search-lab"
          className="inline-flex h-7 items-center gap-1.5 rounded-[var(--radius)] bg-[var(--accent)] px-3 text-[12px] font-medium text-[var(--accent-fg)] hover:bg-[var(--accent-hi)]"
        >
          <Search size={13} /> Open Search Lab
        </Link>
      </header>

      <div className="scroll-y flex-1 space-y-4 p-4">
        {/* Core health + 4 KPI cards */}
        <section className="grid grid-cols-1 gap-3 md:grid-cols-2 lg:grid-cols-5">
          <CoreCard />
          <KpiCard
            icon={Layers}
            label="Active jobs"
            value="4"
            sub="2 queued · 2 running"
            tone="accent"
          />
          <KpiCard
            icon={Database}
            label="Indexed chunks"
            value="65,613"
            sub="+1,204 today"
            tone="cyan"
          />
          <KpiCard
            icon={Brain}
            label="Memory items"
            value="312"
            sub="3 pinned"
            tone="accent"
          />
          <KpiCard
            icon={Activity}
            label="Avg recall@10"
            value="0.86"
            sub="last 5 evals"
            tone="ok"
          />
        </section>

        {/* Recent panels */}
        <section className="grid grid-cols-1 gap-3 lg:grid-cols-2">
          <RecentJobsCard />
          <RecentQueriesCard />
        </section>

        {/* Trend + Live events */}
        <section className="grid grid-cols-1 gap-3 lg:grid-cols-2">
          <TrendCard />
          <LiveEventsCard />
        </section>
      </div>
    </div>
  );
}

function CoreCard() {
  return (
    <article className="flex flex-col gap-2 rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] p-3">
      <div className="flex items-center justify-between">
        <span className="text-[10px] font-semibold uppercase tracking-wider text-[var(--fg-4)]">
          Core
        </span>
        <span className="relative inline-flex size-2 shrink-0 rounded-full bg-[var(--ok)] shadow-[0_0_0_3px_var(--ok-soft)]">
          <span className="absolute inset-0 rounded-full bg-[var(--ok)] opacity-40 motion-safe:animate-ping" />
        </span>
      </div>
      <div className="text-[18px] font-semibold leading-none text-[var(--fg-1)]">
        Online
      </div>
      <p className="mono text-[11px] text-[var(--fg-3)]">mock (in-process)</p>
    </article>
  );
}

function KpiCard({
  icon: Icon,
  label,
  value,
  sub,
  tone,
}: {
  icon: typeof Activity;
  label: string;
  value: string;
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
    <article className="flex flex-col gap-2 rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] p-3">
      <div className="flex items-center justify-between">
        <span className="text-[10px] font-semibold uppercase tracking-wider text-[var(--fg-4)]">
          {label}
        </span>
        <Icon size={14} className={toneColor} />
      </div>
      <div className="num text-[18px] font-semibold leading-none text-[var(--fg-1)]">
        {value}
      </div>
      <p className="text-[11px] text-[var(--fg-3)]">{sub}</p>
    </article>
  );
}

const MOCK_JOBS = [
  { id: "job_8a3d2c", workspace: "core-rag", status: "running", progress: 73 },
  { id: "job_72ff10", workspace: "console-web", status: "succeeded", progress: 100 },
  { id: "job_5e8a91", workspace: "playground", status: "queued", progress: 0 },
  { id: "job_3a1c08", workspace: "core-rag", status: "failed", progress: 42 },
  { id: "job_0b7df2", workspace: "console-api", status: "succeeded", progress: 100 },
];

function RecentJobsCard() {
  return (
    <article className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
      <header className="flex items-center justify-between border-b border-[var(--line-1)] px-3 py-2.5">
        <div className="flex items-center gap-2">
          <Layers size={14} className="text-[var(--fg-3)]" />
          <h2 className="text-[12px] font-medium">Recent index jobs</h2>
        </div>
        <Link
          href="/jobs"
          className="text-[11px] text-[var(--accent)] hover:text-[var(--accent-hi)]"
        >
          View all →
        </Link>
      </header>
      <ul className="divide-y divide-[var(--line-1)]">
        {MOCK_JOBS.map((j) => (
          <li key={j.id} className="flex items-center gap-3 px-3 py-2 text-[11.5px]">
            <span className="mono text-[var(--fg-1)]">{j.id}</span>
            <span className="mono text-[var(--fg-3)]">{j.workspace}</span>
            <span
              className={`ml-auto rounded-[var(--radius-sm)] px-1.5 py-0.5 text-[10px] font-medium ${statusClass(j.status)}`}
            >
              {j.status}
            </span>
            <span className="num text-[var(--fg-4)] w-10 text-right">{j.progress}%</span>
          </li>
        ))}
      </ul>
    </article>
  );
}

function statusClass(status: string): string {
  if (status === "succeeded")
    return "bg-[var(--ok-soft)] text-[var(--ok)]";
  if (status === "failed") return "bg-[var(--err-soft)] text-[var(--err)]";
  if (status === "running")
    return "bg-[var(--accent-soft)] text-[var(--accent-hi)]";
  return "bg-[var(--idle-soft)] text-[var(--fg-2)]";
}

const MOCK_QUERIES = [
  "how does the rerank scope filter handle empty agent_scope arrays",
  "为什么 docs/auth/sso.md 召不回 top-5",
  "tracing connection pool leak under 4k concurrent SSE clients",
  "memory deprecation policy for v1.0 single-user mode",
  "where is the schema_version field defined for EvalRun",
];

function RecentQueriesCard() {
  return (
    <article className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
      <header className="flex items-center justify-between border-b border-[var(--line-1)] px-3 py-2.5">
        <div className="flex items-center gap-2">
          <Search size={14} className="text-[var(--fg-3)]" />
          <h2 className="text-[12px] font-medium">Recent search queries</h2>
        </div>
        <Link
          href="/search-lab"
          className="text-[11px] text-[var(--accent)] hover:text-[var(--accent-hi)]"
        >
          Open Lab →
        </Link>
      </header>
      <ul className="divide-y divide-[var(--line-1)]">
        {MOCK_QUERIES.map((q, i) => (
          <li key={i} className="px-3 py-2 text-[11.5px]">
            <span className="mono truncate text-[var(--fg-2)]">{q}</span>
          </li>
        ))}
      </ul>
    </article>
  );
}

function TrendCard() {
  // mock sparkline polyline
  const points = [0.78, 0.81, 0.79, 0.84, 0.83, 0.86, 0.85, 0.87, 0.86];
  const max = 0.9;
  const min = 0.7;
  const path = points
    .map((p, i) => {
      const x = (i / (points.length - 1)) * 100;
      const y = 100 - ((p - min) / (max - min)) * 100;
      return `${i === 0 ? "M" : "L"} ${x} ${y}`;
    })
    .join(" ");
  return (
    <article className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] p-3">
      <header className="mb-2 flex items-center justify-between">
        <div>
          <h2 className="text-[12px] font-medium">Core recall trend</h2>
          <p className="text-[11px] text-[var(--fg-3)]">last 9 evals · recall@10</p>
        </div>
        <span className="num text-[14px] font-semibold text-[var(--ok)]">0.86</span>
      </header>
      <svg
        viewBox="0 0 100 100"
        preserveAspectRatio="none"
        className="h-16 w-full"
        aria-hidden
      >
        <path d={path} fill="none" stroke="var(--accent)" strokeWidth="1.5" />
      </svg>
    </article>
  );
}

const MOCK_EVENTS = [
  { sev: "info", source: "jobs", msg: "job_8a3d2c · embed stage 73%" },
  { sev: "warn", source: "search", msg: "BFF overhead 287ms (threshold 300ms)" },
  { sev: "error", source: "memory", msg: "deprecate failed: memory_id not found" },
  { sev: "info", source: "agent", msg: "trace_e1f0 · retrieval candidates=24" },
  { sev: "info", source: "eval", msg: "eval-run_a8f3 succeeded · recall@10 0.86" },
];

function LiveEventsCard() {
  return (
    <article className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
      <header className="flex items-center justify-between border-b border-[var(--line-1)] px-3 py-2.5">
        <div className="flex items-center gap-2">
          <Activity size={14} className="text-[var(--fg-3)]" />
          <h2 className="text-[12px] font-medium">Live events</h2>
        </div>
        <span className="mono text-[10.5px] text-[var(--fg-4)]">SSE · mock</span>
      </header>
      <ul className="divide-y divide-[var(--line-1)]">
        {MOCK_EVENTS.map((ev, i) => (
          <li key={i} className="flex items-start gap-2 px-3 py-1.5 text-[11.5px]">
            <span
              className={`mono shrink-0 rounded-[var(--radius-sm)] px-1.5 text-[10px] font-medium ${
                ev.sev === "error"
                  ? "bg-[var(--err-soft)] text-[var(--err)]"
                  : ev.sev === "warn"
                  ? "bg-[var(--warn-soft)] text-[var(--warn)]"
                  : "bg-[var(--bg-2)] text-[var(--fg-3)]"
              }`}
            >
              {ev.sev}
            </span>
            <span className="mono w-14 shrink-0 text-[var(--fg-4)]">{ev.source}</span>
            <span className="mono flex-1 truncate text-[var(--fg-2)]">{ev.msg}</span>
          </li>
        ))}
      </ul>
    </article>
  );
}
