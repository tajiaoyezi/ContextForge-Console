// task-4.2 §5.3 RetrievalTracePage：单 query trace 可视化。
//
// AC1: query / expanded_query 顶部并排 + candidate timeline + rerank timeline +
//      scope filter + final context count。
// AC4 R7: candidate / rerank steps 空时 <TraceTimeline> 显 "Core 未提供" 占位。
"use client";

import { useQuery } from "@tanstack/react-query";
import { getRetrievalTrace } from "@/lib/api/search";
import { TraceTimeline } from "./components/trace-timeline";

export interface RetrievalTracePageProps {
  params: { query_id: string };
}

export default function RetrievalTracePage({ params }: RetrievalTracePageProps) {
  const { data, error, isLoading } = useQuery({
    queryKey: ["retrieval-trace", params.query_id],
    queryFn: () => getRetrievalTrace(params.query_id),
  });

  if (isLoading) return <p className="p-6 text-sm text-gray-600">加载 retrieval trace 中...</p>;
  if (error || !data) {
    return (
      <p className="m-6 rounded border border-red-300 bg-red-50 p-3 text-sm text-red-800">
        加载失败：{(error as Error | undefined)?.message ?? "trace 不可用"}
      </p>
    );
  }

  // scope_filter_result Core v1.0 contractv1 用 string；v1.x 可能切 struct
  const scopeStr =
    typeof data.scope_filter_result === "string"
      ? data.scope_filter_result
      : JSON.stringify(data.scope_filter_result);

  return (
    <main className="mx-auto max-w-5xl space-y-4 p-6" data-testid="retrieval-trace-page">
      <header>
        <h1 className="text-xl font-semibold">Retrieval Trace</h1>
        <p className="text-xs text-gray-600">trace_id: {data.trace_id}</p>
      </header>

      <section className="grid grid-cols-2 gap-3 rounded-lg border border-gray-200 bg-white p-4 text-sm">
        <div>
          <h2 className="text-xs font-medium text-gray-700">Query</h2>
          <p className="mt-1 font-mono text-gray-900">{data.query}</p>
        </div>
        <div>
          <h2 className="text-xs font-medium text-gray-700">Expanded Query</h2>
          <p className="mt-1 font-mono text-gray-900">
            {data.expanded_query ?? <span className="italic text-gray-400">未做 query 扩展</span>}
          </p>
        </div>
      </section>

      <TraceTimeline
        title="Candidate Generation"
        steps={data.candidate_generation_steps}
        extra={{
          lexical: data.lexical_candidates_count,
          vector: data.vector_candidates_count,
        }}
      />

      <TraceTimeline title="Rerank" steps={data.rerank_steps} />

      <section className="rounded-lg border border-gray-200 bg-white p-3 text-sm">
        <h3 className="text-sm font-medium text-gray-900">Scope Filter</h3>
        <p className="mt-1 font-mono text-xs text-gray-700">{scopeStr}</p>
      </section>

      <div className="inline-flex items-center rounded bg-blue-50 px-3 py-1 text-sm font-medium text-blue-800">
        Final Context: {data.final_context_count}
      </div>
    </main>
  );
}
