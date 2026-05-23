// task-6.1 §3 路由 wrapper：/eval-reports/compare?run_ids=a,b,c → EvalCompareView。
import EvalCompareView from "@/features/eval/eval-compare-view";

export default function Page() {
  return <EvalCompareView />;
}
