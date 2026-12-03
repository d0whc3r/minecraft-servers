import type { APIRoute } from "astro";
import { stripAnsi } from "@/lib/ansi.js";
import { backend } from "@/lib/backend.js";
import { apiError, guardAuth, getServerParam } from "@/lib/api.js";

export const prerender = false;

export const GET: APIRoute = async (context) => {
  const denied = guardAuth(context);
  if (denied) return denied;
  const server = getServerParam(context);
  if (!server) return apiError("Unknown server", 404);

  const tail = Math.min(Math.max(Number(context.url.searchParams.get("tail") ?? 300), 1), 5000);
  try {
    const raw = await backend.getRecentLogs(server, tail);
    return new Response(stripAnsi(raw), {
      headers: {
        "content-type": "text/plain; charset=utf-8",
        "cache-control": "no-store",
      },
    });
  } catch (err) {
    return apiError(`No se pudieron leer los logs: ${(err as Error).message}`, 500);
  }
};
