// task-3.2 §5.3 共享组件：失败文件列表 + 错误明细 collapsible。
"use client";

import { useState } from "react";

export interface FailedFilesListProps {
  failedFiles: string[];
  errorMessage: string | null;
}

export function FailedFilesList({ failedFiles, errorMessage }: FailedFilesListProps) {
  const [open, setOpen] = useState(false);
  return (
    <div data-testid="failed-files-list" className="space-y-2">
      <button
        type="button"
        onClick={() => setOpen((v) => !v)}
        className="text-[12px] font-medium text-[var(--err)] hover:text-[var(--err)] hover:underline"
      >
        {failedFiles.length} 条失败 {open ? "▼" : "▶"}
      </button>
      {open && (
        <div className="rounded-[var(--radius-sm)] border border-[var(--err)] bg-[var(--err-soft)] p-3 text-[12px]">
          {failedFiles.length > 0 && (
            <ul className="mb-2 list-disc pl-5">
              {failedFiles.map((f) => (
                <li key={f} className="mono text-[11px] text-[var(--fg-1)]">
                  {f}
                </li>
              ))}
            </ul>
          )}
          {errorMessage && (
            <pre className="mono whitespace-pre-wrap break-all text-[11px] text-[var(--fg-1)]">{errorMessage}</pre>
          )}
        </div>
      )}
    </div>
  );
}
