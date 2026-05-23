// task-4.1 §5.3 <SearchQueryInput>：query textarea + retrieval_method radio +
// top_k slider + workspace_id input + agent_scope optional input。
//
// 字段 mapping by RHF register；form 校验由父 <SearchLabPage> 的 zodResolver 拦截。
import type { UseFormRegister, FieldErrors } from "react-hook-form";
import type { SearchRequest } from "@/lib/api/search";

export interface SearchQueryInputProps {
  register: UseFormRegister<SearchRequest>;
  errors: FieldErrors<SearchRequest>;
  onSubmit: () => void;
  isLoading: boolean;
}

export function SearchQueryInput({ register, errors, onSubmit, isLoading }: SearchQueryInputProps) {
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit();
      }}
      className="space-y-3 rounded-lg border border-gray-200 bg-white p-4"
      data-testid="search-query-input"
    >
      <div>
        <label htmlFor="query" className="block text-xs font-medium text-gray-700">
          Query
        </label>
        <textarea
          id="query"
          rows={3}
          className="mt-1 w-full rounded border border-gray-300 px-2 py-1 font-mono text-sm shadow-sm focus:border-blue-500 focus:outline-none"
          placeholder="为什么 XXX 搜不到 / 或检索关键词"
          {...register("query")}
        />
        {errors.query ? (
          <p className="mt-1 text-xs text-red-600" role="alert">
            {errors.query.message}
          </p>
        ) : null}
      </div>

      <div className="grid grid-cols-2 gap-3">
        <div>
          <label htmlFor="workspace_id" className="block text-xs font-medium text-gray-700">
            Workspace ID
          </label>
          <input
            id="workspace_id"
            type="text"
            className="mt-1 w-full rounded border border-gray-300 px-2 py-1 text-sm shadow-sm focus:border-blue-500 focus:outline-none"
            placeholder="ws-mock-1"
            {...register("workspace_id")}
          />
          {errors.workspace_id ? (
            <p className="mt-1 text-xs text-red-600">{errors.workspace_id.message}</p>
          ) : null}
        </div>
        <div>
          <label htmlFor="agent_scope" className="block text-xs font-medium text-gray-700">
            Agent Scope (可选)
          </label>
          <input
            id="agent_scope"
            type="text"
            className="mt-1 w-full rounded border border-gray-300 px-2 py-1 text-sm shadow-sm focus:border-blue-500 focus:outline-none"
            placeholder="agent-id / session / project / global"
            {...register("agent_scope")}
          />
        </div>
      </div>

      <fieldset>
        <legend className="block text-xs font-medium text-gray-700">Retrieval Method</legend>
        <div className="mt-1 flex gap-4">
          {(["vector", "keyword", "hybrid"] as const).map((m) => (
            <label key={m} className="inline-flex items-center gap-1.5 text-sm">
              <input type="radio" value={m} {...register("retrieval_method")} />
              <span>{m}</span>
            </label>
          ))}
        </div>
      </fieldset>

      <div>
        <label htmlFor="top_k" className="block text-xs font-medium text-gray-700">
          Top K: between 1 and 50
        </label>
        <input
          id="top_k"
          type="number"
          min={1}
          max={50}
          step={1}
          className="mt-1 w-24 rounded border border-gray-300 px-2 py-1 text-sm shadow-sm focus:border-blue-500 focus:outline-none"
          {...register("top_k", { valueAsNumber: true })}
        />
      </div>

      <button
        type="submit"
        disabled={isLoading}
        className="rounded bg-blue-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-blue-700 disabled:cursor-not-allowed disabled:bg-blue-300"
        data-testid="search-submit"
      >
        {isLoading ? "搜索中..." : "搜索"}
      </button>
    </form>
  );
}
