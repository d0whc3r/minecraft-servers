// Client-side helpers shared by the React islands.

const API_BASE_KEY = "mcpanel:apiBase";
const API_TOKEN_KEY = "mcpanel:apiToken";
export const DEFAULT_REMOTE_API_BASE = "http://127.0.0.1:8080";

export function isStaticPanel(): boolean {
  return import.meta.env.PUBLIC_PANEL_STATIC === "1";
}

function safeStorage(): Storage | null {
  try {
    return typeof window !== "undefined" ? window.localStorage : null;
  } catch {
    return null;
  }
}

export function getApiBase(): string {
  const stored = safeStorage()?.getItem(API_BASE_KEY)?.trim() ?? "";
  if (stored) return stored.replace(/\/+$/, "");
  return isStaticPanel() ? DEFAULT_REMOTE_API_BASE : "";
}

export function setApiBase(url: string): void {
  const storage = safeStorage();
  if (!storage) return;
  const normalized = url.trim().replace(/\/+$/, "");
  if (normalized) {
    storage.setItem(API_BASE_KEY, normalized);
  } else {
    storage.removeItem(API_BASE_KEY);
  }
}

export function getApiToken(): string {
  return safeStorage()?.getItem(API_TOKEN_KEY)?.trim() ?? "";
}

export function setApiToken(token: string): void {
  const storage = safeStorage();
  if (!storage) return;
  const trimmed = token.trim();
  if (trimmed) {
    storage.setItem(API_TOKEN_KEY, trimmed);
  } else {
    storage.removeItem(API_TOKEN_KEY);
  }
}

export function resolveApiUrl(path: string): string {
  const base = getApiBase();
  return base ? `${base}${path}` : path;
}

export function authHeaders(): Record<string, string> {
  const token = getApiToken();
  return token ? { Authorization: `Bearer ${token}` } : {};
}

export async function api<T>(url: string, init?: RequestInit & { json?: unknown }): Promise<T> {
  const headers = new Headers(init?.headers);
  headers.set("x-mcpanel", "1"); // CSRF marker required by mutating endpoints
  const token = getApiToken();
  if (token && !headers.has("authorization")) {
    headers.set("authorization", `Bearer ${token}`);
  }
  let body = init?.body;
  if (init?.json !== undefined) {
    headers.set("content-type", "application/json");
    body = JSON.stringify(init.json);
  }
  const base = getApiBase();
  const res = await fetch(resolveApiUrl(url), {
    ...init,
    headers,
    body,
    credentials: base ? "omit" : "same-origin",
  });
  const data = (await res.json().catch(() => ({}))) as T & { error?: string };
  if (!res.ok) throw new Error(data.error ?? `Error ${res.status}`);
  return data;
}

export async function downloadBackupFile(server: string, file: string): Promise<void> {
  const path = `/api/backups/${server}/file?name=${encodeURIComponent(file)}`;
  const base = getApiBase();
  const res = await fetch(resolveApiUrl(path), {
    headers: authHeaders(),
    credentials: base ? "omit" : "same-origin",
  });
  if (!res.ok) throw new Error(`Download failed (${res.status})`);
  const blob = await res.blob();
  const objectUrl = URL.createObjectURL(blob);
  try {
    const a = document.createElement("a");
    a.href = objectUrl;
    a.download = file;
    document.body.appendChild(a);
    a.click();
    a.remove();
  } finally {
    URL.revokeObjectURL(objectUrl);
  }
}

export function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return "—";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let value = bytes;
  let unit = 0;
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024;
    unit++;
  }
  return `${value.toFixed(value >= 100 || unit === 0 ? 0 : 1)} ${units[unit]}`;
}

export function formatUptime(sec: number | null): string {
  if (sec === null || !Number.isFinite(sec)) return "—";
  const d = Math.floor(sec / 86400);
  const h = Math.floor((sec % 86400) / 3600);
  const m = Math.floor((sec % 3600) / 60);
  if (d > 0) return `${d}d ${h}h`;
  if (h > 0) return `${h}h ${m}m`;
  if (m > 0) return `${m}m`;
  return `${Math.floor(sec)}s`;
}

export function timeAgo(iso: string): string {
  const diff = Date.now() - new Date(iso).getTime();
  const m = Math.floor(diff / 60000);
  if (m < 1) return "just now";
  if (m < 60) return `${m} min ago`;
  const h = Math.floor(m / 60);
  if (h < 24) return `${h} h ago`;
  return `${Math.floor(h / 24)} days ago`;
}

/** Polls `fn` every `ms` while the tab is visible; returns a stop function. */
export function startPolling(fn: () => void | Promise<void>, ms: number): () => void {
  let timer: ReturnType<typeof setInterval> | null = null;
  const tick = () => {
    if (document.visibilityState === "visible") void fn();
  };
  void fn();
  timer = setInterval(tick, ms);
  document.addEventListener("visibilitychange", tick);
  return () => {
    if (timer) clearInterval(timer);
    document.removeEventListener("visibilitychange", tick);
  };
}
