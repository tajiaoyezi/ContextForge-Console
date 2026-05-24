// task-7.2 §5.3 AnswerDrilldownPage — 单 trace_id 下钻聚合。
// reskin 2026-05-24: dark + design tokens。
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

  if (isLoading) return <p className="p-6 text-[12px] text-[var(--fg-3)]">加载下钻数据中...</p>;
  if (error || !data) {
    return (
      <p className="m-6 rounded-[var(--radius-md)] border border-[var(--err)] bg-[var(--err-soft)] p-3 text-[12px] text-[var(--fg-1)]">
        加载失败：{(error as Error | undefined)?.message ?? "下钻数据不可用"}
      </p>
    );
  }

  return (
    <div data-testid="answer-drilldown-page" className="-m-6 flex h-[calc(100vh-3rem)] flex-col">
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="text-[15px] font-semibold leading-tight">答案下钻</h1>
          <p className="mono text-[11px] text-[var(--fg-3)]">trace_id: {params.trace_id}</p>
        </div>
      </header>

      <div className="scroll-y flex-1 p-4">
        <div className="mx-auto flex max-w-5xl flex-col gap-3">
          {data.missing && data.missing.length > 0 ? (
            <div
              className="rounded-[var(--radius-md)] border border-[var(--warn)] bg-[var(--warn-soft)] px-3 py-2 text-[12px] text-[var(--fg-1)]"
              data-testid="drilldown-missing-banner"
            >
              ⚠️ 部分对象核心未提供：{data.missing.join(", ")}
            </div>
          ) : null}

          <section className="flex flex-col gap-2">
            <h2 className="text-[12px] font-medium text-[var(--fg-2)]">召回链路</h2>
            {data.trace ? (
              <pre className="mono overflow-x-auto rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-inset)] px-3 py-2 text-[11px] text-[var(--fg-1)]">
                {JSON.stringify(data.trace, null, 2)}
              </pre>
            ) : (
              <p className="text-[11px] italic text-[var(--fg-4)]">链路不可用</p>
            )}
          </section>

          {data.job ? (
            <section className="flex flex-col gap-2">
              <h2 className="text-[12px] font-medium text-[var(--fg-2)]">关联的索引任务</h2>
              <pre className="mono overflow-x-auto rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-inset)] px-3 py-2 text-[11px] text-[var(--fg-1)]">
                {JSON.stringify(data.job, null, 2)}
              </pre>
            </section>
          ) : null}

          {data.citations && data.citations.length > 0 ? (
            <section className="flex flex-col gap-2">
              <h2 className="text-[12px] font-medium text-[var(--fg-2)]">
                引用（{data.citations.length}）
              </h2>
              <ul className="flex flex-col gap-1">
                {data.citations.map((c, i) => (
                  <li
                    key={i}
                    className="mono rounded-[var(--radius-sm)] border border-[var(--accent)] bg-[var(--accent-soft)] px-3 py-1 text-[11px] text-[var(--accent-hi)]"
                  >
                    {JSON.stringify(c)}
                  </li>
                ))}
              </ul>
            </section>
          ) : null}
        </div>
      </div>
    </div>
  );
}
