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

const INITIAL_BACKOFF_MS = 1000;
const MAX_BACKOFF_MS = 30_000;

/** 订阅 SSE 流。返回 unsubscribe 函数（caller useEffect cleanup 调）。
 *  非法事件（schema fail）→ console.warn + drop（fail-closed 不污染 UI）。
 *  连接错误 → onError + 自动 reconnect（1s/2s/4s/cap 30s 指数退避）。 */
export function subscribeSSE(handler: SSEHandler, onError?: (err: Error) => void): () => void {
  let es: EventSource | null = null;
  let backoff = INITIAL_BACKOFF_MS;
  let stopped = false;
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null;

  function connect() {
    if (stopped) return;
    if (typeof EventSource === "undefined") {
      // SSR / 测试环境无 EventSource — 静默跳过（caller useEffect 浏览器内重跑）
      return;
    }
    const url = `${API_BASE}/api/v1/events`;
    es = new EventSource(url, { withCredentials: true });

    es.onopen = () => {
      backoff = INITIAL_BACKOFF_MS;
    };

    es.onmessage = (e) => {
      let data: unknown;
      try {
        data = JSON.parse(e.data);
      } catch (err) {
        console.warn("[sse] JSON parse failed, drop event", err);
        return;
      }
      const parsed = ObservabilityEventSchema.safeParse(data);
      if (parsed.success) {
        handler(parsed.data);
      } else {
        console.warn("[sse] schema validation failed, drop event", parsed.error.message);
      }
    };

    es.onerror = () => {
      onError?.(new Error("SSE connection error"));
      es?.close();
      es = null;
      if (!stopped) {
        const delay = backoff;
        backoff = Math.min(backoff * 2, MAX_BACKOFF_MS);
        reconnectTimer = setTimeout(connect, delay);
      }
    };
  }

  connect();

  return () => {
    stopped = true;
    if (reconnectTimer) clearTimeout(reconnectTimer);
    es?.close();
    es = null;
  };
}
