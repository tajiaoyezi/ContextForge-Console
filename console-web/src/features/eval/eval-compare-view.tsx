// task-6.1 §5.3 EvalCompareView：≤ 5 runs 跨 run metric delta + case diff。
// reskin 2026-05-24: dark + design tokens。
"use client";

import { useSearchParams } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import { compareEvalRuns } from "@/lib/api/eval";
import { MetricsDeltaChart } from "./components/metrics-delta-chart";
import { CaseDiffTable } from "./components/case-diff-table";

export default function EvalCompareView() {
  const params = useSearchParams();
  const runIDsRaw = params.get("run_ids") ?? "";
  const runIDs = runIDsRaw
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean);

  const { data, error, isLoading } = useQuery({
    queryKey: ["eval-compare", runIDs.join(",")],
    queryFn: () => compareEvalRuns(runIDs),
    enabled: runIDs.length >= 2,
  });

  if (runIDs.length < 2) {
    return (
      <p className="m-6 rounded-[var(--radius-md)] border border-[var(--warn)] bg-[var(--warn-soft)] p-3 text-[12px] text-[var(--fg-1)]">
        需至少 2 个 run_ids 参数（如 ?run_ids=eval-1,eval-2）
      </p>
    );
  }
  if (isLoading) {
    return <p className="p-6 text-[12px] text-[var(--fg-3)]">加载对比数据中...</p>;
  }
  if (error || !data) {
    return (
      <p className="m-6 rounded-[var(--radius-md)] border border-[var(--err)] bg-[var(--err-soft)] p-3 text-[12px] text-[var(--fg-1)]">
        加载失败：{(error as Error | undefined)?.message ?? "对比不可用"}
      </p>
    );
  }

  return (
    <div data-testid="eval-compare-view" className="-m-6 flex h-[calc(100vh-3rem)] flex-col">
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="text-[15px] font-semibold leading-tight">评测对比</h1>
          <p className="text-[11px] text-[var(--fg-3)]">
            基线 → 对比（共 {data.run_ids.length} 次运行）
          </p>
        </div>
      </header>

      <div className="scroll-y flex-1 p-4">
        <div className="mx-auto flex max-w-6xl flex-col gap-4">
          <section className="flex flex-col gap-2">
            <h2 className="text-[12px] font-medium text-[var(--fg-2)]">指标变化</h2>
            <MetricsDeltaChart changes={data.metric_changes} runIDs={data.run_ids} />
          </section>

          <section className="flex flex-col gap-2">
            <h2 className="text-[12px] font-medium text-[var(--fg-2)]">用例差异</h2>
            <CaseDiffTable
              regressions={data.regressions}
              fixes={data.fixes}
              stableCount={data.stable_count}
            />
          </section>
        </div>
      </div>
    </div>
  );
}
