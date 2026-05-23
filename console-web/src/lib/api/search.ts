// task-4.1 §5.3 lib/api/search.ts —— Zod schema + fetch wrapper（D1：前端不直连
// Core，经 /api/v1/search BFF；D5：preview disabled 时 chunk_text_preview 由后端
// 清空，前端按字段 "" 视为占位渲染）。
//
// schema fail-closed：缺 must-have 字段 → apiFetch SchemaValidationError throw，
// caller UI 显 "Schema 校验失败"，避免 Core 字段漂移污染 UI（PRD §字段分级 R7 配套）。
import { z } from "zod";
import { apiFetch } from "./_fetch";

// CitationSchema 镜像 contractv1.Citation must-have 字段（PRD §Technical Approach）
export const CitationSchema = z.object({
  citation_id: z.string(),
  source_file_path: z.string(),
  chunk_id: z.string(),
  line_start: z.number().int().nonnegative(),
  line_end: z.number().int().nonnegative(),
  confidence: z.number().min(0).max(1),
});
export type Citation = z.infer<typeof CitationSchema>;

// SearchResultSchema 镜像 contractv1.SearchResult must-have 字段（rank_after_rerank
// 用 nullable — 未 rerank 场景；citation 单条 v1.0 / 多 citation 留 v1.x）
export const SearchResultSchema = z.object({
  result_id: z.string(),
  query_id: z.string(),
  workspace_id: z.string(),
  source_file_path: z.string(),
  source_file_type: z.string(),
  chunk_id: z.string(),
  chunk_text_preview: z.string(), // preview disabled 时由后端清为 ""
  line_start: z.number().int().nonnegative(),
  line_end: z.number().int().nonnegative(),
  score: z.number(),
  rank_before_rerank: z.number().int(),
  rank_after_rerank: z.number().int().nullable(),
  retrieval_method: z.string(),
  reason: z.string().nullable(),
  citation: CitationSchema.nullable(),
});
export type SearchResult = z.infer<typeof SearchResultSchema>;

// SearchRequestSchema 镜像 contractv1.SearchRequest must-have 字段
export const SearchRequestSchema = z.object({
  query: z.string().min(1, "请输入 query").max(2048),
  workspace_id: z.string().min(1, "请选择 workspace"),
  agent_scope: z.string().optional(),
  retrieval_method: z.enum(["vector", "keyword", "hybrid"]),
  top_k: z.number().int().min(1).max(2000).default(10),
  config_snapshot: z.record(z.unknown()).default({}),
});
export type SearchRequest = z.infer<typeof SearchRequestSchema>;

/** POST /api/v1/search — 检索（D1 经 BFF；fail-closed schema 不匹配 → throw）。 */
export async function searchQuery(req: SearchRequest): Promise<SearchResult[]> {
  return apiFetch("/search", z.array(SearchResultSchema), {
    method: "POST",
    body: req,
  });
}

// task-4.2 §5.3 RetrievalTraceSchema 镜像 contractv1.RetrievalTrace must-have 字段。
// scope_filter_result Core v1.0 提供 string 表达（contractv1）；v1.x 切 struct 时改 union → object。
export const RetrievalTraceSchema = z.object({
  trace_id: z.string(),
  query: z.string(),
  expanded_query: z.string().nullable(),
  candidate_generation_steps: z.array(z.string()),
  lexical_candidates_count: z.number().int().nonnegative(),
  vector_candidates_count: z.number().int().nonnegative(),
  rerank_steps: z.array(z.string()),
  scope_filter_result: z.union([z.string(), z.record(z.unknown())]),
  final_context_count: z.number().int().nonnegative(),
});
export type RetrievalTrace = z.infer<typeof RetrievalTraceSchema>;

/** GET /api/v1/search/:query_id/trace — 单 query 完整 trace（task-4.2 §5.3）。 */
export async function getRetrievalTrace(queryID: string): Promise<RetrievalTrace> {
  return apiFetch(`/search/${encodeURIComponent(queryID)}/trace`, RetrievalTraceSchema);
}
