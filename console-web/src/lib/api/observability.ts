// task-7.2 §5.3 lib/api/observability.ts — Zod schemas + fetch wrappers。
//
// PR-D (v0.8 2026-05-27 ADR-021): EventsFilter 加 event_type；
// ObservabilityEventSchema 允 optional payload_json (Core memory.* event bridge 携带
// {op, memory_id, actor, ...}；BFF 透传不重 schema)。
import { z } from "zod";
import { apiFetch } from "./_fetch";

// ObservabilityEvent — 镜像 contractv1.ObservabilityEvent must-have 字段。
// （task-3.2 lib/api/sse.ts 已有同款 schema；本 task 复用而不重复定义 — 简化：直接定义）
export const ObservabilityEventSchema = z.object({
  event_id: z.string(),
  event_type: z.string(),
  severity: z.string(),
  source: z.string(),
  message: z.string(),
  timestamp: z.string(),
  trace_id: z.string().nullable().optional(),
  job_id: z.string().nullable().optional(),
  // payload_json — ADR-021 memory.* 桥接事件附 {op, memory_id, actor, ...}
  // schema 不约束键名 (Core 端 PR #100 演进自由)；前端按字段惯例读 + 兜底解析。
  payload_json: z.record(z.unknown()).nullable().optional(),
});
export type ObservabilityEvent = z.infer<typeof ObservabilityEventSchema>;

// ChainSummary — 单链路 summary
export const ChainSummarySchema = z.object({
  recent_events: z.array(ObservabilityEventSchema),
  error_count: z.number().int().nonnegative(),
  average_millis: z.number().nonnegative(),
  sample_count: z.number().int().nonnegative(),
});
export type ChainSummary = z.infer<typeof ChainSummarySchema>;

export const AggregatedViewSchema = z.object({
  chains: z.record(ChainSummarySchema),
});
export type AggregatedView = z.infer<typeof AggregatedViewSchema>;

// Drilldown — RetrievalTrace / Citation / SourceChunk / IndexJob 复合（v1.0 简化用 unknown）
export const DrilldownResultSchema = z.object({
  trace: z.unknown().nullable().optional(),
  job: z.unknown().nullable().optional(),
  citations: z.array(z.record(z.unknown())).optional(),
  source_chunks: z.array(z.record(z.unknown())).optional(),
  missing: z.array(z.string()).optional(),
});
export type DrilldownResult = z.infer<typeof DrilldownResultSchema>;

export interface DrilldownRequest {
  trace_id?: string;
  job_id?: string;
  query_id?: string;
  citation_id?: string;
}

export interface EventsFilter {
  source?: string;
  severity?: string;
  // event_type "foo.bar" 严格等；"foo.*" 前缀 (PR-D ADR-021)
  event_type?: string;
  since?: string;
  limit?: number;
}

/** GET /api/v1/observability/aggregated — 5 链路聚合 snapshot。 */
export async function getAggregated(): Promise<AggregatedView> {
  return apiFetch("/observability/aggregated", AggregatedViewSchema);
}

/** GET /api/v1/observability/events — 按 filter 查历史 rolling buffer。 */
export async function listEvents(filter?: EventsFilter): Promise<ObservabilityEvent[]> {
  const params = new URLSearchParams();
  if (filter?.source) params.set("source", filter.source);
  if (filter?.severity) params.set("severity", filter.severity);
  if (filter?.event_type) params.set("event_type", filter.event_type);
  if (filter?.since) params.set("since", filter.since);
  if (filter?.limit !== undefined) params.set("limit", String(filter.limit));
  const qs = params.toString();
  const path = qs ? `/observability/events?${qs}` : `/observability/events`;
  return apiFetch(path, z.array(ObservabilityEventSchema));
}

/** POST /api/v1/observability/drilldown — 回答 → trace 下钻聚合。 */
export async function drilldown(req: DrilldownRequest): Promise<DrilldownResult> {
  return apiFetch("/observability/drilldown", DrilldownResultSchema, {
    method: "POST",
    body: req,
  });
}
