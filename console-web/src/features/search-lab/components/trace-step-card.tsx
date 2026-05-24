// task-4.2 §5.3 <TraceStepCard>：单步 expand/collapse。v1.0 step 是 string。
"use client";

import { useState } from "react";

export interface TraceStepCardProps {
  step: string;
  index: number;
}

export function TraceStepCard({ step, index }: TraceStepCardProps) {
  const [open, setOpen] = useState(false);
  const head = step.length > 80 ? step.slice(0, 80) + "…" : step;
  return (
    <div className="rounded-[var(--radius-sm)] border border-[var(--line-1)] bg-[var(--bg-2)] p-2 transition-colors hover:border-[var(--line-2)]" data-testid="trace-step-card">
      <button
        type="button"
        onClick={() => setOpen((v) => !v)}
        className="flex w-full items-baseline gap-2 text-left text-[11px]"
      >
        <span className="w-6 shrink-0 text-[var(--fg-4)]">{index + 1}.</span>
        <span className="mono flex-1 text-[var(--fg-1)]">{open ? step : head}</span>
        <span className="text-[var(--fg-4)]">{open ? "▼" : "▶"}</span>
      </button>
    </div>
  );
}
