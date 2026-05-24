// task-4.1 §5.3 SearchLabPage：核心 happy path 主页。
// v1.0 redesign (PR #69): 重做 layout 用 design tokens
//   - PageHead: title + sub + Compare/History 副 CTA (stub)
//   - Grid: 360px config sidebar + 1fr result area
//   - Result 区: success → list (with 虚拟滚动 threshold) / error → ErrorBanner with kind 分类 / idle → 空态引导
"use client";

import { useMemo } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation } from "@tanstack/react-query";
import { GitBranch, History, SearchX, Timer, Wifi } from "lucide-react";

import {
  SearchRequestSchema,
  searchQuery,
  type SearchRequest,
  type SearchResult,
} from "@/lib/api/search";
import { SchemaValidationError } from "@/lib/api/_fetch";
import { Button } from "@/components/ui/button";
import { SearchQueryInput } from "./components/search-query-input";
import { SearchResultCard } from "./components/search-result-card";
import { VirtualResultList } from "./components/virtual-result-list";

// task-4.2 §3 In Scope：top_k > 50 时启用虚拟滚动（R6 内存压力缓解）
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
    <div
      className="-m-6 flex h-[calc(100vh-3rem)] flex-col"
      data-testid="search-lab-page"
    >
      {/* PageHead */}
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="text-[15px] font-semibold leading-tight">Search Lab</h1>
          <p className="text-[11px] text-[var(--fg-3)]">
            单 query 召回排查 — 输入 query 看 top-k / score / citation / chunk preview
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="ghost" size="sm" disabled title="待 PR 后续">
            <GitBranch size={13} /> Compare methods
          </Button>
          <Button variant="ghost" size="sm" disabled title="待 PR 后续">
            <History size={13} /> History
          </Button>
        </div>
      </header>

      {/* Body grid: 360px sidebar + 1fr results */}
      <div
        className="grid min-h-0 flex-1 overflow-hidden"
        style={{ gridTemplateColumns: "360px 1fr" }}
      >
        {/* Config sidebar */}
        <aside className="scroll-y border-r border-[var(--line-1)] bg-[var(--bg-1)] p-3.5">
          <SearchQueryInput
            register={register}
            errors={errors}
            onSubmit={onSubmit}
            isLoading={mutation.isPending}
          />
        </aside>

        {/* Results area */}
        <section className="scroll-y p-4" data-testid="search-results-area">
          {mutation.isError ? <ErrorBanner error={mutation.error} /> : null}

          {mutation.isSuccess && sortedResults.length === 0 ? (
            <EmptyResults />
          ) : null}

          {mutation.isSuccess && sortedResults.length > 0 ? (
            <section data-testid="search-results">
              <div className="mb-2 flex items-center justify-between">
                <h2 className="text-[12px] font-medium text-[var(--fg-2)]">
                  返 <span className="num">{sortedResults.length}</span> 条结果（按 score 降序）
                </h2>
                {sortedResults.length > VIRTUAL_SCROLL_THRESHOLD ? (
                  <span className="text-[11px] text-[var(--fg-4)]">
                    — 虚拟滚动（R6 内存缓解）
                  </span>
                ) : null}
              </div>
              {sortedResults.length > VIRTUAL_SCROLL_THRESHOLD ? (
                <VirtualResultList results={sortedResults} />
              ) : (
                <ol className="flex flex-col gap-2">
                  {sortedResults.map((r) => (
                    <li key={r.result_id}>
                      <SearchResultCard result={r} />
                    </li>
                  ))}
                </ol>
              )}
            </section>
          ) : null}

          {!mutation.isPending &&
          !mutation.isError &&
          !mutation.isSuccess ? (
            <IdleHint />
          ) : null}
        </section>
      </div>
    </div>
  );
}

/** ErrorBanner — 失败诊断分类（PRD §User Flow / D1 单一边界后侧的常见错误）*/
function ErrorBanner({ error }: { error: Error }) {
  let kind: "schema" | "timeout" | "bad-gateway" | "other" = "other";
  let Icon = SearchX;
  const detail = error.message;
  if (error instanceof SchemaValidationError) {
    kind = "schema";
    Icon = SearchX;
  } else if (/504|timeout/i.test(detail)) {
    kind = "timeout";
    Icon = Timer;
  } else if (/502|core/i.test(detail)) {
    kind = "bad-gateway";
    Icon = Wifi;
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
      role="alert"
      data-testid="search-error"
      className="flex items-start gap-2.5 rounded-[var(--radius-md)] border border-[var(--err)] bg-[var(--err-soft)] p-3 text-[12.5px] text-[var(--fg-1)]"
    >
      <Icon size={16} className="mt-0.5 shrink-0 text-[var(--err)]" />
      <div className="flex-1 leading-relaxed">{msg}</div>
    </div>
  );
}

function EmptyResults() {
  return (
    <div className="grid h-full place-items-center text-center">
      <div className="max-w-sm space-y-2">
        <SearchX size={32} className="mx-auto text-[var(--fg-4)]" />
        <p className="text-[13px] font-medium text-[var(--fg-2)]">无召回结果</p>
        <p className="text-[12px] text-[var(--fg-3)]">
          建议调整 query、增加 top_k、切换 retrieval_method，或检查 workspace 索引是否完成。
        </p>
      </div>
    </div>
  );
}

function IdleHint() {
  return (
    <div className="grid h-full place-items-center text-center">
      <div className="max-w-sm space-y-1.5">
        <p className="text-[13px] text-[var(--fg-2)]">输入 query 开始召回调试</p>
        <p className="mono text-[11px] text-[var(--fg-4)]">⌘↩ 提交查询</p>
      </div>
    </div>
  );
}
