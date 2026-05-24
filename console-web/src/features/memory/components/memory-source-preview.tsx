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
    <div data-testid="memory-source-preview" className="space-y-2 rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] p-3">
      <div className="grid grid-cols-2 gap-2 text-[12px]">
        <div>
          <span className="text-[11px] font-medium text-[var(--fg-4)]">来源类型：</span>
          <span className="mono text-[var(--fg-1)]">{memory.source_type}</span>
        </div>
        <div>
          <span className="text-[11px] font-medium text-[var(--fg-4)]">来源引用：</span>
          <span className="mono text-[var(--fg-1)]">{memory.source_ref}</span>
        </div>
      </div>
      <div>
        <div className="mb-1 text-[11px] font-medium text-[var(--fg-4)]">内容预览</div>
        {hasPreview ? (
          <pre
            data-testid="memory-content-preview"
            className="mono whitespace-pre-wrap rounded-[var(--radius-sm)] border border-[var(--line-1)] bg-[var(--bg-inset)] p-2 text-[11px] text-[var(--fg-1)]"
          >
            {memory.content_preview}
          </pre>
        ) : (
          <div
            data-testid="memory-preview-disabled"
            className="rounded-[var(--radius-sm)] border border-[var(--line-1)] bg-[var(--bg-2)] p-2 text-[11px] italic text-[var(--fg-4)]"
          >
            预览已禁用（CONSOLE_API_PREVIEW=false；启用后由后端 MaybeRedactPreview 透传原始内容）
          </div>
        )}
      </div>
    </div>
  );
}
