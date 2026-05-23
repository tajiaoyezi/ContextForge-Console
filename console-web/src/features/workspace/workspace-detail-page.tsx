// task-3.2 §5.3 — WorkspaceDetailPage：单 workspace 配置展示 + workspace 内
// 文件 allow/deny glob 编辑 + 索引历史最近 N 条。
//
// 改 glob 视为破坏性（影响后续 IndexJob 索引范围）→ ConfirmDialog 双因子
// 由 updateWorkspaceConfig 内 confirm:true 自动注入 X-Confirm/?confirm。
"use client";

export interface WorkspaceDetailPageProps {
  params: { id: string };
}

export default function WorkspaceDetailPage({ params }: WorkspaceDetailPageProps) {
  // RED 占位
  void params;
  return <div data-testid="workspace-detail-page">WorkspaceDetailPage</div>;
}
