// task-3.2 §5.3 共享组件：破坏性操作二次确认 modal（复用 task-2.1
// ConfirmMiddleware 双因子语义；客户端只是 UX dialog，真双因子由 lib/api
// apiFetch confirm:true 注入 X-Confirm/?confirm=true）。
"use client";

export interface ConfirmDialogProps {
  open: boolean;
  title: string;
  body: string;
  onConfirm: () => void;
  onCancel: () => void;
}

export function ConfirmDialog({ open, title, body, onConfirm, onCancel }: ConfirmDialogProps) {
  if (!open) return null;
  return (
    <div
      data-testid="confirm-dialog"
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm"
      onClick={onCancel}
    >
      <div
        className="w-full max-w-md rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] p-5 text-[var(--fg-1)] shadow-[var(--shadow-overlay)]"
        onClick={(e) => e.stopPropagation()}
      >
        <h3 className="mb-2 text-[14px] font-semibold text-[var(--fg-1)]">{title}</h3>
        <p className="mb-4 text-[13px] text-[var(--fg-3)]">{body}</p>
        <div className="flex justify-end gap-2">
          <button
            type="button"
            onClick={onCancel}
            data-testid="confirm-dialog-cancel"
            className="rounded-[var(--radius)] border border-[var(--line-1)] bg-transparent px-4 py-1.5 text-[12px] text-[var(--fg-2)] hover:bg-[var(--bg-2)]"
          >
            取消
          </button>
          <button
            type="button"
            onClick={onConfirm}
            data-testid="confirm-dialog-confirm"
            className="rounded-[var(--radius)] bg-[var(--err)] px-4 py-1.5 text-[12px] font-medium text-[var(--fg-1)] hover:opacity-90"
          >
            确认
          </button>
        </div>
      </div>
    </div>
  );
}
