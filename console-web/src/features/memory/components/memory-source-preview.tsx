// task-5.1 §3 共享组件：MemorySourcePreview — 显示 source_type / source_ref /
// content_preview；content_preview 为空（task-2.1 PreviewMiddleware /
// MaybeRedactPreview 默认清空）时显示"Preview 已禁用"占位（AC6）。
"use client";

import type { MemoryItem } from "@/lib/api/memory";

export interface MemorySourcePreviewProps {
  memory: MemoryItem;
}

export function MemorySourcePreview({ memory }: MemorySourcePreviewProps) {
  const hasPreview = memory.content_preview && memory.content_preview.length > 0;
  return (
    <div data-testid="memory-source-preview" className="space-y-2 rounded border p-3">
      <div className="grid grid-cols-2 gap-2 text-sm">
        <div>
          <span className="text-xs font-medium text-gray-500">Source Type：</span>
          <span className="font-mono">{memory.source_type}</span>
        </div>
        <div>
          <span className="text-xs font-medium text-gray-500">Source Ref：</span>
          <span className="font-mono">{memory.source_ref}</span>
        </div>
      </div>
      <div>
        <div className="mb-1 text-xs font-medium text-gray-500">Content Preview</div>
        {hasPreview ? (
          <pre
            data-testid="memory-content-preview"
            className="whitespace-pre-wrap rounded bg-gray-50 p-2 text-xs"
          >
            {memory.content_preview}
          </pre>
        ) : (
          <div
            data-testid="memory-preview-disabled"
            className="rounded bg-gray-100 p-2 text-xs italic text-gray-500"
          >
            Preview 已禁用（CONSOLE_API_PREVIEW=false；启用后由后端 MaybeRedactPreview 透传原始内容）
          </div>
        )}
      </div>
    </div>
  );
}
