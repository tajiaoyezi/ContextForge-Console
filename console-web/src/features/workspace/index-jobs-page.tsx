// task-3.2 §5.3 — IndexJobsPage：任务列表 + 详情面板 + SSE 订阅
// （event_type:job_progress/job_failed 更新进度）+ 重试/取消按钮。
"use client";

import { useState, useEffect } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { listJobs, cancelJob, retryJob } from "@/lib/api/jobs";
import { subscribeSSE } from "@/lib/api/sse";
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
    <div data-testid="index-jobs-page" className="grid grid-cols-2 gap-4">
      <section className="rounded border p-4">
        <h2 className="mb-3 font-semibold">Index Jobs</h2>
        {jobs.length === 0 ? (
          <p className="text-sm text-gray-500">暂无任务</p>
        ) : (
          <ul className="divide-y">
            {jobs.map((j) => (
              <li
                key={j.job_id}
                onClick={() => setSelectedID(j.job_id)}
                className={`cursor-pointer py-2 ${
                  selectedID === j.job_id ? "bg-blue-50" : ""
                }`}
              >
                <div className="flex items-center justify-between text-sm">
                  <span className="font-mono">{j.job_id}</span>
                  <JobStatusBadge status={j.status} />
                </div>
                <div className="mt-1">
                  <JobStageProgress
                    stage={j.stage}
                    processed={j.processed_files}
                    total={j.total_files}
                  />
                </div>
              </li>
            ))}
          </ul>
        )}
      </section>

      <section className="rounded border p-4">
        <h2 className="mb-3 font-semibold">详情</h2>
        {selected ? (
          <div className="space-y-3 text-sm">
            <div>
              Job ID: <span className="font-mono">{selected.job_id}</span>
            </div>
            <div>
              Workspace: <span className="font-mono">{selected.workspace_id}</span>
            </div>
            <div>Trigger: {selected.trigger_source}</div>
            <div>
              <JobStatusBadge status={selected.status} />
            </div>
            <JobStageProgress
              stage={selected.stage}
              processed={selected.processed_files}
              total={selected.total_files}
            />
            <FailedFilesList
              failedFiles={selected.failed_files}
              errorMessage={selected.error_message}
            />
            <div className="flex gap-2 pt-2">
              {selected.status === "failed" && (
                <button
                  type="button"
                  onClick={() => retryMut.mutate(selected.job_id)}
                  disabled={retryMut.isPending}
                  className="rounded bg-blue-600 px-3 py-1 text-xs text-white hover:bg-blue-700 disabled:opacity-50"
                >
                  重试
                </button>
              )}
              {(selected.status === "queued" || selected.status === "running") && (
                <button
                  type="button"
                  onClick={() => setCancelConfirmOpen(true)}
                  disabled={cancelMut.isPending}
                  className="rounded bg-red-600 px-3 py-1 text-xs text-white hover:bg-red-700 disabled:opacity-50"
                >
                  取消
                </button>
              )}
            </div>
          </div>
        ) : (
          <p className="text-sm text-gray-500">点列表查看详情</p>
        )}
      </section>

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
