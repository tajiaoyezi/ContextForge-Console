"use client";

import { useEffect, useRef, useState } from "react";
import { Search, Bell } from "lucide-react";

import { Button } from "@/components/ui/button";
import { subscribeSSE, type ObservabilityEvent } from "@/lib/api/sse";
import { Breadcrumb } from "./breadcrumb";
import { CommandPalette, useCmdKShortcut } from "./command-palette";
import { HealthDot } from "./health-dot";
import { ThemeToggle } from "./theme-toggle";

export function Header() {
  const [cmdkOpen, setCmdkOpen] = useState(false);
  useCmdKShortcut(setCmdkOpen);

  return (
    <>
      <header
        data-testid="header"
        className="flex h-12 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-0)] px-3.5"
      >
        <Breadcrumb />

        <div className="flex items-center gap-2.5">
          <CmdKTrigger onOpen={() => setCmdkOpen(true)} />
          <SsePill />
          <ThemeToggle />
          <Button variant="ghost" size="icon" aria-label="通知">
            <Bell size={14} />
          </Button>
        </div>
      </header>
      <CommandPalette open={cmdkOpen} onOpenChange={setCmdkOpen} />
    </>
  );
}

/** ⌘K trigger button —— 点击打开 CommandPalette；⌘K 键盘亦触发（useCmdKShortcut）。 */
function CmdKTrigger({ onOpen }: { onOpen: () => void }) {
  return (
    <button
      type="button"
      aria-label="打开命令面板"
      title="打开命令面板 (⌘K)"
      onClick={onOpen}
      className="flex h-7 w-64 items-center gap-2 rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-1)] px-2 text-[12px] text-[var(--fg-3)] transition-colors hover:border-[var(--line-2)] hover:text-[var(--fg-2)]"
    >
      <Search size={13} className="shrink-0" />
      <span className="flex-1 text-left">搜索任意内容…</span>
      <kbd className="mono rounded-[var(--radius-sm)] border border-[var(--line-1)] bg-[var(--bg-2)] px-1.5 py-px text-[10px] text-[var(--fg-4)]">
        ⌘K
      </kbd>
    </button>
  );
}

/** SSE 心跳 pill — 接 BFF /api/v1/events 真 EventSource（reskin 2026-05-24）。
 * 4 状态：idle (未连接) / connecting / open (含事件计数 + 最后事件时间) / error。
 * subscribeSSE 自身已带 exp backoff 重连，本组件只显示当前 state。 */
function SsePill() {
  type State = "idle" | "connecting" | "open" | "error";
  const [state, setState] = useState<State>("idle");
  const [count, setCount] = useState(0);
  const lastEventRef = useRef<ObservabilityEvent | null>(null);

  useEffect(() => {
    setState("connecting");
    const unsub = subscribeSSE(
      (evt) => {
        setState("open");
        setCount((n) => n + 1);
        lastEventRef.current = evt;
      },
      () => {
        setState("error");
      }
    );
    return unsub;
  }, []);

  const tone =
    state === "open" ? "ok" : state === "error" ? "err" : state === "connecting" ? "warn" : "idle";
  const label =
    state === "open"
      ? `SSE · ${count}`
      : state === "connecting"
        ? "SSE · 连接中"
        : state === "error"
          ? "SSE · 错误"
          : "SSE · 空闲";
  const title = lastEventRef.current
    ? `最后事件 ${lastEventRef.current.event_type} · ${new Date(
        lastEventRef.current.timestamp
      ).toLocaleTimeString()}`
    : "SSE 心跳";

  return (
    <div
      role="status"
      aria-label="SSE 连接"
      title={title}
      className="flex h-7 items-center gap-1.5 rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-1)] px-2 text-[11px] text-[var(--fg-3)]"
    >
      <HealthDot tone={tone} pulse={state === "open"} />
      <span className="mono">{label}</span>
    </div>
  );
}
