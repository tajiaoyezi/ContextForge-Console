// task-4.1 §5.3 <SearchResultCard>：单条 SearchResult 渲染（score badge / source
// file 高亮 / chunk preview / citation 链 / reason）。
import type { SearchResult } from "@/lib/api/search";
import { ScoreBadge } from "./score-badge";
import { SourceChunkPreview } from "./source-chunk-preview";
import { CitationLink } from "./citation-link";

export interface SearchResultCardProps {
  result: SearchResult;
}

export function SearchResultCard({ result }: SearchResultCardProps) {
  return (
    <article
      id={result.chunk_id}
      className="space-y-2 rounded-lg border border-gray-200 bg-white p-4 shadow-sm"
      data-testid="search-result-card"
    >
      <header className="flex items-baseline justify-between gap-3">
        <h3 className="truncate font-mono text-sm font-medium text-gray-900">
          {result.source_file_path}
        </h3>
        <span className="rounded bg-gray-100 px-1.5 py-0.5 text-[10px] font-medium uppercase text-gray-600">
          {result.source_file_type}
        </span>
      </header>
      <div className="flex items-center gap-3 text-xs text-gray-600">
        <ScoreBadge score={result.score} />
        <span>
          rank {result.rank_before_rerank}
          {result.rank_after_rerank !== null && result.rank_after_rerank !== result.rank_before_rerank ? (
            <> → {result.rank_after_rerank}</>
          ) : null}
        </span>
        <span>method: {result.retrieval_method}</span>
        <span>
          lines {result.line_start}-{result.line_end}
        </span>
      </div>
      <SourceChunkPreview
        chunkText={result.chunk_text_preview}
        lineStart={result.line_start}
        lineEnd={result.line_end}
      />
      {result.citation ? <CitationLink citation={result.citation} /> : null}
      {result.reason ? <p className="text-xs italic text-gray-500">{result.reason}</p> : null}
    </article>
  );
}
