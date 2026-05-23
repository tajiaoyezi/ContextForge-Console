// task-7.2 §3 路由 wrapper：/observability/answer/[trace_id] → AnswerDrilldownPage。
// Next.js 15 App Router 动态路由 params 是 Promise — 必须 await。
import AnswerDrilldownPage from "@/features/observability/answer-drilldown-page";

export default async function Page({ params }: { params: Promise<{ trace_id: string }> }) {
  const { trace_id } = await params;
  return <AnswerDrilldownPage params={{ trace_id }} />;
}
