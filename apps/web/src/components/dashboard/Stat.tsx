// Summary tiles above the server list: totals, live player sparkline.
import type { ReactNode } from "react";
import { cn } from "@minecraft-servers/ui/cn";

export function Stat({
  value,
  label,
  detail,
  spark,
  tone = "neutral",
}: {
  value: string;
  label: string;
  detail: string;
  spark?: ReactNode;
  tone?: "ok" | "bad" | "neutral";
}) {
  return (
    <div className="relative min-w-0 px-3 py-2.5 sm:px-5 sm:py-4">
      <dt className="text-xs font-medium text-dim sm:text-sm">{label}</dt>
      <dd
        className={cn(
          "tabular mt-0.5 mb-0 font-mono text-[1.4rem] leading-tight font-semibold tracking-tight sm:text-[1.75rem]",
          tone === "ok" && "text-ok",
          tone === "bad" && "text-bad",
        )}
      >
        {value}
      </dd>
      <dd className="mt-0.5 mb-0 text-xs text-dim">
        {detail}
        {spark}
      </dd>
    </div>
  );
}

/** Tiny inline polyline of recent player counts, anchored in the tile corner. */
export function Sparkline({ data }: { data: number[] }) {
  const w = 120;
  const h = 28;
  const max = Math.max(1, ...data);
  const points = data
    .map((v, i) => `${(i / Math.max(1, data.length - 1)) * w},${h - (v / max) * (h - 4) - 2}`)
    .join(" ");
  return (
    <svg
      className="absolute right-4 bottom-4 h-6 w-16 text-ok opacity-80 max-xl:hidden"
      viewBox={`0 0 ${w} ${h}`}
      preserveAspectRatio="none"
      aria-hidden="true"
    >
      <polyline points={points} fill="none" stroke="currentColor" strokeWidth="1.5" />
    </svg>
  );
}
