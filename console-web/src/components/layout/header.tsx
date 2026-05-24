"use client";

import { Search, Bell } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Breadcrumb } from "./breadcrumb";
import { HealthDot } from "./health-dot";
import { ThemeToggle } from "./theme-toggle";

export function Header() {
  return (
    <header
      data-testid="header"
      className="flex h-12 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-0)] px-3.5"
    >
      <Breadcrumb />

      <div className="flex items-center gap-2.5">
        <CmdKTrigger />
        <SsePill />
        <ThemeToggle />
        <Button variant="ghost" size="icon" aria-label="Notifications">
          <Bell size={14} />
        </Button>
      </div>
    </header>
  );
}

/** ⌘K trigger — PR 2 stub button；CmdK dialog 完整实现留下游 PR */
function CmdKTrigger() {
  return (
    <button
      type="button"
      aria-label="Open command palette"
      title="Open command palette (⌘K)"
      onClick={() => {
        /* CmdK PR */
      }}
      className="flex h-7 w-64 items-center gap-2 rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-1)] px-2 text-[12px] text-[var(--fg-3)] transition-colors hover:border-[var(--line-2)] hover:text-[var(--fg-2)]"
    >
      <Search size={13} className="shrink-0" />
      <span className="flex-1 text-left">Search anything…</span>
      <kbd className="mono rounded-[var(--radius-sm)] border border-[var(--line-1)] bg-[var(--bg-2)] px-1.5 py-px text-[10px] text-[var(--fg-4)]">
        ⌘K
      </kbd>
    </button>
  );
}

/** SSE 心跳 pill — PR 2 mock；PR 7 接真 SSE EventSource */
function SsePill() {
  return (
    <div
      role="status"
      aria-label="SSE connection"
      title="SSE heartbeat"
      className="flex h-7 items-center gap-1.5 rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-1)] px-2 text-[11px] text-[var(--fg-3)]"
    >
      <HealthDot tone="ok" pulse />
      <span className="mono">SSE · idle</span>
    </div>
  );
}
