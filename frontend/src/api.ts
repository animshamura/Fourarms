// Token is kept in sessionStorage: it clears when the tab closes. Trade-off: readable by any
// script on this origin, so a strict CSP is required in production (see docs/SECURITY.md).
const KEY = "fourarms_token";

export const tokenStore = {
  get: (): string | null => {
    try { return sessionStorage.getItem(KEY); } catch { return null; }
  },
  set: (t: string) => { try { sessionStorage.setItem(KEY, t); } catch { /* storage unavailable */ } },
  clear: () => { try { sessionStorage.removeItem(KEY); } catch { /* storage unavailable */ } },
};

export class ApiError extends Error {
  constructor(public status: number, message: string) { super(message); }
}

const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL ?? "").replace(/\/$/, "");

export async function api<T>(path: string, init: { method?: string; body?: unknown } = {}): Promise<T> {
  const token = tokenStore.get();
  const res = await fetch(`${API_BASE_URL}${path}`, {
    method: init.method ?? (init.body ? "POST" : "GET"),
    headers: {
      ...(init.body ? { "Content-Type": "application/json" } : {}),
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: init.body ? JSON.stringify(init.body) : undefined,
  });
  if (!res.ok) {
    let detail = res.statusText;
    try { detail = ((await res.json()) as { detail?: string }).detail ?? detail; } catch { /* non-JSON error */ }
    throw new ApiError(res.status, detail);
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

export interface Me { id: string; email: string; full_name: string; organization_id: string }
export interface Department { id: string; name: string }
export interface Employee { id: string; full_name: string; title: string; department_id: string | null }
export interface AuditEntry { id: string; actor_user_id: string | null; action: string; target_type: string; target_id: string; created_at: string }
export interface Team { id: string; name: string }
export interface Invitation { id: string; email: string; role_name: string; status: string; expires_at: string; created_at: string }
export interface Notification { id: string; title: string; body: string; read_at: string | null; created_at: string }
