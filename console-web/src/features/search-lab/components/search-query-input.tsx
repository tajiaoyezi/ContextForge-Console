// task-4.1 §5.3 <SearchQueryInput>：query textarea + retrieval_method + top_k + workspace_id + agent_scope。
// v1.0 redesign (PR #69): 视觉重做用 design tokens；label / input id / submit button text 保不变保 TEST-4.1.1 / 4.1.1d 契约。
"use client";

import type { UseFormRegister, FieldErrors } from "react-hook-form";
import { Zap } from "lucide-react";
import type { SearchRequest } from "@/lib/api/search";
import { Button } from "@/components/ui/button";
import { Input, Textarea } from "@/components/ui/input";

export interface SearchQueryInputProps {
  register: UseFormRegister<SearchRequest>;
  errors: FieldErrors<SearchRequest>;
  onSubmit: () => void;
  isLoading: boolean;
}

const METHODS = ["vector", "keyword", "hybrid"] as const;

export function SearchQueryInput({
  register,
  errors,
  onSubmit,
  isLoading,
}: SearchQueryInputProps) {
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit();
      }}
      onKeyDown={(e) => {
        if ((e.metaKey || e.ctrlKey) && e.key === "Enter") onSubmit();
      }}
      className="flex flex-col gap-3"
      data-testid="search-query-input"
    >
      <div>
        <label
          htmlFor="query"
          className="mb-1 flex items-center justify-between text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]"
        >
          查询 query
          <span className="mono text-[10px] normal-case tracking-normal text-[var(--fg-4)]">
            · ⌘↩ 执行
          </span>
        </label>
        <Textarea
          id="query"
          rows={4}
          className="mono"
          placeholder="为什么 XXX 搜不到 / 或检索关键词"
          {...register("query")}
        />
        {errors.query ? (
          <p className="mt-1 text-[11px] text-[var(--err)]" role="alert">
            {errors.query.message}
          </p>
        ) : null}
      </div>

      <fieldset>
        <legend className="mb-1 text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]">
          检索方法 retrieval method
        </legend>
        <div className="flex rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-2)] p-0.5">
          {METHODS.map((m) => (
            <label
              key={m}
              className="relative flex flex-1 cursor-pointer items-center justify-center"
            >
              <input
                type="radio"
                value={m}
                {...register("retrieval_method")}
                className="peer sr-only"
              />
              <span className="w-full rounded-[var(--radius-sm)] py-1 text-center text-[12px] capitalize text-[var(--fg-3)] peer-checked:border peer-checked:border-[var(--line-1)] peer-checked:bg-[var(--bg-1)] peer-checked:text-[var(--fg-1)]">
                {m}
              </span>
            </label>
          ))}
        </div>
      </fieldset>

      <div className="grid grid-cols-2 gap-2.5">
        <div>
          <label
            htmlFor="top_k"
            className="mb-1 block text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]"
          >
            top_k
          </label>
          <Input
            id="top_k"
            type="number"
            min={1}
            max={50}
            step={1}
            className="mono"
            {...register("top_k", { valueAsNumber: true })}
          />
        </div>
        <div>
          <label
            htmlFor="workspace_id"
            className="mb-1 block text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]"
          >
            工作区 workspace
          </label>
          <Input
            id="workspace_id"
            className="mono"
            placeholder="ws-mock-1"
            {...register("workspace_id")}
          />
          {errors.workspace_id ? (
            <p className="mt-1 text-[11px] text-[var(--err)]">
              {errors.workspace_id.message}
            </p>
          ) : null}
        </div>
      </div>

      <div>
        <label
          htmlFor="agent_scope"
          className="mb-1 block text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]"
        >
          代理范围 agent scope <span className="text-[var(--fg-4)] normal-case">(可选)</span>
        </label>
        <Input
          id="agent_scope"
          className="mono"
          placeholder="agent-id / session / project / global"
          {...register("agent_scope")}
        />
      </div>

      <Button
        type="submit"
        variant="primary"
        disabled={isLoading}
        data-testid="search-submit"
        className="mt-1"
      >
        <Zap size={13} />
        {isLoading ? "搜索中..." : "搜索"}
      </Button>
    </form>
  );
}
