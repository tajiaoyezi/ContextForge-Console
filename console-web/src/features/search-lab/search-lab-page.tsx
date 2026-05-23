// task-4.1 §5.3 SearchLabPage：core happy path 主页。
//
//   - RHF + zodResolver 校验 SearchRequest
//   - useMutation(searchQuery) 提交；按 score 降序渲染结果卡片列表
//   - error 态：504/502/SchemaValidationError 分别给诊断信息（PRD §User Flow 失败诊断分类）
//   - 默认 retrieval_method=hybrid / top_k=10（PRD §User Flow 主流程）
"use client";

import { useMemo } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation } from "@tanstack/react-query";
import {
  SearchRequestSchema,
  searchQuery,
  type SearchRequest,
  type SearchResult,
} from "@/lib/api/search";
import { SchemaValidationError } from "@/lib/api/_fetch";
import { SearchQueryInput } from "./components/search-query-input";
import { SearchResultCard } from "./components/search-result-card";
import { VirtualResultList } from "./components/virtual-result-list";

// task-4.2 §3 In Scope：top_k > 50 时启用虚拟滚动（R6 内存压力缓解）。
const VIRTUAL_SCROLL_THRESHOLD = 50;

export default function SearchLabPage() {
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<SearchRequest>({
    resolver: zodResolver(SearchRequestSchema),
    defaultValues: {
      query: "",
      workspace_id: "",
      agent_scope: "",
      retrieval_method: "hybrid",
      top_k: 10,
      config_snapshot: {},
    },
  });

  const mutation = useMutation<SearchResult[], Error, SearchRequest>({
    mutationFn: searchQuery,
  });

  const sortedResults = useMemo(() => {
    if (!mutation.data) return [];
    return [...mutation.data].sort((a, b) => b.score - a.score);
  }, [mutation.data]);

  const onSubmit = handleSubmit((values) => {
    mutation.mutate(values);
  });

  return (
    <main className="mx-auto max-w-5xl space-y-4 p-6" data-testid="search-lab-page">
      <header>
        <h1 className="text-xl font-semibold">Search Lab</h1>
        <p className="text-xs text-gray-600">
          单 query 召回排查 — 输入 query 与参数，看 top-k / score / citation / chunk preview。
        </p>
      </header>

      <SearchQueryInput
        register={register}
        errors={errors}
        onSubmit={onSubmit}
        isLoading={mutation.isPending}
      />

      {mutation.isError ? <ErrorBanner error={mutation.error} /> : null}

      {mutation.isSuccess ? (
        <section data-testid="search-results">
          <h2 className="mb-2 text-sm font-medium text-gray-700">
            返 {sortedResults.length} 条结果（按 score 降序）
            {sortedResults.length > VIRTUAL_SCROLL_THRESHOLD ? (
              <span className="ml-2 text-xs text-gray-500">— 虚拟滚动（R6 内存缓解）</span>
            ) : null}
          </h2>
          {sortedResults.length > VIRTUAL_SCROLL_THRESHOLD ? (
            <VirtualResultList results={sortedResults} />
          ) : (
            <ol className="space-y-3">
              {sortedResults.map((r) => (
                <li key={r.result_id}>
                  <SearchResultCard result={r} />
                </li>
              ))}
            </ol>
          )}
        </section>
      ) : null}
    </main>
  );
}

// ErrorBanner — 失败诊断分类（PRD §User Flow / D1 单一边界后侧的常见错误）。
function ErrorBanner({ error }: { error: Error }) {
  let kind: "schema" | "timeout" | "bad-gateway" | "other" = "other";
  let detail = error.message;
  if (error instanceof SchemaValidationError) {
    kind = "schema";
  } else if (/504|timeout/i.test(detail)) {
    kind = "timeout";
  } else if (/502|core/i.test(detail)) {
    kind = "bad-gateway";
  }
  const msg =
    kind === "schema"
      ? "Schema 校验失败 — Core 返字段漂移，数据可能不可信。请联系 Core 团队对齐 Contract v1。"
      : kind === "timeout"
        ? "BFF 超时（>5s）— Core 可能慢响应；查 Observability 错误日志 + trace_id。"
        : kind === "bad-gateway"
          ? "Core 报错 — 查 Observability 错误日志 + Core 离线状态。"
          : "检索失败：" + detail;
  return (
    <div
      className="rounded border border-red-300 bg-red-50 px-3 py-2 text-sm text-red-800"
      role="alert"
      data-testid="search-error"
    >
      {msg}
    </div>
  );
}
