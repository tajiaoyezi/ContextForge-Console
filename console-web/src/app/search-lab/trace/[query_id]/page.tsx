// task-4.2 §3 路由 wrapper：/search-lab/trace/[query_id] → RetrievalTracePage。
import RetrievalTracePage from "@/features/search-lab/retrieval-trace-page";

export default function Page({ params }: { params: { query_id: string } }) {
  return <RetrievalTracePage params={params} />;
}
