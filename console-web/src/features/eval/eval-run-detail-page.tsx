// task-6.1 §5.3 EvalRunDetailPage：单 run 详情含 metrics + case_results + 失败 query。
// reskin 2026-05-24: dark + design tokens。
"use client";

import { useQuery } from "@tanstack/react-query";
import { getEvalRun } from "@/lib/api/eval";
import { MetricsTable } from "./components/metrics-table";
import { CaseResultsList } from "./components/case-results-list";
import { FailedQueryList } from "./components/failed-query-list";

export interface EvalRunDetailPageProps {
  params: { id: string };
}

export default function EvalRunDetailPage({ params }: EvalRunDetailPageProps) {
  const { data, error, isLoading } = useQuery({
    queryKey: ["eval-run", params.id],
    queryFn: () => getEvalRun(params.id),
    // running 状态 5s 自动刷新拿最新 metrics（task-6.1 §3 ProgressPollInterval）
    refetchInterval: (q) => (q.state.data?.status === "running" ? 5000 : false),
  });

  if (isLoading) {
    return <p className="p-6 text-[12px] text-[var(--fg-3)]">加载评测运行中...</p>;
  }
  if (error || !data) {
    return (
      <p className="m-6 rounded-[var(--radius-md)] border border-[var(--err)] bg-[var(--err-soft)] p-3 text-[12px] text-[var(--fg-1)]">
        加载失败：{(error as Error | undefined)?.message ?? "评测运行不存在"}
      </p>
    );
  }

  const statusColor =
    data.status === "succeeded"
      ? "text-[var(--ok)]"
      : data.status === "running"
        ? "text-[var(--accent-hi)]"
        : "text-[var(--err)]";

  return (
    <div data-testid="eval-run-detail-page" className="-m-6 flex h-[calc(100vh-3rem)] flex-col">
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="text-[15px] font-semibold leading-tight">评测运行详情</h1>
          <p className="mono text-[11px] text-[var(--fg-3)]">{data.eval_run_id}</p>
          <p className="text-[11px] text-[var(--fg-3)]">
            工作区：{data.workspace_id} · 状态：
            <span className={`font-medium ${statusColor}`}>{data.status}</span> ·
            schema_version: {data.schema_version} · 开始：{data.started_at}
            {data.finished_at ? <> · 结束：{data.finished_at}</> : null}
          </p>
        </div>
      </header>

      <div className="scroll-y flex-1 p-4">
        <div className="mx-auto flex max-w-5xl flex-col gap-4">
          <section className="flex flex-col gap-2">
            <h2 className="text-[12px] font-medium text-[var(--fg-2)]">指标</h2>
            <MetricsTable metrics={data.metrics} />
          </section>

          <section className="flex flex-col gap-2">
            <h2 className="text-[12px] font-medium text-[var(--fg-2)]">
              用例结果（{data.case_results.length}）
            </h2>
            <CaseResultsList cases={data.case_results} />
          </section>

          <section className="flex flex-col gap-2">
            <h2 className="text-[12px] font-medium text-[var(--err)]">失败查询</h2>
            <FailedQueryList cases={data.case_results} />
          </section>
        </div>
      </div>
    </div>
  );
}
