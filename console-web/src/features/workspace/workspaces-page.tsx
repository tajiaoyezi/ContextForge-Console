// task-3.2 §5.3 — WorkspacesPage：列表 + 创建/连接表单（RHF + Zod）+ 列表行
// 索引状态 badge + 最近索引任务摘要 + 链到详情。
//
// D5 语义辨明：表单的 allowlist/denylist 是 workspace 内文件索引规则 glob（属
// Workspace.config_snapshot）；root_path 校验由后端 CreateHandler 调
// security.WorkspaceAllowed enforce 服务端白名单（403 if not allowed），前端
// 仅显示错误。
"use client";

import Link from "next/link";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import {
  listWorkspaces,
  createWorkspace,
  WorkspaceCreateSchema,
  type WorkspaceCreate,
} from "@/lib/api/workspace";
import { CoreHealthPanel } from "./components/core-health-panel";

export default function WorkspacesPage() {
  const qc = useQueryClient();
  const { data: workspaces, isLoading } = useQuery({
    queryKey: ["workspaces"],
    queryFn: listWorkspaces,
  });

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<WorkspaceCreate>({
    resolver: zodResolver(WorkspaceCreateSchema),
    defaultValues: { name: "", root_path: "", allowlist: [], denylist: [] },
  });

  const createMut = useMutation({
    mutationFn: createWorkspace,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["workspaces"] });
      reset();
    },
  });

  const onSubmit = (data: WorkspaceCreate) => {
    createMut.mutate(data);
  };

  return (
    <div data-testid="workspaces-page" className="space-y-6">
      <h1 className="text-2xl font-bold">Workspaces</h1>
      <CoreHealthPanel />

      <section className="rounded border p-4">
        <h2 className="mb-3 font-semibold">创建 / 连接 Workspace</h2>
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-3">
          <div>
            <label htmlFor="ws-name" className="block text-sm font-medium">
              Name
            </label>
            <input
              id="ws-name"
              {...register("name")}
              className="mt-1 block w-full rounded border px-2 py-1"
            />
            {errors.name && (
              <p className="mt-1 text-xs text-red-600">{errors.name.message}</p>
            )}
          </div>
          <div>
            <label htmlFor="ws-root" className="block text-sm font-medium">
              Root Path
            </label>
            <input
              id="ws-root"
              {...register("root_path")}
              className="mt-1 block w-full rounded border px-2 py-1"
            />
            {errors.root_path && (
              <p className="mt-1 text-xs text-red-600">{errors.root_path.message}</p>
            )}
          </div>
          <button
            type="submit"
            disabled={createMut.isPending}
            className="rounded bg-blue-600 px-4 py-1.5 text-sm text-white hover:bg-blue-700 disabled:opacity-50"
          >
            {createMut.isPending ? "创建中..." : "创建"}
          </button>
          {createMut.isError && (
            <p className="text-xs text-red-600">
              错误：{(createMut.error as Error).message}
            </p>
          )}
        </form>
      </section>

      <section className="rounded border p-4">
        <h2 className="mb-3 font-semibold">Workspaces 列表</h2>
        {isLoading ? (
          <p>正在加载…</p>
        ) : workspaces && workspaces.length > 0 ? (
          <ul className="divide-y">
            {workspaces.map((ws) => (
              <li key={ws.workspace_id} className="py-2">
                <Link
                  href={`/workspaces/${ws.workspace_id}`}
                  className="font-medium text-blue-700 hover:underline"
                >
                  {ws.name}
                </Link>
                <span className="ml-2 font-mono text-xs text-gray-500">{ws.root_path}</span>
                <span className="ml-2 inline-block rounded bg-gray-100 px-2 py-0.5 text-xs">
                  {ws.status}
                </span>
              </li>
            ))}
          </ul>
        ) : (
          <p className="text-sm text-gray-500">暂无 workspace</p>
        )}
      </section>
    </div>
  );
}
