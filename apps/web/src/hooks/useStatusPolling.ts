// Polls /api/status on an interval while the tab is visible; exposes the last
// snapshot and the latest connection error. Re-arms immediately when the
// configured API base URL changes.
import { useCallback, useEffect, useRef, useState } from "react";
import type { StatusResponse } from "@/types";
import { api, getApiBase, startPolling, subscribeApiBase } from "@/lib/client";

export function useStatusPolling(
  intervalMs = 5000,
  onData?: (data: StatusResponse) => void,
): { status: StatusResponse | null; error: string | null; refresh: () => void } {
  const [status, setStatus] = useState<StatusResponse | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [apiBase, setApiBaseState] = useState(getApiBase);
  const [refreshTick, setRefreshTick] = useState(0);
  // Latest callback without re-arming the polling effect on every render.
  const onDataRef = useRef(onData);
  onDataRef.current = onData;

  const refresh = useCallback(() => {
    setRefreshTick((tick) => tick + 1);
  }, []);

  useEffect(() => {
    return subscribeApiBase(() => {
      setApiBaseState(getApiBase());
      setStatus(null);
      setError(null);
    });
  }, []);

  useEffect(() => {
    let active = true;
    const stop = startPolling(async () => {
      try {
        const data = await api<StatusResponse>("/api/status");
        if (!active) return;
        setStatus(data);
        setError(null);
        onDataRef.current?.(data);
      } catch (err) {
        if (!active) return;
        setError((err as Error).message);
      }
    }, intervalMs);
    return () => {
      active = false;
      stop();
    };
  }, [intervalMs, apiBase, refreshTick]);

  return { status, error, refresh };
}
