// task-3.2 §5.3 lib/api/sse.ts — EventSource 客户端 + Zod fail-closed +
// reconnect-on-error（exponential backoff cap 30s）。消费 task-2.2 SSE Hub
// /api/v1/events 推的 contractv1.ObservabilityEvent。
import { z } from "zod";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";

export const ObservabilityEventSchema = z.object({
  event_id: z.string(),
  event_type: z.string(),
  severity: z.string(),
  source: z.string(),
  message: z.string(),
  timestamp: z.string(),
  trace_id: z.string().nullable(),
  job_id: z.string().nullable(),
});
export type ObservabilityEvent = z.infer<typeof ObservabilityEventSchema>;

export type SSEHandler = (evt: ObservabilityEvent) => void;

/** 订阅 SSE 流。返回 unsubscribe 函数（caller useEffect cleanup 调）。
 *  非法事件（schema fail）→ console.warn + drop（fail-closed 不污染 UI）。
 *  连接错误 → onError + 自动 reconnect（1s/2s/4s/cap 30s 指数退避）。 */
export function subscribeSSE(handler: SSEHandler, onError?: (err: Error) => void): () => void {
  // RED 占位：GREEN 阶段填 EventSource + onmessage + onerror reconnect
  void handler;
  void onError;
  void API_BASE;
  return () => {
    // noop unsubscribe
  };
}
