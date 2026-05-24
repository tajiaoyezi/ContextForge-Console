// task-6.1 §5.3 <TriggerEvalForm>：RHF + Zod EvalRunCreateSchema 表单。
"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { EvalRunCreateSchema, type EvalRunCreate } from "@/lib/api/eval";

export interface TriggerEvalFormProps {
  onSubmit: (req: EvalRunCreate) => void | Promise<void>;
  isPending?: boolean;
}

export function TriggerEvalForm({ onSubmit, isPending }: TriggerEvalFormProps) {
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<EvalRunCreate>({
    resolver: zodResolver(EvalRunCreateSchema),
    defaultValues: {
      workspace_id: "",
      config_snapshot: {},
    },
  });

  return (
    <form
      onSubmit={handleSubmit((v) => onSubmit(v))}
      className="space-y-3 rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] p-3.5"
      data-testid="trigger-eval-form"
    >
      <h2 className="text-[12px] font-medium text-[var(--fg-1)]">触发评测运行</h2>
      <div>
        <label htmlFor="ws" className="mb-1 block text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]">
          工作区 ID
        </label>
        <input
          id="ws"
          type="text"
          className="mono mt-1 w-full rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-0)] px-2 py-1 text-[12px] text-[var(--fg-1)] placeholder:text-[var(--fg-4)] focus:border-[var(--line-focus)] focus:outline-none"
          placeholder="ws-mock-1"
          {...register("workspace_id")}
        />
        {errors.workspace_id ? (
          <p className="mt-1 text-[11px] text-[var(--err)]">{errors.workspace_id.message}</p>
        ) : null}
      </div>
      <div>
        <label htmlFor="dataset" className="mb-1 block text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]">
          数据集引用（可选）
        </label>
        <input
          id="dataset"
          type="text"
          className="mono mt-1 w-full rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-0)] px-2 py-1 text-[12px] text-[var(--fg-1)] placeholder:text-[var(--fg-4)] focus:border-[var(--line-focus)] focus:outline-none"
          placeholder="suite-smoke / 留空"
          {...register("dataset_ref")}
        />
      </div>
      <button
        type="submit"
        disabled={isPending}
        className="w-full rounded-[var(--radius)] bg-[var(--accent)] px-3 py-1.5 text-[12px] font-medium text-[var(--accent-fg)] transition-colors hover:bg-[var(--accent-hi)] disabled:opacity-50"
        data-testid="trigger-eval-submit"
      >
        {isPending ? "提交中..." : "触发"}
      </button>
    </form>
  );
}
