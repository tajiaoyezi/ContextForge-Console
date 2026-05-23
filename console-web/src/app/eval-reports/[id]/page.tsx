// task-6.1 §3 路由 wrapper：/eval-reports/[id] → EvalRunDetailPage。
// Next.js 15 App Router 动态路由 params 是 Promise — 必须 await（同仓
// workspaces/[id] / memory/[id] / search-lab/trace/[query_id] 同款）。
import EvalRunDetailPage from "@/features/eval/eval-run-detail-page";

export default async function Page({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return <EvalRunDetailPage params={{ id }} />;
}
