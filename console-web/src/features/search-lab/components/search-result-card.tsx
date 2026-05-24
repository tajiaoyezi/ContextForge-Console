// task-4.1 §5.3 <SearchResultCard>：单条 SearchResult 渲染。
// v1.0 redesign (PR #69)：视觉用 design tokens；data-testid + 字段保不变保 TEST-4.1.3 契约。
import Link from "next/link";
import { ArrowRight } from "lucide-react";
import type { SearchResult } from "@/lib/api/search";
import { Badge } from "@/components/ui/badge";
import { ScoreBadge } from "./score-badge";
import { SourceChunkPreview } from "./source-chunk-preview";
import { CitationLink } from "./citation-link";
import { RerankRankBadge } from "./rerank-rank-badge";

export interface SearchResultCardProps {
  result: SearchResult;
}

export function SearchResultCard({ result }: SearchResultCardProps) {
  return (
    <article
      id={result.chunk_id}
      className="flex flex-col gap-2 rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] p-3 transition-colors hover:border-[var(--line-2)]"
      data-testid="search-result-card"
    >
      <header className="flex items-baseline justify-between gap-3">
        <h3 className="mono truncate text-[13px] font-medium text-[var(--fg-1)]">
          {result.source_file_path}
        </h3>
        <Badge tone="outline" className="uppercase">
          {result.source_file_type}
        </Badge>
      </header>

      <div className="flex flex-wrap items-center gap-2.5 text-[11px] text-[var(--fg-3)]">
        <ScoreBadge score={result.score} />
        <RerankRankBadge
          before={result.rank_before_rerank}
          after={result.rank_after_rerank}
        />
        <span className="mono">method: {result.retrieval_method}</span>
        <span className="mono">
          lines {result.line_start}-{result.line_end}
        </span>
        <Link
          href={`/search-lab/trace/${encodeURIComponent(result.query_id)}`}
          className="ml-auto flex items-center gap-1 text-[var(--accent)] hover:text-[var(--accent-hi)]"
          data-testid="trace-link"
        >
          retrieval trace
          <ArrowRight size={11} />
        </Link>
      </div>

      <SourceChunkPreview
        chunkText={result.chunk_text_preview}
        lineStart={result.line_start}
        lineEnd={result.line_end}
      />

      {result.citation ? <CitationLink citation={result.citation} /> : null}
      {result.reason ? (
        <p className="text-[11px] italic text-[var(--fg-4)]">{result.reason}</p>
      ) : null}
    </article>
  );
}
