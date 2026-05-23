// task-7.2 §5.3 AnswerDrilldownPage — 单 trace_id 下钻聚合。
"use client";

import { useQuery } from "@tanstack/react-query";
import { drilldown } from "@/lib/api/observability";

export interface AnswerDrilldownPageProps {
  params: { trace_id: string };
}

export default function AnswerDrilldownPage({ params }: AnswerDrilldownPageProps) {
  const { data, error, isLoading } = useQuery({
    queryKey: ["drilldown", params.trace_id],
    queryFn: () => drilldown({ trace_id: params.trace_id }),
  });

  if (isLoading) return <p className="p-6 text-sm text-gray-600">加载 drilldown 中...</p>;
  if (error || !data) {
    return (
      <p className="m-6 rounded border border-red-300 bg-red-50 p-3 text-sm text-red-800">
        加载失败：{(error as Error | undefined)?.message ?? "drilldown 不可用"}
      </p>
    );
  }

  return (
    <main className="mx-auto max-w-5xl space-y-4 p-6" data-testid="answer-drilldown-page">
      <header>
        <h1 className="text-xl font-semibold">Answer Drilldown</h1>
        <p className="font-mono text-xs text-gray-600">trace_id: {params.trace_id}</p>
      </header>

      {data.missing && data.missing.length > 0 ? (
        <div
          className="rounded border border-amber-300 bg-amber-50 px-3 py-2 text-sm text-amber-800"
          data-testid="drilldown-missing-banner"
        >
          ⚠️ 部分对象 Core 未提供：{data.missing.join(", ")}
        </div>
      ) : null}

      <section className="space-y-2">
        <h2 className="text-sm font-medium text-gray-700">Retrieval Trace</h2>
        {data.trace ? (
          <pre className="overflow-x-auto rounded border border-gray-200 bg-gray-50 px-3 py-2 text-xs font-mono">
            {JSON.stringify(data.trace, null, 2)}
          </pre>
        ) : (
          <p className="text-xs italic text-gray-500">Trace 不可用</p>
        )}
      </section>

      {data.job ? (
        <section className="space-y-2">
          <h2 className="text-sm font-medium text-gray-700">Related Index Job</h2>
          <pre className="overflow-x-auto rounded border border-gray-200 bg-gray-50 px-3 py-2 text-xs font-mono">
            {JSON.stringify(data.job, null, 2)}
          </pre>
        </section>
      ) : null}

      {data.citations && data.citations.length > 0 ? (
        <section className="space-y-2">
          <h2 className="text-sm font-medium text-gray-700">
            Citations ({data.citations.length})
          </h2>
          <ul className="space-y-1">
            {data.citations.map((c, i) => (
              <li
                key={i}
                className="rounded border border-blue-200 bg-blue-50 px-3 py-1 text-xs font-mono text-blue-900"
              >
                {JSON.stringify(c)}
              </li>
            ))}
          </ul>
        </section>
      ) : null}
    </main>
  );
}
