// task-3.2 §5.3 路由 wrapper：/workspaces/[id] → WorkspaceDetailPage。
import WorkspaceDetailPage from "@/features/workspace/workspace-detail-page";

export default async function Page({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return <WorkspaceDetailPage params={{ id }} />;
}
