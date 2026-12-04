// Live server log stream: SSE for new lines plus a one-shot tail fetch for
// history. The history is prepended (not assigned) so live lines that arrived
// while the request was in flight keep their chronological position.
import { useEffect, useState } from "react";
import { authHeaders, getApiBase, getApiToken, resolveApiUrl } from "@/lib/client";

const MAX_LINES = 800;

export function useLogStream(server: string): {
  lines: string[];
  status: string;
} {
  const [lines, setLines] = useState<string[]>([]);
  const [status, setStatus] = useState("connecting…");

  useEffect(() => {
    let cancelled = false;
    const base = getApiBase();
    const token = getApiToken();
    const streamUrl = resolveApiUrl(`/api/logs/${server}/stream`);
    const tailUrl = resolveApiUrl(`/api/logs/${server}/tail?tail=300`);
    let closeStream: () => void;

    if (base || token) {
      // EventSource cannot attach Authorization headers, so remote/Bearer mode streams via fetch.
      const controller = new AbortController();
      closeStream = () => controller.abort();
      void (async () => {
        try {
          const res = await fetch(streamUrl, {
            headers: authHeaders(),
            credentials: "omit",
            signal: controller.signal,
          });
          if (!res.ok || !res.body) {
            if (!cancelled) setStatus("stream error");
            return;
          }
          const reader = res.body.getReader();
          const decoder = new TextDecoder();
          let buffer = "";
          let currentEvent = "message";
          while (!cancelled) {
            const { value, done } = await reader.read();
            if (done) break;
            buffer += decoder.decode(value, { stream: true });
            const chunks = buffer.split("\n\n");
            buffer = chunks.pop() ?? "";
            for (const chunk of chunks) {
              currentEvent = "message";
              let data = "";
              for (const rawLine of chunk.split("\n")) {
                if (rawLine.startsWith("event:")) {
                  currentEvent = rawLine.slice(6).trim();
                } else if (rawLine.startsWith("data:")) {
                  data += rawLine.slice(5).trim();
                }
              }
              if (currentEvent === "log" && data) {
                const line = JSON.parse(data) as string;
                setLines((prev) => [...prev, line].slice(-MAX_LINES));
                setStatus("live");
              } else if (currentEvent === "end") {
                setStatus("stream closed");
              } else if (currentEvent === "error") {
                setStatus("stream error");
              }
            }
          }
        } catch {
          if (!cancelled && !controller.signal.aborted) setStatus("stream error");
        }
      })();
    } else {
      const es = new EventSource(streamUrl);
      closeStream = () => es.close();
      es.addEventListener("log", (ev) => {
        if (cancelled) return;
        const line = JSON.parse((ev as MessageEvent).data) as string;
        setLines((prev) => [...prev, line].slice(-MAX_LINES));
        setStatus("live");
      });
      es.addEventListener("end", () => {
        es.close();
        setStatus("stream closed");
      });
      es.addEventListener("error", (event) => {
        // Server error events are terminal; network errors may reconnect.
        if (event instanceof MessageEvent) es.close();
        setStatus("stream error");
      });
    }

    const tailFetch =
      base || token
        ? fetch(tailUrl, {
            headers: authHeaders(),
            credentials: "omit",
          })
        : fetch(tailUrl);
    tailFetch
      .then((r) => {
        if (!r.ok) throw new Error(`HTTP ${r.status}`);
        return r.text();
      })
      .then((text) => {
        if (cancelled) return;
        setLines((prev) => [...text.split("\n"), ...prev].slice(-MAX_LINES));
        setStatus("history loaded");
      })
      .catch(() => {
        if (!cancelled) setStatus("history unavailable (live only)");
      });
    return () => {
      cancelled = true;
      closeStream();
    };
  }, [server]);

  return { lines, status };
}
