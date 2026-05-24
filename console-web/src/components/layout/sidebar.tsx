"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useQuery } from "@tanstack/react-query";

import { cn } from "@/lib/utils";
import { getCoreHealth } from "@/lib/api/core-health";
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

/** 22x22 渐变方块 + 内嵌简化 CF logo（clip-path 形）— 设计稿 brand-mark 复刻 */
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
 */
function CoreHealthCard() {
  const { data, isLoading, isError } = useQuery({
    queryKey: ["core-health"],
    queryFn: getCoreHealth,
    refetchInterval: 15_000,
    retry: 1,
  });

  // 4 状态：loading / online / offline-or-unknown / error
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
      className="flex items-center gap-2.5 rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-2)] p-2"
    >
      <HealthDot tone={tone} pulse={tone === "ok"} />
      <div className="flex min-w-0 flex-col leading-tight">
        <span className="text-[12px] font-medium">{label}</span>
        <span className="mono truncate text-[11px] text-[var(--fg-3)]" title={sub}>
          {sub}
        </span>
      </div>
    </div>
  );
}

/** User row — v1.0 单用户本地 token，无登录概念，静态显示 */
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
