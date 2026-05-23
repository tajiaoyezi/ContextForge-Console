// task-6.1 §5.3 EvalCompareView：≤ 5 runs 跨 run metric delta + case diff。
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
      <p className="m-6 rounded border border-amber-300 bg-amber-50 p-3 text-sm text-amber-800">
        需至少 2 个 run_ids 参数（如 ?run_ids=eval-1,eval-2）
      </p>
    );
  }
  if (isLoading) {
    return <p className="p-6 text-sm text-gray-600">加载对比数据中...</p>;
  }
  if (error || !data) {
    return (
      <p className="m-6 rounded border border-red-300 bg-red-50 p-3 text-sm text-red-800">
        加载失败：{(error as Error | undefined)?.message ?? "compare 不可用"}
      </p>
    );
  }

  return (
    <main
      className="mx-auto max-w-6xl space-y-4 p-6"
      data-testid="eval-compare-view"
    >
      <header>
        <h1 className="text-xl font-semibold">Eval Comparison</h1>
        <p className="text-xs text-gray-600">
          baseline → compare ({data.run_ids.length} runs)
        </p>
      </header>

      <section className="space-y-2">
        <h2 className="text-sm font-medium text-gray-700">Metric Changes</h2>
        <MetricsDeltaChart changes={data.metric_changes} runIDs={data.run_ids} />
      </section>

      <section className="space-y-2">
        <h2 className="text-sm font-medium text-gray-700">Case Diff</h2>
        <CaseDiffTable
          regressions={data.regressions}
          fixes={data.fixes}
          stableCount={data.stable_count}
        />
      </section>
    </main>
  );
}
