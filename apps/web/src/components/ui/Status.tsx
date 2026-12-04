// Server-state indicators: dot and semantic status badge.
import { cn } from "@minecraft-servers/ui/cn";

export const STATE_LABELS: Record<string, string> = {
  running: "Running",
  stopped: "Stopped",
  unhealthy: "Unhealthy",
  starting: "Starting",
  missing: "No container",
};

const DOT_COLORS: Record<string, string> = {
  running: "bg-ok",
  starting: "bg-warn",
  unhealthy: "bg-bad",
  stopped: "bg-idle",
  missing: "bg-idle opacity-50",
};

const BADGE_STYLES: Record<string, string> = {
  running: "border-ok/30 bg-ok/10 text-ok",
  starting: "border-warn/30 bg-warn/10 text-warn",
  unhealthy: "border-bad/35 bg-bad/10 text-bad",
  stopped: "border-edge2 bg-base/70 text-dim",
  missing: "border-edge2 bg-base/50 text-dim/80",
};

export function StatusDot({ state }: { state: string }) {
  const pinging = state === "starting" || state === "unhealthy";
  return (
    <span className="relative inline-block size-2 flex-none" aria-hidden="true">
      {pinging && (
        <span
          className={cn(
            "absolute inset-0 animate-ping rounded-full motion-reduce:animate-none",
            DOT_COLORS[state],
          )}
        />
      )}
      <span className={cn("absolute inset-0 rounded-full", DOT_COLORS[state])} />
    </span>
  );
}

/** The server state, or the operation in progress (such as "Starting…") while one runs. */
export function StateBadge({ state, operation }: { state: string; operation?: string }) {
  return (
    <span
      className={cn(
        "inline-flex max-w-full items-center gap-1.5 whitespace-nowrap rounded-full border px-2.5 py-0.5 text-[0.74rem] font-semibold",
        operation ? BADGE_STYLES.starting : (BADGE_STYLES[state] ?? BADGE_STYLES.stopped),
      )}
      aria-busy={operation ? true : undefined}
    >
      {operation ? (
        <span
          aria-hidden="true"
          className="size-2.5 flex-none animate-spin rounded-full border-[1.5px] border-warn/30 border-t-warn motion-reduce:animate-none"
        />
      ) : (
        <StatusDot state={state} />
      )}
      <span className="truncate">{operation ?? STATE_LABELS[state] ?? state}</span>
    </span>
  );
}

/** Kept as a no-op export for API compatibility. */
export function StateBar({ state: _state }: { state: string }) {
  return null;
}
