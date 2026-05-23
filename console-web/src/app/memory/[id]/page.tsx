// task-5.1 §3 路由 wrapper：/memory/[id] → MemoryDetailPage。
import MemoryDetailPage from "@/features/memory/memory-detail-page";

export default async function Page({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return <MemoryDetailPage params={{ id }} />;
}
