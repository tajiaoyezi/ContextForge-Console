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
      className="space-y-3 rounded-lg border border-gray-200 bg-white p-4"
      data-testid="trigger-eval-form"
    >
      <h2 className="text-sm font-medium">触发评测运行</h2>
      <div>
        <label htmlFor="ws" className="block text-xs font-medium text-gray-700">
          工作区 ID
        </label>
        <input
          id="ws"
          type="text"
          className="mt-1 w-full rounded border border-gray-300 px-2 py-1 text-sm"
          placeholder="ws-mock-1"
          {...register("workspace_id")}
        />
        {errors.workspace_id ? (
          <p className="mt-1 text-xs text-red-600">{errors.workspace_id.message}</p>
        ) : null}
      </div>
      <div>
        <label htmlFor="dataset" className="block text-xs font-medium text-gray-700">
          数据集引用（可选）
        </label>
        <input
          id="dataset"
          type="text"
          className="mt-1 w-full rounded border border-gray-300 px-2 py-1 text-sm"
          placeholder="suite-smoke / 留空"
          {...register("dataset_ref")}
        />
      </div>
      <button
        type="submit"
        disabled={isPending}
        className="rounded bg-blue-600 px-3 py-1.5 text-sm font-medium text-white disabled:bg-blue-300"
        data-testid="trigger-eval-submit"
      >
        {isPending ? "提交中..." : "触发"}
      </button>
    </form>
  );
}
