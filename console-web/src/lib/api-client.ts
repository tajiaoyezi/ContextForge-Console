const API_BASE = process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";

export async function fetchHealth(): Promise<{ status: string }> {
  const res = await fetch(`${API_BASE}/healthz`);
  if (!res.ok) throw new Error("health check failed");
  return res.json();
}
