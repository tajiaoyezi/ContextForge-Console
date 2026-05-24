// task-3.2 §5.3 — IndexJobsPage：任务列表 + 详情面板 + SSE 订阅
// v1.0 redesign (PR #70): master-detail 布局 + table 风格 + design tokens
//   保 children 子组件 (JobStatusBadge / JobStageProgress / FailedFilesList / ConfirmDialog) 不动保 TEST-3.2.3 契约。
"use client";

import { useState, useEffect } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { Filter, Plus, RotateCcw, XCircle } from "lucide-react";

import { listJobs, cancelJob, retryJob } from "@/lib/api/jobs";
import { subscribeSSE } from "@/lib/api/sse";
import { Button } from "@/components/ui/button";
import { JobStatusBadge } from "./components/job-status-badge";
import { JobStageProgress } from "./components/job-stage-progress";
import { FailedFilesList } from "./components/failed-files-list";
import { ConfirmDialog } from "./components/confirm-dialog";

export default function IndexJobsPage() {
  const qc = useQueryClient();
  const { data: jobs = [] } = useQuery({
    queryKey: ["jobs", {}],
    queryFn: () => listJobs(),
  });

  const [selectedID, setSelectedID] = useState<string | null>(null);
  const selected = jobs.find((j) => j.job_id === selectedID) ?? null;
  const [cancelConfirmOpen, setCancelConfirmOpen] = useState(false);

  const cancelMut = useMutation({
    mutationFn: (jobID: string) => cancelJob(jobID),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["jobs"] });
      setCancelConfirmOpen(false);
    },
  });

  const retryMut = useMutation({
    mutationFn: (jobID: string) => retryJob(jobID),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["jobs"] });
    },
  });

  useEffect(() => {
    const unsub = subscribeSSE((evt) => {
      if (evt.event_type.startsWith("job_")) {
        qc.invalidateQueries({ queryKey: ["jobs"] });
      }
    });
    return unsub;
  }, [qc]);

  return (
    <div
      data-testid="index-jobs-page"
      className="-m-6 flex h-[calc(100vh-3rem)] flex-col"
    >
      {/* PageHead */}
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="text-[15px] font-semibold leading-tight">Index Jobs</h1>
          <p className="text-[11px] text-[var(--fg-3)]">
            Parse → chunk → embed → index pipeline · live progress via SSE
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="ghost" size="sm" disabled title="待 PR 后续">
            <Filter size={13} /> Filter
          </Button>
          <Button variant="primary" size="sm" disabled title="待 PR 后续">
            <Plus size={13} /> New job
          </Button>
        </div>
      </header>

      {/* master-detail grid: 420px list + 1.4fr detail */}
      <div
        className="grid min-h-0 flex-1 overflow-hidden"
        style={{ gridTemplateColumns: "minmax(420px, 1fr) minmax(560px, 1.4fr)" }}
      >
        {/* Left: jobs list */}
        <div className="scroll-y border-r border-[var(--line-1)]">
          {jobs.length === 0 ? (
            <p className="p-4 text-[12px] text-[var(--fg-3)]">暂无任务</p>
          ) : (
            <table className="w-full text-[12.5px]">
              <thead className="sticky top-0 z-10 bg-[var(--bg-1)] text-[10px] uppercase tracking-wider text-[var(--fg-4)]">
                <tr>
                  <th className="px-3 py-2 text-left font-medium">Job</th>
                  <th className="px-3 py-2 text-left font-medium">Workspace</th>
                  <th className="px-3 py-2 text-left font-medium">Status</th>
                  <th className="px-3 py-2 text-left font-medium">Stage</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[var(--line-1)]">
                {jobs.map((j) => {
                  const active = selectedID === j.job_id;
                  return (
                    <tr
                      key={j.job_id}
                      onClick={() => setSelectedID(j.job_id)}
                      className={`cursor-pointer transition-colors hover:bg-[var(--bg-2)] ${active ? "bg-[var(--accent-soft)]" : ""}`}
                    >
                      <td className="mono px-3 py-2 text-[var(--fg-1)]">{j.job_id}</td>
                      <td className="mono px-3 py-2 text-[var(--fg-2)]">
                        {j.workspace_id}
                      </td>
                      <td className="px-3 py-2">
                        <JobStatusBadge status={j.status} />
                      </td>
                      <td className="px-3 py-2 min-w-[160px]">
                        <JobStageProgress
                          stage={j.stage}
                          processed={j.processed_files}
                          total={j.total_files}
                        />
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          )}
        </div>

        {/* Right: detail */}
        <div className="scroll-y p-5">
          {selected ? (
            <div className="flex flex-col gap-4">
              <header className="flex items-start justify-between gap-3">
                <div className="min-w-0">
                  <div className="mono truncate text-[14px] font-medium text-[var(--fg-1)]">
                    {selected.job_id}
                  </div>
                  <div className="mono text-[11px] text-[var(--fg-3)]">
                    {selected.workspace_id} · {selected.trigger_source}
                  </div>
                </div>
                <JobStatusBadge status={selected.status} />
              </header>

              <section className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] p-4">
                <h2 className="mb-3 text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]">
                  Pipeline Progress
                </h2>
                <JobStageProgress
                  stage={selected.stage}
                  processed={selected.processed_files}
                  total={selected.total_files}
                />
              </section>

              <section className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] p-4">
                <h2 className="mb-3 text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]">
                  Failed Files / Errors
                </h2>
                <FailedFilesList
                  failedFiles={selected.failed_files}
                  errorMessage={selected.error_message}
                />
              </section>

              {(selected.status === "failed" ||
                selected.status === "queued" ||
                selected.status === "running") && (
                <footer className="flex gap-2 border-t border-[var(--line-1)] pt-3">
                  {selected.status === "failed" && (
                    <Button
                      variant="primary"
                      size="sm"
                      onClick={() => retryMut.mutate(selected.job_id)}
                      disabled={retryMut.isPending}
                    >
                      <RotateCcw size={13} /> 重试
                    </Button>
                  )}
                  {(selected.status === "queued" || selected.status === "running") && (
                    <Button
                      variant="destructive"
                      size="sm"
                      onClick={() => setCancelConfirmOpen(true)}
                      disabled={cancelMut.isPending}
                    >
                      <XCircle size={13} /> 取消
                    </Button>
                  )}
                </footer>
              )}
            </div>
          ) : (
            <div className="grid h-full place-items-center text-center text-[12px] text-[var(--fg-3)]">
              点列表查看详情
            </div>
          )}
        </div>
      </div>

      <ConfirmDialog
        open={cancelConfirmOpen}
        title="取消任务"
        body={`确认取消任务 ${selected?.job_id ?? ""}？此操作不可撤销。`}
        onConfirm={() => selected && cancelMut.mutate(selected.job_id)}
        onCancel={() => setCancelConfirmOpen(false)}
      />
    </div>
  );
}
