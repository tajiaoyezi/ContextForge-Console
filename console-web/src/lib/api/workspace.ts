// task-3.2 §5.3 lib/api/workspace.ts
// D5 安全语义辨明（spec line 13 + AC2 + §5）：本文件 allowlist/denylist 统指
// "workspace 内文件 glob"（属 Workspace.config_snapshot 索引规则）；与
// task-2.1 服务端 root_path 白名单（env CONSOLE_API_WORKSPACE_ALLOWLIST +
// security.WorkspaceAllowed 服务端 enforce）是**两个独立概念**，前端不参与
// 后者校验（CreateHandler 服务端拒掉返 403，前端展示错误即可）。
import { z } from "zod";
import { apiFetch } from "./_fetch";

// 镜像 contractv1.Workspace must-have 字段（PRD §Technical Approach）
export const WorkspaceSchema = z.object({
  workspace_id: z.string(),
  name: z.string(),
  root_path: z.string(),
  status: z.string(),
  config_snapshot: z.record(z.unknown()),
  created_at: z.string(),
  updated_at: z.string(),
});
export type Workspace = z.infer<typeof WorkspaceSchema>;

export const WorkspaceCreateSchema = z.object({
  name: z.string().min(1).max(64),
  root_path: z.string().min(1),
  allowlist: z.array(z.string()).default([]),
  denylist: z.array(z.string()).default([]),
});
export type WorkspaceCreate = z.infer<typeof WorkspaceCreateSchema>;

/** GET /api/v1/workspaces — 列出 workspaces。 */
export async function listWorkspaces(): Promise<Workspace[]> {
  // RED 占位：GREEN 阶段填 apiFetch('/workspaces', z.array(WorkspaceSchema))
  throw new Error("listWorkspaces not implemented (RED)");
}

/** POST /api/v1/workspaces — 创建/连接 workspace。 */
export async function createWorkspace(data: WorkspaceCreate): Promise<Workspace> {
  // RED 占位
  throw new Error("createWorkspace not implemented (RED)");
}

/** GET /api/v1/workspaces/:id — 详情。 */
export async function getWorkspace(id: string): Promise<Workspace> {
  // RED 占位
  throw new Error("getWorkspace not implemented (RED)");
}

/** PATCH /api/v1/workspaces/:id/config — 更新文件索引规则 glob（破坏性，自动
 * 注入双因子 X-Confirm/?confirm=true）。 */
export async function updateWorkspaceConfig(
  id: string,
  allowlist: string[],
  denylist: string[]
): Promise<Workspace> {
  // RED 占位
  throw new Error("updateWorkspaceConfig not implemented (RED)");
}

// 编译期挂钩防 apiFetch 误报 unused（GREEN 阶段全部 caller）
void apiFetch;
