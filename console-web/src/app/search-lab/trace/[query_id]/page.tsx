// task-4.2 §3 路由 wrapper：/search-lab/trace/[query_id] → RetrievalTracePage。
// Next.js 15 App Router 动态路由 params 是 Promise — 必须 await（同仓
// console-web/src/app/{workspaces,memory}/[id]/page.tsx 同款）。
import RetrievalTracePage from "@/features/search-lab/retrieval-trace-page";

export default async function Page({ params }: { params: Promise<{ query_id: string }> }) {
  const { query_id } = await params;
  return <RetrievalTracePage params={{ query_id }} />;
}
