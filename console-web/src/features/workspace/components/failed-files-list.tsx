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
        className="text-sm font-medium text-red-700 hover:underline"
      >
        {failedFiles.length} 条失败 {open ? "▼" : "▶"}
      </button>
      {open && (
        <div className="rounded border border-red-200 bg-red-50 p-3 text-sm">
          {failedFiles.length > 0 && (
            <ul className="mb-2 list-disc pl-5">
              {failedFiles.map((f) => (
                <li key={f} className="font-mono text-xs">
                  {f}
                </li>
              ))}
            </ul>
          )}
          {errorMessage && (
            <pre className="whitespace-pre-wrap break-all text-xs text-red-800">{errorMessage}</pre>
          )}
        </div>
      )}
    </div>
  );
}
