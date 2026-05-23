// task-4.1 §5.3 <CitationLink>：citation_id → source_file_path:line_start-line_end 链。
// v1.0 兜底 anchor 跳同页（完整 source file 详情页留 v1.x）。
import type { Citation } from "@/lib/api/search";

export interface CitationLinkProps {
  citation: Citation;
}

export function CitationLink({ citation }: CitationLinkProps) {
  return (
    <a
      href={`#${citation.chunk_id}`}
      className="inline-flex items-center gap-1 text-xs text-blue-700 underline hover:text-blue-900"
      data-testid="citation-link"
    >
      <span>{citation.source_file_path}</span>
      <span>:</span>
      <span>
        {citation.line_start}-{citation.line_end}
      </span>
      <span className="ml-1 text-gray-500">(conf {citation.confidence.toFixed(2)})</span>
    </a>
  );
}
