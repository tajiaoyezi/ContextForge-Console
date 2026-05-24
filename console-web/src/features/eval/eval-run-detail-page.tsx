// task-6.1 §5.3 EvalRunDetailPage：单 run 详情含 metrics + case_results + 失败 query。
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
    return <p className="p-6 text-sm text-gray-600">加载评测运行中...</p>;
  }
  if (error || !data) {
    return (
      <p className="m-6 rounded border border-red-300 bg-red-50 p-3 text-sm text-red-800">
        加载失败：{(error as Error | undefined)?.message ?? "评测运行不存在"}
      </p>
    );
  }

  return (
    <main
      className="mx-auto max-w-5xl space-y-4 p-6"
      data-testid="eval-run-detail-page"
    >
      <header>
        <h1 className="text-xl font-semibold">评测运行详情</h1>
        <p className="font-mono text-xs text-gray-600">{data.eval_run_id}</p>
        <p className="text-xs text-gray-600">
          工作区：{data.workspace_id} · 状态：{" "}
          <span
            className={`font-medium ${
              data.status === "succeeded"
                ? "text-green-700"
                : data.status === "running"
                  ? "text-blue-700"
                  : "text-red-700"
            }`}
          >
            {data.status}
          </span>{" "}
          · schema_version: {data.schema_version} · 开始：{data.started_at}
          {data.finished_at ? <> · 结束：{data.finished_at}</> : null}
        </p>
      </header>

      <section className="space-y-2">
        <h2 className="text-sm font-medium text-gray-700">指标</h2>
        <MetricsTable metrics={data.metrics} />
      </section>

      <section className="space-y-2">
        <h2 className="text-sm font-medium text-gray-700">
          用例结果（{data.case_results.length}）
        </h2>
        <CaseResultsList cases={data.case_results} />
      </section>

      <section className="space-y-2">
        <h2 className="text-sm font-medium text-red-800">失败查询</h2>
        <FailedQueryList cases={data.case_results} />
      </section>
    </main>
  );
}
