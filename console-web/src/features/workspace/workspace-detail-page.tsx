// task-3.2 §5.3 — WorkspaceDetailPage：单 workspace 配置展示 + workspace 内
// 文件 allow/deny glob 编辑 + 索引历史最近 N 条。
// 改 glob 视为破坏性（影响后续 IndexJob 索引范围）→ ConfirmDialog 双因子
// 由 updateWorkspaceConfig 内 confirm:true 自动注入 X-Confirm/?confirm。
// reskin 2026-05-24: dark + design tokens；保 data-testid + aria-label 契约。
"use client";

import { useState, useEffect } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { Plus, X } from "lucide-react";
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

  if (isLoading)
    return (
      <div data-testid="workspace-detail-page" className="p-6 text-[12px] text-[var(--fg-3)]">
        加载中…
      </div>
    );
  if (!ws)
    return (
      <div data-testid="workspace-detail-page" className="p-6 text-[12px] text-[var(--fg-3)]">
        未找到工作区
      </div>
    );

  return (
    <div data-testid="workspace-detail-page" className="-m-6 flex h-[calc(100vh-3rem)] flex-col">
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="text-[15px] font-semibold leading-tight">{ws.name}</h1>
          <div className="mono text-[11px] text-[var(--fg-3)]">
            {ws.root_path} · {ws.status}
          </div>
        </div>
      </header>

      <div className="scroll-y flex-1 p-4">
        <div className="mx-auto flex max-w-4xl flex-col gap-4">
          <section className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
            <header className="border-b border-[var(--line-1)] px-4 py-3">
              <h2 className="text-[13px] font-medium">工作区内文件索引规则（allow / deny glob）</h2>
              <p className="mt-0.5 text-[11px] text-[var(--fg-3)]">
                决定索引任务索引哪些文件；与根路径注册前置约束（服务端 enforce）正交两概念
              </p>
            </header>
            <div className="grid grid-cols-2 gap-4 p-4">
              <GlobEditor
                title="允许 allow"
                items={allowlist}
                newValue={newAllow}
                onNewChange={setNewAllow}
                onAdd={addAllow}
                onRemove={removeAllow}
                placeholder="**/*.go"
                inputAriaLabel="new-allow-glob"
                removeAriaPrefix="remove-allow"
              />
              <GlobEditor
                title="拒绝 deny"
                items={denylist}
                newValue={newDeny}
                onNewChange={setNewDeny}
                onAdd={addDeny}
                onRemove={removeDeny}
                placeholder="**/vendor/**"
                inputAriaLabel="new-deny-glob"
                removeAriaPrefix="remove-deny"
              />
            </div>
            <div className="flex items-center gap-3 border-t border-[var(--line-1)] px-4 py-3">
              <button
                type="button"
                onClick={() => setConfirmOpen(true)}
                disabled={updateMut.isPending}
                className="rounded-[var(--radius)] bg-[var(--accent)] px-4 py-1.5 text-[12px] font-medium text-[var(--accent-fg)] transition-colors hover:bg-[var(--accent-hi)] disabled:opacity-50"
              >
                保存
              </button>
              {updateMut.isError && (
                <p className="text-[11px] text-[var(--err)]">
                  {(updateMut.error as Error).message}
                </p>
              )}
            </div>
          </section>

          <section className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
            <header className="border-b border-[var(--line-1)] px-4 py-3">
              <h2 className="text-[13px] font-medium">最近索引任务</h2>
            </header>
            {jobs.length === 0 ? (
              <p className="p-4 text-[12px] text-[var(--fg-3)]">暂无任务</p>
            ) : (
              <ul className="divide-y divide-[var(--line-1)]">
                {jobs.map((j) => (
                  <li
                    key={j.job_id}
                    className="flex items-center justify-between gap-3 px-4 py-2 text-[12px]"
                  >
                    <span className="mono text-[var(--fg-1)]">{j.job_id}</span>
                    <JobStatusBadge status={j.status} />
                  </li>
                ))}
              </ul>
            )}
          </section>
        </div>
      </div>

      <ConfirmDialog
        open={confirmOpen}
        title="修改工作区内文件索引规则"
        body="此操作会影响后续索引任务的索引范围。确认提交？"
        onConfirm={() => updateMut.mutate()}
        onCancel={() => setConfirmOpen(false)}
      />
    </div>
  );
}

interface GlobEditorProps {
  title: string;
  items: string[];
  newValue: string;
  onNewChange: (v: string) => void;
  onAdd: () => void;
  onRemove: (idx: number) => void;
  placeholder: string;
  inputAriaLabel: string;
  removeAriaPrefix: string;
}

function GlobEditor({
  title,
  items,
  newValue,
  onNewChange,
  onAdd,
  onRemove,
  placeholder,
  inputAriaLabel,
  removeAriaPrefix,
}: GlobEditorProps) {
  return (
    <div>
      <h3 className="mb-2 text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]">
        {title}
      </h3>
      <ul className="mb-2 flex flex-col gap-1">
        {items.map((g, i) => (
          <li
            key={`${i}-${g}`}
            className="flex items-center gap-2 rounded-[var(--radius-sm)] border border-[var(--line-1)] bg-[var(--bg-2)] px-2 py-1 text-[12px]"
          >
            <span className="mono flex-1 truncate text-[var(--fg-1)]">{g}</span>
            <button
              type="button"
              onClick={() => onRemove(i)}
              className="text-[var(--err)] hover:opacity-70"
              aria-label={`${removeAriaPrefix}-${i}`}
            >
              <X size={12} />
            </button>
          </li>
        ))}
      </ul>
      <div className="flex gap-1">
        <input
          value={newValue}
          onChange={(e) => onNewChange(e.target.value)}
          placeholder={placeholder}
          aria-label={inputAriaLabel}
          className="mono flex-1 rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-0)] px-2 py-1 text-[12px] text-[var(--fg-1)] placeholder:text-[var(--fg-4)] focus:border-[var(--line-focus)] focus:outline-none"
        />
        <button
          type="button"
          onClick={onAdd}
          className="inline-flex items-center gap-1 rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-2)] px-2 text-[12px] text-[var(--fg-2)] hover:bg-[var(--bg-3)]"
        >
          <Plus size={12} /> 添加
        </button>
      </div>
    </div>
  );
}
