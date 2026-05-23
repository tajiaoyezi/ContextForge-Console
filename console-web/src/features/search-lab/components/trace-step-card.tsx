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
    <div className="rounded border border-gray-200 bg-white p-2" data-testid="trace-step-card">
      <button
        type="button"
        onClick={() => setOpen((v) => !v)}
        className="flex w-full items-baseline gap-2 text-left text-xs"
      >
        <span className="w-6 shrink-0 text-gray-400">{index + 1}.</span>
        <span className="flex-1 font-mono text-gray-800">{open ? step : head}</span>
        <span className="text-gray-400">{open ? "▼" : "▶"}</span>
      </button>
    </div>
  );
}
