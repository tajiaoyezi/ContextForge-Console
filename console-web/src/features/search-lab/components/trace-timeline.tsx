// task-4.2 §5.3 <TraceTimeline>：title + extra badges + step list (R6: > 50 时分页)。
//
// AC1 / R7：steps 空时显 "Core 未提供" graceful degrade（不静默零值）。
"use client";

import { useState } from "react";
import { TraceStepCard } from "./trace-step-card";

export interface TraceTimelineProps {
  title: string;
  steps: string[];
  extra?: Record<string, number>;
}

const INITIAL_VISIBLE = 50;

export function TraceTimeline({ title, steps, extra }: TraceTimelineProps) {
  const [showAll, setShowAll] = useState(false);
  const visible = showAll ? steps : steps.slice(0, INITIAL_VISIBLE);
  return (
    <section className="space-y-2 rounded-lg border border-gray-200 bg-gray-50 p-3" data-testid="trace-timeline">
      <header className="flex items-center justify-between">
        <h3 className="text-sm font-medium text-gray-900">{title}</h3>
        {extra ? (
          <div className="flex gap-2 text-xs">
            {Object.entries(extra).map(([k, v]) => (
              <span key={k} className="rounded bg-gray-200 px-2 py-0.5 font-mono text-gray-700">
                {k}: {v}
              </span>
            ))}
          </div>
        ) : null}
      </header>
      {steps.length === 0 ? (
        <p className="text-xs italic text-gray-500" data-testid="trace-timeline-empty">
          Core 未提供（无数据）
        </p>
      ) : (
        <ol className="space-y-1">
          {visible.map((s, i) => (
            <li key={i}>
              <TraceStepCard step={s} index={i} />
            </li>
          ))}
        </ol>
      )}
      {steps.length > INITIAL_VISIBLE && !showAll ? (
        <button
          type="button"
          onClick={() => setShowAll(true)}
          className="text-xs text-blue-600 underline"
        >
          显示更多（{steps.length - INITIAL_VISIBLE} 条）
        </button>
      ) : null}
    </section>
  );
}
