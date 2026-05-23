// task-3.2 §5.3 — WorkspacesPage：列表 + 创建/连接表单（RHF + Zod）+ 列表行
// 索引状态 badge + 最近索引任务摘要 + 链到详情。
//
// D5 语义辨明：表单的 allowlist/denylist 是 workspace 内文件索引规则 glob（属
// Workspace.config_snapshot）；root_path 校验由后端 CreateHandler 调
// security.WorkspaceAllowed enforce 服务端白名单（403 if not allowed），前端
// 仅显示错误。
"use client";

export default function WorkspacesPage() {
  // RED 占位：GREEN 阶段填 useQuery + RHF + Zod resolver + useMutation
  return <div data-testid="workspaces-page">WorkspacesPage</div>;
}
