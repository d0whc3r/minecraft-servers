// Client-side helpers shared by the React islands.

const API_BASE_KEY = "mcpanel:apiBase";
const API_TOKEN_KEY = "mcpanel:apiToken";
export const DEFAULT_REMOTE_API_BASE = "http://127.0.0.1:8080";

const apiBaseListeners = new Set<() => void>();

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

function notifyApiBaseListeners(): void {
  for (const listener of apiBaseListeners) listener();
}

/** Validates and normalizes an API base URL. Empty string resets to default. */
export function normalizeApiBase(url: string): string {
  const trimmed = url.trim();
  if (!trimmed) return "";
  let parsed: URL;
  try {
    parsed = new URL(trimmed);
  } catch {
    throw new Error("API URL must be a valid http:// or https:// URL");
  }
  if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
    throw new Error("API URL must use http:// or https://");
  }
  if (parsed.search || parsed.hash) {
    throw new Error("API URL must not include query parameters or fragments");
  }
  return `${parsed.origin}${parsed.pathname.replace(/\/+$/, "")}`;
}

export function getApiBase(): string {
  const stored = safeStorage()?.getItem(API_BASE_KEY)?.trim() ?? "";
  if (stored) return stored.replace(/\/+$/, "");
  return isStaticPanel() ? DEFAULT_REMOTE_API_BASE : "";
}

export function setApiBase(url: string): string {
  const normalized = normalizeApiBase(url);
  const previous = getApiBase();
  const storage = safeStorage();
  if (storage) {
    if (normalized) {
      storage.setItem(API_BASE_KEY, normalized);
    } else {
      storage.removeItem(API_BASE_KEY);
    }
  }
  const next = getApiBase();
  if (previous !== next) {
    // Clear any cached Bearer token so credentials from one endpoint are never sent to another.
    storage?.removeItem(API_TOKEN_KEY);
    notifyApiBaseListeners();
  }
  return next;
}

export function subscribeApiBase(listener: () => void): () => void {
  apiBaseListeners.add(listener);
  const onStorage = (event: StorageEvent) => {
    if (event.key === API_BASE_KEY || event.key === null) listener();
  };
  const hasWindowEvents =
    typeof window !== "undefined" && typeof window.addEventListener === "function";
  if (hasWindowEvents) window.addEventListener("storage", onStorage);
  return () => {
    apiBaseListeners.delete(listener);
    if (hasWindowEvents) window.removeEventListener("storage", onStorage);
  };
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
  const res = await apiFetch(url, { ...init, headers, body });
  const data = (await res.json().catch(() => ({}))) as T & { error?: string; output?: string };
  if (!res.ok) {
    const message = data.error || data.output || `Error ${res.status}`;
    throw new ApiError(message, res.status, data.error ? (data.output ?? "") : "");
  }
  return data;
}

/** An API error response: the cause in `message`, the command output in `output`. */
export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly output = "",
  ) {
    super(message);
  }
}

/** The message and the optional command output of a failed request, for a toast. */
export function errorDetail(err: unknown): string {
  if (err instanceof ApiError && err.output) return `${err.message}\n\n${err.output}`;
  return (err as Error).message;
}

/**
 * fetch for the panel API. A network failure has no response at all; browsers
 * report it as a failed CORS request ("status null"), so name the likely cause.
 */
async function apiFetch(path: string, init: RequestInit): Promise<Response> {
  const base = getApiBase();
  try {
    return await fetch(resolveApiUrl(path), {
      ...init,
      credentials: base ? "omit" : "same-origin",
    });
  } catch {
    throw new Error(
      base
        ? `Cannot reach the API at ${base}. The tunnel or \`mcservers serve\` may be down, or its URL changed: run \`mcservers serve status\` and update the API URL.`
        : "Cannot reach the panel server. Check that it is running.",
    );
  }
}

export async function downloadBackupFile(server: string, file: string): Promise<void> {
  const path = `/api/backups/${server}/file?name=${encodeURIComponent(file)}`;
  const res = await apiFetch(path, { headers: authHeaders() });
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
