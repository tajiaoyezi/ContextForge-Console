// task-3.2 §5.3 共享组件：破坏性操作二次确认 modal（复用 task-2.1
// ConfirmMiddleware 双因子语义；客户端只是 UX dialog，真双因子由 lib/api
// apiFetch confirm:true 注入 X-Confirm/?confirm=true）。
export interface ConfirmDialogProps {
  open: boolean;
  title: string;
  body: string;
  onConfirm: () => void;
  onCancel: () => void;
}

export function ConfirmDialog({ open, title, body, onConfirm, onCancel }: ConfirmDialogProps) {
  // RED 占位：GREEN 阶段填 modal + Tailwind portal
  if (!open) return null;
  return (
    <div data-testid="confirm-dialog">
      <h3>{title}</h3>
      <p>{body}</p>
      <button onClick={onCancel} data-testid="confirm-dialog-cancel">
        取消
      </button>
      <button onClick={onConfirm} data-testid="confirm-dialog-confirm">
        确认
      </button>
    </div>
  );
}
