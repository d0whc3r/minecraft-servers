// Toasts: transient notifications with a list container and push hook.
import { useCallback, useState } from "react";
import { cn } from "@/components/ui/cn.js";

export interface ToastMsg {
  id: number;
  kind: "ok" | "err" | "info";
  text: string;
  detail?: string;
}

/** Push function shape, usable in props without importing the hook's return. */
export type ToastPush = ReturnType<typeof useToasts>["push"];

let toastSeq = 1;

function ToastIcon({ kind }: { kind: ToastMsg["kind"] }) {
  if (kind === "ok") {
    return (
      <svg
        viewBox="0 0 16 16"
        aria-hidden="true"
        className="mt-0.5 size-4 flex-none fill-none stroke-ok stroke-[1.75]"
      >
        <circle cx="8" cy="8" r="6" />
        <path
          strokeLinecap="round"
          strokeLinejoin="round"
          d="M5.5 8.25 7.25 10 10.75 6"
        />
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
  const [toasts, setToasts] = useState<ToastMsg[]>([]);
  // Stable identity: consumers put `push` in effect/memo deps.
  const push = useCallback(
    (kind: ToastMsg["kind"], text: string, detail?: string) => {
      const id = toastSeq++;
      setToasts((t) => [...t, { id, kind, text, detail }]);
      setTimeout(
        () => setToasts((t) => t.filter((x) => x.id !== id)),
        kind === "err" ? 10000 : 5000,
      );
    },
    [],
  );
  const list = (
    <div className="fixed right-4 bottom-4 z-60 flex max-w-[min(420px,calc(100vw-2rem))] flex-col gap-2">
      {toasts.map((t) => (
        <div
          key={t.id}
          className={cn(
            "flex items-start gap-2.5 rounded-xl border bg-panel px-3.5 py-2.5 text-[0.86rem] shadow-[0_12px_32px_rgba(0,0,0,0.45)]",
            t.kind === "ok" && "border-ok/35",
            t.kind === "err" && "border-bad/45",
            t.kind === "info" && "border-warn/35",
          )}
          role={t.kind === "err" ? "alert" : "status"}
        >
          <ToastIcon kind={t.kind} />
          <div className="min-w-0 flex-1">
            <strong className="font-semibold text-ink">{t.text}</strong>
            {t.detail && (
              <pre className="mt-1.5 max-h-44 overflow-auto font-mono text-[0.75rem] break-words whitespace-pre-wrap text-dim">
                {t.detail}
              </pre>
            )}
          </div>
          <button
            type="button"
            aria-label={`Dismiss notification: ${t.text}`}
            className="grid size-7 flex-none cursor-pointer place-items-center rounded-md border-0 bg-transparent text-dim transition-colors duration-150 hover:bg-raise hover:text-ink"
            onClick={() =>
              setToasts((all) => all.filter((item) => item.id !== t.id))
            }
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
  return { push, list };
}
