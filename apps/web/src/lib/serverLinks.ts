// Cross-view link helpers (dashboard ↔ admin deep links, base-path aware).

/** Normalized Astro BASE_URL prefix without trailing slash ("" at root). */
export function panelBase(baseUrl: string = import.meta.env.BASE_URL ?? "/"): string {
  const trimmed = baseUrl.trim().replace(/\/+$/, "");
  if (!trimmed) return "";
  return trimmed.startsWith("/") ? trimmed : `/${trimmed}`;
}

/** Prefixes an app-relative route or asset path with the configured BASE_URL. */
export function panelPath(path: string, baseUrl?: string): string {
  const normalizedPath = path.startsWith("/") ? path : `/${path}`;
  return `${panelBase(baseUrl)}${normalizedPath}`;
}

/** Public server overview URL. */
export function overviewHref(baseUrl?: string): string {
  return panelPath("/", baseUrl);
}

/** Admin panel root URL. */
export function adminHref(baseUrl?: string): string {
  return panelPath("/admin", baseUrl);
}

/** Admin URL for one server: highlights and scrolls to its table row. */
export function adminServerHref(name: string, baseUrl?: string): string {
  const encodedName = encodeURIComponent(name);
  return `${adminHref(baseUrl)}?server=${encodedName}#admin-server-${encodedName}`;
}

/** DOM id of a server's row in the admin table (see DataTable getRowAnchor). */
export function adminServerAnchor(name: string): string {
  return `admin-server-${name}`;
}
