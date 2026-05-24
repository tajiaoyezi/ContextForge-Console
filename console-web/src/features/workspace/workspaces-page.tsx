// task-3.2 §5.3 — WorkspacesPage：列表 + 创建/连接表单（RHF + Zod）+ 列表行
//   索引状态 badge + 最近索引任务摘要 + 链到详情。
// v1.0 redesign (PR #74): PageHead + 列表 + 创建表单 visually reskin 用 design tokens；
//   保 form label "Name" / "Root Path" / submit button "创建" + data-testid="workspaces-page" 保 test 契约。
"use client";

import Link from "next/link";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { Plus } from "lucide-react";

import {
  listWorkspaces,
  createWorkspace,
  WorkspaceCreateSchema,
  type WorkspaceCreate,
} from "@/lib/api/workspace";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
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
    <div
      data-testid="workspaces-page"
      className="-m-6 flex h-[calc(100vh-3rem)] flex-col"
    >
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="text-[15px] font-semibold leading-tight">Workspaces</h1>
          <p className="text-[11px] text-[var(--fg-3)]">
            本地单用户 workspace · 索引根路径 · 状态 / 最近任务
          </p>
        </div>
      </header>

      <div className="scroll-y flex-1 p-4">
        <div className="mx-auto flex max-w-4xl flex-col gap-4">
          <CoreHealthPanel />

          <section className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
            <header className="border-b border-[var(--line-1)] px-4 py-3">
              <h2 className="text-[13px] font-medium">创建 / 连接 Workspace</h2>
              <p className="text-[11px] text-[var(--fg-3)]">
                Name + Root Path 由 BFF 调 security.WorkspaceAllowed 服务端白
                名单 enforce（403 if not allowed）。
              </p>
            </header>
            <form
              onSubmit={handleSubmit(onSubmit)}
              className="grid grid-cols-1 gap-3 p-4 md:grid-cols-2"
            >
              <div>
                <label
                  htmlFor="ws-name"
                  className="mb-1 block text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]"
                >
                  Name
                </label>
                <Input id="ws-name" {...register("name")} />
                {errors.name && (
                  <p className="mt-1 text-[11px] text-[var(--err)]">
                    {errors.name.message}
                  </p>
                )}
              </div>
              <div>
                <label
                  htmlFor="ws-root"
                  className="mb-1 block text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]"
                >
                  Root Path
                </label>
                <Input id="ws-root" className="mono" {...register("root_path")} />
                {errors.root_path && (
                  <p className="mt-1 text-[11px] text-[var(--err)]">
                    {errors.root_path.message}
                  </p>
                )}
              </div>
              <div className="md:col-span-2 flex items-center gap-3">
                <Button
                  type="submit"
                  variant="primary"
                  size="sm"
                  disabled={createMut.isPending}
                >
                  <Plus size={13} />
                  {createMut.isPending ? "创建中..." : "创建"}
                </Button>
                {createMut.isError && (
                  <p className="text-[11px] text-[var(--err)]">
                    错误：{(createMut.error as Error).message}
                  </p>
                )}
              </div>
            </form>
          </section>

          <section className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
            <header className="border-b border-[var(--line-1)] px-4 py-3">
              <h2 className="text-[13px] font-medium">Workspaces 列表</h2>
            </header>
            {isLoading ? (
              <p className="p-4 text-[12px] text-[var(--fg-3)]">正在加载…</p>
            ) : workspaces && workspaces.length > 0 ? (
              <ul className="divide-y divide-[var(--line-1)]">
                {workspaces.map((ws) => (
                  <li
                    key={ws.workspace_id}
                    className="flex items-center gap-3 px-4 py-2.5 text-[12px]"
                  >
                    <Link
                      href={`/workspaces/${ws.workspace_id}`}
                      className="font-medium text-[var(--accent)] hover:text-[var(--accent-hi)]"
                    >
                      {ws.name}
                    </Link>
                    <span className="mono text-[11px] text-[var(--fg-3)]">
                      {ws.root_path}
                    </span>
                    <Badge
                      tone={ws.status === "active" ? "ok" : "idle"}
                      className="ml-auto"
                    >
                      {ws.status}
                    </Badge>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="p-4 text-[12px] text-[var(--fg-3)]">暂无 workspace</p>
            )}
          </section>
        </div>
      </div>
    </div>
  );
}
