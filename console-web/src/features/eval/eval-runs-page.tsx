// task-6.1 §5.3 EvalRunsPage：列表 + 触发表单。
"use client";

import { useState } from "react";
import Link from "next/link";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  listRecentEvalRuns,
  triggerEvalRun,
  type EvalRun,
  type EvalRunCreate,
} from "@/lib/api/eval";
import { TriggerEvalForm } from "./components/trigger-eval-form";

export default function EvalRunsPage() {
  const qc = useQueryClient();
  const [selectedIDs, setSelectedIDs] = useState<string[]>([]);

  const list = useQuery({
    queryKey: ["eval-runs", "recent"],
    queryFn: () => listRecentEvalRuns(undefined, 5),
  });

  const trigger = useMutation<EvalRun, Error, EvalRunCreate>({
    mutationFn: triggerEvalRun,
    onSuccess: () => qc.invalidateQueries({ queryKey: ["eval-runs", "recent"] }),
  });

  const toggleSelect = (id: string) => {
    setSelectedIDs((prev) =>
      prev.includes(id) ? prev.filter((p) => p !== id) : prev.length < 5 ? [...prev, id] : prev,
    );
  };

  return (
    <main className="mx-auto max-w-5xl space-y-4 p-6" data-testid="eval-runs-page">
      <header>
        <h1 className="text-xl font-semibold">Eval Reports</h1>
        <p className="text-xs text-gray-600">
          触发 eval run + 默认对比最近 5 次 + 用例级 diff + 失败 query
        </p>
      </header>

      <TriggerEvalForm
        onSubmit={(v) => trigger.mutate(v)}
        isPending={trigger.isPending}
      />
      {trigger.isError ? (
        <p className="rounded border border-red-300 bg-red-50 px-3 py-2 text-sm text-red-800">
          触发失败：{trigger.error.message}
        </p>
      ) : null}

      <section data-testid="eval-runs-list">
        <h2 className="mb-2 text-sm font-medium text-gray-700">最近 5 runs</h2>
        {list.isLoading ? (
          <p className="text-xs text-gray-500">加载中...</p>
        ) : list.error ? (
          <p className="text-xs text-red-600">加载失败：{(list.error as Error).message}</p>
        ) : !list.data || list.data.length === 0 ? (
          <p className="text-xs italic text-gray-500">暂无 eval run（先触发一次）</p>
        ) : (
          <ul className="space-y-1">
            {list.data.map((run) => (
              <li
                key={run.eval_run_id}
                className="flex items-center gap-3 rounded border border-gray-200 bg-white px-3 py-2 text-xs"
              >
                <input
                  type="checkbox"
                  checked={selectedIDs.includes(run.eval_run_id)}
                  onChange={() => toggleSelect(run.eval_run_id)}
                  aria-label={`select ${run.eval_run_id}`}
                />
                <Link
                  href={`/eval-reports/${encodeURIComponent(run.eval_run_id)}`}
                  className="font-mono text-blue-700 underline hover:text-blue-900"
                >
                  {run.eval_run_id}
                </Link>
                <span className="text-gray-600">ws: {run.workspace_id}</span>
                <span
                  className={`rounded px-1.5 py-0.5 font-medium ${
                    run.status === "succeeded"
                      ? "bg-green-100 text-green-800"
                      : run.status === "running"
                        ? "bg-blue-100 text-blue-800"
                        : "bg-red-100 text-red-800"
                  }`}
                >
                  {run.status}
                </span>
                <span className="text-gray-500">{run.started_at}</span>
              </li>
            ))}
          </ul>
        )}
        {selectedIDs.length >= 2 ? (
          <Link
            href={`/eval-reports/compare?run_ids=${selectedIDs.map(encodeURIComponent).join(",")}`}
            className="mt-3 inline-block rounded bg-blue-600 px-3 py-1.5 text-sm font-medium text-white"
            data-testid="compare-selected"
          >
            Compare Selected ({selectedIDs.length})
          </Link>
        ) : (
          <p className="mt-3 text-xs text-gray-500">勾选 ≥ 2 个 run 启用 Compare</p>
        )}
      </section>
    </main>
  );
}
