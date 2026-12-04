// Toasts: notifications with a list container and push/update hook. A "busy"
// toast shows an operation in progress until update() gives its result; error
// toasts stay until the user closes them, so the error can be read and copied.
import { useCallback, useMemo, useState } from "react";
import { cn } from "@minecraft-servers/ui/cn";
import { CopyButton } from "@minecraft-servers/ui/copy-button";
import { errorDetail } from "@/lib/client";

export interface ToastMsg {
  id: number;
  kind: "ok" | "err" | "info" | "busy";
  text: string;
  detail?: string;
}

const AUTO_DISMISS_MS = 5000;

/** Push and update function shapes, usable in props without importing the hook's return. */
export type ToastPush = ReturnType<typeof useToasts>["push"];
export type ToastUpdate = ReturnType<typeof useToasts>["update"];
/** push and update together, for components that track operations. */
export type ToastApi = ReturnType<typeof useToasts>["toasts"];

let toastSeq = 1;

function ToastIcon({ kind }: { kind: ToastMsg["kind"] }) {
  if (kind === "busy") {
    return (
      <span
        aria-hidden="true"
        className="mt-0.5 size-4 flex-none animate-spin rounded-full border-2 border-ok/30 border-t-ok motion-reduce:animate-none"
      />
    );
  }
  if (kind === "ok") {
    return (
      <svg
        viewBox="0 0 16 16"
        aria-hidden="true"
        className="mt-0.5 size-4 flex-none fill-none stroke-ok stroke-[1.75]"
      >
        <circle cx="8" cy="8" r="6" />
        <path strokeLinecap="round" strokeLinejoin="round" d="M5.5 8.25 7.25 10 10.75 6" />
      </svg>
    );
  }
  if (kind === "err") {
    return (
      <svg
        viewBox="0 0 16 16"
        aria-hidden="true"
        className="mt-0.5 size-4 flex-none fill-none stroke-bad stroke-[1.75]"
      >
        <circle cx="8" cy="8" r="6" />
        <path strokeLinecap="round" d="M8 5.25v3.25M8 10.75h.01" />
      </svg>
    );
  }
  return (
    <svg
      viewBox="0 0 16 16"
      aria-hidden="true"
      className="mt-0.5 size-4 flex-none fill-none stroke-warn stroke-[1.75]"
    >
      <circle cx="8" cy="8" r="6" />
      <path strokeLinecap="round" d="M8 7.25v3.5M8 5.25h.01" />
    </svg>
  );
}

export function useToasts() {
  const [items, setToasts] = useState<ToastMsg[]>([]);
  const dismiss = useCallback((id: number) => setToasts((t) => t.filter((x) => x.id !== id)), []);
  const scheduleDismiss = useCallback(
    (id: number, kind: ToastMsg["kind"]) => {
      if (kind === "ok" || kind === "info") setTimeout(() => dismiss(id), AUTO_DISMISS_MS);
    },
    [dismiss],
  );
  // Stable identities: consumers put `push` and `update` in effect/memo deps.
  const push = useCallback(
    (kind: ToastMsg["kind"], text: string, detail?: string): number => {
      const id = toastSeq++;
      setToasts((t) => [...t, { id, kind, text, detail }]);
      scheduleDismiss(id, kind);
      return id;
    },
    [scheduleDismiss],
  );
  /** Replaces a toast, typically a "busy" one with the result of its operation. */
  const update = useCallback(
    (id: number, kind: ToastMsg["kind"], text: string, detail?: string) => {
      setToasts((t) => {
        const next = t.map((x) => (x.id === id ? { id, kind, text, detail } : x));
        return next.some((x) => x.id === id) ? next : [...next, { id, kind, text, detail }];
      });
      scheduleDismiss(id, kind);
    },
    [scheduleDismiss],
  );
  const list = (
    <div className="fixed right-4 bottom-4 z-60 flex max-w-[min(420px,calc(100vw-2rem))] flex-col gap-2">
      {items.map((t) => (
        <div
          key={t.id}
          className={cn(
            "flex items-start gap-2.5 rounded-xl border bg-panel px-3.5 py-2.5 text-[0.86rem] shadow-[0_12px_32px_rgba(0,0,0,0.45)]",
            t.kind === "ok" && "border-ok/35",
            t.kind === "err" && "border-bad/45",
            t.kind === "info" && "border-warn/35",
            t.kind === "busy" && "border-edge-hover",
          )}
          role={t.kind === "err" ? "alert" : "status"}
          aria-busy={t.kind === "busy" || undefined}
        >
          <ToastIcon kind={t.kind} />
          <div className="min-w-0 flex-1">
            <strong className="font-semibold text-ink">{t.text}</strong>
            {t.detail && (
              <pre className="mt-1.5 max-h-60 overflow-auto font-mono text-[0.75rem] break-words whitespace-pre-wrap text-dim select-text">
                {t.detail}
              </pre>
            )}
            {t.kind === "err" && (
              <CopyButton
                variant="ghost"
                size="sm"
                className="mt-1.5"
                aria-label={`Copy error: ${t.text}`}
                readText={() => (t.detail ? `${t.text}\n${t.detail}` : t.text)}
              >
                Copy error
              </CopyButton>
            )}
          </div>
          <button
            type="button"
            aria-label={`Dismiss notification: ${t.text}`}
            className="grid size-7 flex-none cursor-pointer place-items-center rounded-md border-0 bg-transparent text-dim transition-colors duration-150 hover:bg-raise hover:text-ink"
            onClick={() => dismiss(t.id)}
          >
            <svg
              viewBox="0 0 16 16"
              aria-hidden="true"
              className="size-3.5 fill-none stroke-current stroke-[1.75]"
            >
              <path strokeLinecap="round" d="M4 4l8 8M12 4l-8 8" />
            </svg>
          </button>
        </div>
      ))}
    </div>
  );
  const toasts = useMemo(() => ({ push, update }), [push, update]);
  return { push, update, toasts, list };
}

type ToastResult = [kind: ToastMsg["kind"], text: string, detail?: string];

/**
 * Runs an operation with a "busy" toast that shows `pending` and then becomes
 * the result that `done` returns, or an error toast titled `failed`.
 */
export async function trackOperation<T>(
  toasts: ToastApi,
  pending: string,
  operation: () => Promise<T>,
  done: (value: T) => ToastResult,
  failed: string,
): Promise<T | undefined> {
  const id = toasts.push("busy", pending);
  try {
    const value = await operation();
    toasts.update(id, ...done(value));
    return value;
  } catch (err) {
    toasts.update(id, "err", failed, errorDetail(err));
    return undefined;
  }
}
