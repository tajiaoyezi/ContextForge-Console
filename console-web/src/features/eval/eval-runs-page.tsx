// task-6.1 §5.3 EvalRunsPage：列表 + 触发表单。
// v1.0 redesign (PR #72): PageHead + 主体 grid (TriggerForm + 最近 5 runs list) + design tokens
"use client";

import { useState } from "react";
import Link from "next/link";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { GitCompare } from "lucide-react";

import {
  listRecentEvalRuns,
  triggerEvalRun,
  type EvalRun,
  type EvalRunCreate,
} from "@/lib/api/eval";
import { Badge, type BadgeProps } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { TriggerEvalForm } from "./components/trigger-eval-form";

const STATUS_TONE: Record<EvalRun["status"], BadgeProps["tone"]> = {
  succeeded: "ok",
  running: "accent",
  failed: "err",
  cancelled: "idle",
};

export default function EvalRunsPage() {
  const qc = useQueryClient();
  const [selectedIDs, setSelectedIDs] = useState<string[]>([]);

  const list = useQuery({
    queryKey: ["eval-runs", "recent"],
    queryFn: () => listRecentEvalRuns(undefined, 5),
  });

  const trigger = useMutation<EvalRun, Error, EvalRunCreate>({
    mutationFn: triggerEvalRun,
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: ["eval-runs", "recent"] }),
  });

  const toggleSelect = (id: string) => {
    setSelectedIDs((prev) =>
      prev.includes(id)
        ? prev.filter((p) => p !== id)
        : prev.length < 5
        ? [...prev, id]
        : prev
    );
  };

  return (
    <div
      data-testid="eval-runs-page"
      className="-m-6 flex h-[calc(100vh-3rem)] flex-col"
    >
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="text-[15px] font-semibold leading-tight">Eval Reports</h1>
          <p className="text-[11px] text-[var(--fg-3)]">
            触发 eval run + 默认对比最近 5 次 + 用例级 diff + 失败 query
          </p>
        </div>
        {selectedIDs.length >= 2 ? (
          <Button variant="primary" size="sm" asChild data-testid="compare-selected">
            <Link
              href={`/eval-reports/compare?run_ids=${selectedIDs
                .map(encodeURIComponent)
                .join(",")}`}
            >
              <GitCompare size={13} /> Compare {selectedIDs.length}
            </Link>
          </Button>
        ) : (
          <span className="text-[11px] text-[var(--fg-4)]">
            勾选 ≥ 2 启用 Compare
          </span>
        )}
      </header>

      <div
        className="grid min-h-0 flex-1 overflow-hidden"
        style={{ gridTemplateColumns: "320px 1fr" }}
      >
        <aside className="scroll-y border-r border-[var(--line-1)] bg-[var(--bg-1)] p-3.5">
          <div className="mb-2 text-[10px] font-semibold uppercase tracking-wider text-[var(--fg-4)]">
            Trigger new eval
          </div>
          <TriggerEvalForm
            onSubmit={(v) => trigger.mutate(v)}
            isPending={trigger.isPending}
          />
          {trigger.isError ? (
            <p
              className="mt-3 rounded-[var(--radius)] border border-[var(--err)] bg-[var(--err-soft)] p-2 text-[11px] text-[var(--fg-1)]"
              role="alert"
            >
              触发失败：{trigger.error.message}
            </p>
          ) : null}
        </aside>

        <section className="scroll-y p-4" data-testid="eval-runs-list">
          <h2 className="mb-3 text-[12px] font-medium text-[var(--fg-2)]">
            最近 5 runs
          </h2>
          {list.isLoading ? (
            <p className="text-[12px] text-[var(--fg-3)]">加载中…</p>
          ) : list.error ? (
            <p
              className="rounded-[var(--radius)] border border-[var(--err)] bg-[var(--err-soft)] p-3 text-[12px] text-[var(--fg-1)]"
              role="alert"
            >
              加载失败：{(list.error as Error).message}
            </p>
          ) : !list.data || list.data.length === 0 ? (
            <p className="text-[12px] italic text-[var(--fg-4)]">
              暂无 eval run（先触发一次）
            </p>
          ) : (
            <ul className="flex flex-col divide-y divide-[var(--line-1)] rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
              {list.data.map((run) => (
                <li
                  key={run.eval_run_id}
                  className="flex items-center gap-3 px-3 py-2 text-[12px] transition-colors hover:bg-[var(--bg-2)]"
                >
                  <input
                    type="checkbox"
                    checked={selectedIDs.includes(run.eval_run_id)}
                    onChange={() => toggleSelect(run.eval_run_id)}
                    aria-label={`select ${run.eval_run_id}`}
                    className="size-3.5 accent-[var(--accent)]"
                  />
                  <Link
                    href={`/eval-reports/${encodeURIComponent(run.eval_run_id)}`}
                    className="mono text-[var(--accent)] hover:text-[var(--accent-hi)]"
                  >
                    {run.eval_run_id}
                  </Link>
                  <span className="mono text-[var(--fg-3)]">
                    ws: {run.workspace_id}
                  </span>
                  <Badge tone={STATUS_TONE[run.status]} className="ml-auto">
                    {run.status}
                  </Badge>
                  <span className="mono text-[11px] text-[var(--fg-4)]">
                    {run.started_at}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>
    </div>
  );
}
