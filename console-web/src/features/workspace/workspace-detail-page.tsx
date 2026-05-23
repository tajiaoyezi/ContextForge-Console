// task-3.2 §5.3 — WorkspaceDetailPage：单 workspace 配置展示 + workspace 内
// 文件 allow/deny glob 编辑 + 索引历史最近 N 条。
//
// 改 glob 视为破坏性（影响后续 IndexJob 索引范围）→ ConfirmDialog 双因子
// 由 updateWorkspaceConfig 内 confirm:true 自动注入 X-Confirm/?confirm。
"use client";

import { useState, useEffect } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { getWorkspace, updateWorkspaceConfig } from "@/lib/api/workspace";
import { listJobs } from "@/lib/api/jobs";
import { ConfirmDialog } from "./components/confirm-dialog";
import { JobStatusBadge } from "./components/job-status-badge";

export interface WorkspaceDetailPageProps {
  params: { id: string };
}

export default function WorkspaceDetailPage({ params }: WorkspaceDetailPageProps) {
  const { id } = params;
  const qc = useQueryClient();
  const { data: ws, isLoading } = useQuery({
    queryKey: ["workspace", id],
    queryFn: () => getWorkspace(id),
  });

  const { data: jobs = [] } = useQuery({
    queryKey: ["jobs", { workspace_id: id, size: 10 }],
    queryFn: () => listJobs({ workspace_id: id, size: 10 }),
    enabled: !!ws,
  });

  const [allowlist, setAllowlist] = useState<string[]>([]);
  const [denylist, setDenylist] = useState<string[]>([]);
  const [newAllow, setNewAllow] = useState("");
  const [newDeny, setNewDeny] = useState("");
  const [confirmOpen, setConfirmOpen] = useState(false);

  useEffect(() => {
    if (ws) {
      const cs = (ws.config_snapshot ?? {}) as { allowlist?: string[]; denylist?: string[] };
      setAllowlist((cs.allowlist ?? []) as string[]);
      setDenylist((cs.denylist ?? []) as string[]);
    }
  }, [ws]);

  const updateMut = useMutation({
    mutationFn: () => updateWorkspaceConfig(id, allowlist, denylist),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["workspace", id] });
      setConfirmOpen(false);
    },
  });

  function addAllow() {
    const v = newAllow.trim();
    if (v) {
      setAllowlist([...allowlist, v]);
      setNewAllow("");
    }
  }
  function addDeny() {
    const v = newDeny.trim();
    if (v) {
      setDenylist([...denylist, v]);
      setNewDeny("");
    }
  }
  function removeAllow(idx: number) {
    setAllowlist(allowlist.filter((_, i) => i !== idx));
  }
  function removeDeny(idx: number) {
    setDenylist(denylist.filter((_, i) => i !== idx));
  }

  if (isLoading) return <div data-testid="workspace-detail-page">加载中…</div>;
  if (!ws) return <div data-testid="workspace-detail-page">未找到 workspace</div>;

  return (
    <div data-testid="workspace-detail-page" className="space-y-6">
      <header>
        <h1 className="text-2xl font-bold">{ws.name}</h1>
        <div className="text-sm text-gray-600">
          <span className="font-mono">{ws.root_path}</span> · {ws.status}
        </div>
      </header>

      <section className="rounded border p-4">
        <h2 className="mb-3 font-semibold">
          workspace 内文件索引规则（allow / deny glob）
        </h2>
        <p className="mb-3 text-xs text-gray-500">
          决定 IndexJob 索引哪些文件；与 root_path 注册前置约束（服务端 enforce）正交两概念
        </p>
        <div className="grid grid-cols-2 gap-4">
          <div>
            <h3 className="mb-2 text-sm font-medium">Allow</h3>
            <ul className="mb-2 space-y-1">
              {allowlist.map((g, i) => (
                <li key={`a-${i}-${g}`} className="flex items-center gap-2 text-sm">
                  <span className="font-mono">{g}</span>
                  <button
                    type="button"
                    onClick={() => removeAllow(i)}
                    className="text-xs text-red-500"
                    aria-label={`remove-allow-${i}`}
                  >
                    ×
                  </button>
                </li>
              ))}
            </ul>
            <div className="flex gap-1">
              <input
                value={newAllow}
                onChange={(e) => setNewAllow(e.target.value)}
                placeholder="**/*.go"
                aria-label="new-allow-glob"
                className="flex-1 rounded border px-2 py-1 text-sm"
              />
              <button
                type="button"
                onClick={addAllow}
                className="rounded border px-2 text-sm hover:bg-gray-50"
              >
                添加
              </button>
            </div>
          </div>
          <div>
            <h3 className="mb-2 text-sm font-medium">Deny</h3>
            <ul className="mb-2 space-y-1">
              {denylist.map((g, i) => (
                <li key={`d-${i}-${g}`} className="flex items-center gap-2 text-sm">
                  <span className="font-mono">{g}</span>
                  <button
                    type="button"
                    onClick={() => removeDeny(i)}
                    className="text-xs text-red-500"
                    aria-label={`remove-deny-${i}`}
                  >
                    ×
                  </button>
                </li>
              ))}
            </ul>
            <div className="flex gap-1">
              <input
                value={newDeny}
                onChange={(e) => setNewDeny(e.target.value)}
                placeholder="**/vendor/**"
                aria-label="new-deny-glob"
                className="flex-1 rounded border px-2 py-1 text-sm"
              />
              <button
                type="button"
                onClick={addDeny}
                className="rounded border px-2 text-sm hover:bg-gray-50"
              >
                添加
              </button>
            </div>
          </div>
        </div>
        <div className="mt-4">
          <button
            type="button"
            onClick={() => setConfirmOpen(true)}
            disabled={updateMut.isPending}
            className="rounded bg-blue-600 px-4 py-1.5 text-sm text-white hover:bg-blue-700 disabled:opacity-50"
          >
            保存
          </button>
          {updateMut.isError && (
            <p className="mt-1 text-xs text-red-600">
              {(updateMut.error as Error).message}
            </p>
          )}
        </div>
      </section>

      <section className="rounded border p-4">
        <h2 className="mb-3 font-semibold">最近索引任务</h2>
        {jobs.length === 0 ? (
          <p className="text-sm text-gray-500">暂无任务</p>
        ) : (
          <ul className="divide-y">
            {jobs.map((j) => (
              <li
                key={j.job_id}
                className="flex items-center justify-between py-2 text-sm"
              >
                <span className="font-mono">{j.job_id}</span>
                <JobStatusBadge status={j.status} />
              </li>
            ))}
          </ul>
        )}
      </section>

      <ConfirmDialog
        open={confirmOpen}
        title="修改 workspace 内文件索引规则"
        body="此操作会影响后续 IndexJob 的索引范围。确认提交？"
        onConfirm={() => updateMut.mutate()}
        onCancel={() => setConfirmOpen(false)}
      />
    </div>
  );
}
