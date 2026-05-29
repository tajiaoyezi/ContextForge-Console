// task-3.2 §5.3 共享 fetch wrapper：
//   - 统一注入 /api/v1 prefix（D1 BFF 边界，前端不直连 Core）
//   - credentials: 'include' 自动带 task-2.1 set 的 console_api_token cookie
//   - JSON 序列化 body + Content-Type
//   - 响应经 Zod schema 校验（fail-closed：schema 不匹配 → throw，避免 Core
//     字段漂移污染 UI）
//   - confirm:true → 自动注入 X-Confirm: yes header + ?confirm=true query
//     （task-2.1 ConfirmMiddleware 双因子；本 task PATCH config / cancelJob 用）
import type { z } from "zod";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";
const API_V1_PREFIX = "/api/v1";

export class SchemaValidationError extends Error {
  constructor(message: string, public cause?: unknown) {
    super(message);
    this.name = "SchemaValidationError";
  }
}

export interface ApiFetchOptions extends Omit<RequestInit, "body"> {
  body?: unknown;
  /** confirm:true → 注入 X-Confirm: yes header + ?confirm=true query（双因子） */
  confirm?: boolean;
}

function buildUrl(path: string, confirm?: boolean): string {
  let url = `${API_BASE}${API_V1_PREFIX}${path}`;
  if (confirm) {
    url += url.includes("?") ? "&confirm=true" : "?confirm=true";
  }
  return url;
}

function buildHeaders(headers: HeadersInit | undefined, confirm?: boolean): HeadersInit {
  const h: Record<string, string> = {
    "Content-Type": "application/json",
  };
  if (headers) {
    if (headers instanceof Headers) {
      headers.forEach((v, k) => {
        h[k] = v;
      });
    } else if (Array.isArray(headers)) {
      for (const [k, v] of headers) h[k] = v;
    } else {
      Object.assign(h, headers as Record<string, string>);
    }
  }
  if (confirm) {
    h["X-Confirm"] = "yes";
  }
  return h;
}

async function rawFetch(path: string, opts: ApiFetchOptions = {}): Promise<Response> {
  const { body, confirm, headers, ...rest } = opts;
  const url = buildUrl(path, confirm);
  return fetch(url, {
    ...rest,
    credentials: "include",
    headers: buildHeaders(headers, confirm),
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });
}

/**
 * 调 BFF endpoint 并经 Zod schema fail-closed 校验响应；返 parsed data。
 *
 * 返回类型用 `z.output<S>`（= parsed/transform 后的输出型）而非旧的 `z.ZodType<T>`→`T`：
 * 当 schema 含 `.default()` 等令 input≠output 的算子时（如 ADR-022 `is_pinned:
 * z.boolean().default(false)`），`z.ZodType<T>` 会把 `T` 推成 input 型（is_pinned 可选），
 * 与调用方声明的 output 型（is_pinned: boolean）冲突致 tsc 报错。`parsed.data` 本就是
 * `z.output<S>`，据实声明即修正且零运行时变更，并对未来所有 `.default()` 响应 schema 健壮。
 */
export async function apiFetch<S extends z.ZodTypeAny>(
  path: string,
  schema: S,
  opts: ApiFetchOptions = {}
): Promise<z.output<S>> {
  const res = await rawFetch(path, opts);
  if (!res.ok) {
    const text = await res.text().catch(() => "");
    throw new Error(`API ${path} failed: HTTP ${res.status} ${text}`);
  }
  const data = await res.json().catch(() => undefined);
  const parsed = schema.safeParse(data);
  if (!parsed.success) {
    throw new SchemaValidationError(
      `Schema validation failed for ${path}: ${parsed.error.message}`,
      parsed.error
    );
  }
  return parsed.data;
}

/** 调 BFF endpoint 但不 parse 响应 body（仅校验 HTTP status；如 cancelJob）。 */
export async function apiFetchVoid(path: string, opts: ApiFetchOptions = {}): Promise<void> {
  const res = await rawFetch(path, opts);
  if (!res.ok) {
    const text = await res.text().catch(() => "");
    throw new Error(`API ${path} failed: HTTP ${res.status} ${text}`);
  }
}
