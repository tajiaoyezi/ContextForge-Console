"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { ChevronDown } from "lucide-react";

import { cn } from "@/lib/utils";
import {
  getCoreHealth,
  getDetailedCoreHealth,
  type ComponentHealth,
} from "@/lib/api/core-health";
import { NAV_ITEMS } from "./nav";
import { HealthDot } from "./health-dot";

export function Sidebar() {
  const pathname = usePathname();
  return (
    <aside
      data-testid="sidebar"
      className="flex h-full w-60 shrink-0 flex-col border-r border-[var(--line-1)] bg-[var(--bg-1)]"
    >
      {/* Brand block */}
      <div className="flex h-12 items-center gap-2.5 border-b border-[var(--line-1)] px-3.5">
        <BrandMark />
        <div className="min-w-0 truncate text-[13px] font-semibold leading-tight tracking-[-0.01em]">
          ContextForge
          <br />
          <span className="text-[10.5px] font-medium text-[var(--fg-3)]">
            控制台 · v1.0
          </span>
        </div>
      </div>

      {/* Nav */}
      <nav className="scroll-y flex flex-1 flex-col gap-px px-1.5 py-2">
        <div className="px-2 pb-1 pt-3 text-[10px] font-semibold uppercase tracking-wider text-[var(--fg-4)]">
          导航
        </div>
        {NAV_ITEMS.map((item) => {
          const active =
            item.href === "/"
              ? pathname === "/"
              : pathname === item.href || pathname.startsWith(item.href + "/");
          const Icon = item.icon;
          return (
            <Link
              key={item.href}
              href={item.href}
              aria-label={item.label}
              aria-current={active ? "page" : undefined}
              className={cn(
                "group flex items-center gap-2.5 rounded-[var(--radius)] px-2 py-1.5 text-[13px] transition-colors",
                active
                  ? "bg-[var(--bg-2)] text-[var(--fg-1)]"
                  : "text-[var(--fg-2)] hover:bg-[var(--bg-2)] hover:text-[var(--fg-1)]"
              )}
            >
              <Icon
                size={16}
                className={cn(
                  "shrink-0",
                  active ? "text-[var(--accent-hi)]" : "text-[var(--fg-3)]"
                )}
              />
              <span className="flex-1 truncate">{item.label}</span>
              {item.badge ? (
                <span className="num rounded-full bg-[var(--bg-3)] px-1.5 text-[10px] text-[var(--fg-2)]">
                  {item.badge}
                </span>
              ) : (
                <kbd className="mono rounded-[var(--radius-sm)] border border-[var(--line-1)] bg-[var(--bg-2)] px-1.5 text-[10px] text-[var(--fg-4)]">
                  {item.kbd}
                </kbd>
              )}
            </Link>
          );
        })}
      </nav>

      {/* Foot — Core health + user row */}
      <div className="flex flex-col gap-2 border-t border-[var(--line-1)] p-2.5">
        <CoreHealthCard />
        <UserRow />
      </div>
    </aside>
  );
}

function BrandMark() {
  return (
    <div
      aria-hidden
      className="relative size-[22px] shrink-0 rounded-[5px]"
      style={{
        background: "linear-gradient(135deg, var(--accent) 0%, var(--cyan) 100%)",
      }}
    >
      <div
        className="absolute inset-1 rounded-[2px] bg-[var(--bg-1)]"
        style={{
          clipPath:
            "polygon(0 0, 100% 0, 100% 30%, 40% 30%, 40% 60%, 80% 60%, 80% 80%, 40% 80%, 40% 100%, 0 100%)",
        }}
      />
    </div>
  );
}

/** Core health card — 真接 BFF /api/v1/health/core（reskin 后接真数据）。
 * PR 2 用 <div> 而非 <Link>/<button>：避免被 sidebar.test (TEST-1.5.5 锁定 8 link) 误算入；
 * useRouter 也会因为 test 里 `vi.mock("next/navigation")` 完全替换模块而 undefined。
 * 接 BFF 后 sidebar.test 必须用 QueryProvider 包裹 render。
 *
 * PR-C (v0.8 2026-05-27): 加 "Detail" toggle button — expand 后真接
 * /api/v1/health/core/detailed 显 5 链路 ComponentHealth (db/index/embed/retriever/eval)。
 * Toggle 用 <button> 不破 TEST-1.5.5 "exactly 8 link" 契约；按 ADR-020 detailed poll 30s。
 */
function CoreHealthCard() {
  const [expanded, setExpanded] = useState(false);
  const { data, isLoading, isError } = useQuery({
    queryKey: ["core-health"],
    queryFn: getCoreHealth,
    refetchInterval: 15_000,
    retry: 1,
  });

  let tone: "ok" | "warn" | "err" | "idle" = "idle";
  let label = "加载中…";
  let sub = "—";
  if (isLoading) {
    tone = "idle";
    label = "核心 · 加载中";
    sub = "正在拉取健康状态";
  } else if (isError) {
    tone = "err";
    label = "核心 · 错误";
    sub = "BFF 不可达";
  } else if (data) {
    if (data.status === "online") {
      tone = "ok";
      label = "核心 · 在线";
      sub = data.last_success ? new Date(data.last_success).toLocaleTimeString() : "—";
    } else if (data.status === "offline") {
      tone = "err";
      label = "核心 · 离线";
      sub = data.last_error || "未知错误";
    } else {
      tone = "warn";
      label = "核心 · 未知";
      sub = "—";
    }
  }

  return (
    <div
      role="status"
      aria-label="核心服务连接状态"
      className="flex flex-col gap-1.5 rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-2)] p-2"
    >
      <div className="flex items-center gap-2.5">
        <HealthDot tone={tone} pulse={tone === "ok"} />
        <div className="flex min-w-0 flex-1 flex-col leading-tight">
          <span className="text-[12px] font-medium">{label}</span>
          <span className="mono truncate text-[11px] text-[var(--fg-3)]" title={sub}>
            {sub}
          </span>
        </div>
        <button
          type="button"
          onClick={() => setExpanded((v) => !v)}
          aria-expanded={expanded}
          aria-controls="core-health-detail"
          aria-label={expanded ? "收起核心 5 链路详情" : "展开核心 5 链路详情"}
          className="grid size-5 shrink-0 place-items-center rounded-[var(--radius-sm)] text-[var(--fg-3)] hover:bg-[var(--bg-3)] hover:text-[var(--fg-1)]"
        >
          <ChevronDown
            size={14}
            className={cn("transition-transform", expanded && "rotate-180")}
          />
        </button>
      </div>
      {expanded ? (
        <div id="core-health-detail" className="border-t border-[var(--line-1)] pt-1.5">
          <CoreHealthDetail />
        </div>
      ) : null}
    </div>
  );
}

const COMPONENT_LABELS: Record<string, string> = {
  db: "数据库",
  index: "索引",
  embed: "向量化",
  retriever: "检索",
  eval: "评测",
};

const COMPONENT_ORDER = ["db", "index", "embed", "retriever", "eval"] as const;

function CoreHealthDetail() {
  const { data, isLoading, isError } = useQuery({
    queryKey: ["core-health-detailed"],
    queryFn: getDetailedCoreHealth,
    refetchInterval: 30_000,
    retry: 1,
  });

  if (isLoading) {
    return (
      <p className="text-[11px] text-[var(--fg-3)]">加载 5 链路细分…</p>
    );
  }
  if (isError) {
    return (
      <p className="text-[11px] text-[var(--err)]">细分查询失败 · BFF 不可达</p>
    );
  }
  const components = data?.components ?? {};
  const totalMs = data?.total_latency_ms;
  return (
    <ul className="flex flex-col gap-0.5" aria-label="核心 5 链路">
      {COMPONENT_ORDER.map((key) => (
        <ComponentRow key={key} keyName={key} comp={components[key]} />
      ))}
      {typeof totalMs === "number" ? (
        <li className="mono pt-0.5 text-right text-[10px] text-[var(--fg-4)]">
          总延迟 {totalMs}ms
        </li>
      ) : null}
    </ul>
  );
}

function componentTone(status: string | undefined): "ok" | "warn" | "err" | "idle" {
  if (status === "healthy") return "ok";
  if (status === "degraded") return "warn";
  if (status === "unreachable") return "err";
  return "idle";
}

function ComponentRow({
  keyName,
  comp,
}: {
  keyName: string;
  comp?: ComponentHealth;
}) {
  const tone = componentTone(comp?.status);
  const label = COMPONENT_LABELS[keyName] ?? keyName;
  const latency = comp?.latency_ms;
  const right = comp
    ? typeof latency === "number"
      ? `${latency}ms`
      : "—"
    : "未上报";
  return (
    <li className="flex items-center gap-1.5 text-[11px]">
      <HealthDot tone={tone} pulse={false} />
      <span className="flex-1 truncate text-[var(--fg-2)]" title={comp?.error_reason ?? ""}>
        {label}
      </span>
      <span
        className={cn(
          "mono",
          tone === "err" ? "text-[var(--err)]" : "text-[var(--fg-4)]"
        )}
      >
        {right}
      </span>
    </li>
  );
}

function UserRow() {
  return (
    <div className="flex items-center gap-2.5 px-1 py-1">
      <div className="grid size-[22px] shrink-0 place-items-center rounded-full bg-[var(--accent-soft)] text-[11px] font-semibold text-[var(--accent-hi)]">
        L
      </div>
      <div className="flex min-w-0 flex-col leading-tight">
        <span className="text-[12px] font-medium">本地用户</span>
        <span className="text-[11px] text-[var(--fg-4)]">令牌 · 3 天前</span>
      </div>
    </div>
  );
}
