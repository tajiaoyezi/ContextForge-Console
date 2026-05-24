// task-4.2 §5.3 RetrievalTracePage：单 query trace 可视化。
//
// AC1: query / expanded_query 顶部并排 + candidate timeline + rerank timeline +
//      scope filter + final context count。
// AC4 R7: candidate / rerank steps 空时 <TraceTimeline> 显 "Core 未提供" 占位。
// reskin 2026-05-24: dark + design tokens。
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

  if (isLoading) return <p className="p-6 text-[12px] text-[var(--fg-3)]">加载召回链路中...</p>;
  if (error || !data) {
    return (
      <p className="m-6 rounded-[var(--radius-md)] border border-[var(--err)] bg-[var(--err-soft)] p-3 text-[12px] text-[var(--fg-1)]">
        加载失败：{(error as Error | undefined)?.message ?? "链路不可用"}
      </p>
    );
  }

  // scope_filter_result Core v1.0 contractv1 用 string；v1.x 可能切 struct
  const scopeStr =
    typeof data.scope_filter_result === "string"
      ? data.scope_filter_result
      : JSON.stringify(data.scope_filter_result);

  return (
    <div data-testid="retrieval-trace-page" className="-m-6 flex h-[calc(100vh-3rem)] flex-col">
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="text-[15px] font-semibold leading-tight">召回链路</h1>
          <p className="mono text-[11px] text-[var(--fg-3)]">trace_id: {data.trace_id}</p>
        </div>
      </header>

      <div className="scroll-y flex-1 p-4">
        <div className="mx-auto flex max-w-5xl flex-col gap-3">
          <section className="grid grid-cols-2 gap-3 rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] p-4 text-[12px]">
            <div>
              <h2 className="text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]">查询</h2>
              <p className="mono mt-1 text-[var(--fg-1)]">{data.query}</p>
            </div>
            <div>
              <h2 className="text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]">扩展查询</h2>
              <p className="mono mt-1 text-[var(--fg-1)]">
                {data.expanded_query ?? <span className="italic text-[var(--fg-4)]">未做查询扩展</span>}
              </p>
            </div>
          </section>

          <TraceTimeline
            title="候选生成"
            steps={data.candidate_generation_steps}
            extra={{
              lexical: data.lexical_candidates_count,
              vector: data.vector_candidates_count,
            }}
          />

          <TraceTimeline title="重排" steps={data.rerank_steps} />

          <section className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] p-3 text-[12px]">
            <h3 className="text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]">范围过滤</h3>
            <p className="mono mt-1 text-[11px] text-[var(--fg-2)]">{scopeStr}</p>
          </section>

          <div className="inline-flex w-fit items-center rounded-[var(--radius)] border border-[var(--accent)] bg-[var(--accent-soft)] px-3 py-1 text-[12px] font-medium text-[var(--accent-hi)]">
            最终上下文：{data.final_context_count}
          </div>
        </div>
      </div>
    </div>
  );
}
