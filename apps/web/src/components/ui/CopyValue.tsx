// Shared text helpers: the mono constant and click-to-copy values.
import { useState } from "react";
import { cn } from "@/components/ui/cn.js";

export const MONO = "font-mono text-[0.92em] tabular";

/** Mono value with a click-to-copy affordance (routable addresses, ports…). */
export function CopyValue({ value }: { value: string }) {
  const [copied, setCopied] = useState(false);
  return (
    <button
      type="button"
      title="Copy to clipboard"
      className={cn(
        "inline-flex max-w-full cursor-pointer items-center gap-2 rounded-md border-0 bg-transparent p-0 font-mono text-[0.82rem] font-medium transition-colors duration-150",
        copied ? "text-ok" : "text-ink hover:text-ok",
      )}
      onClick={async () => {
        try {
          await navigator.clipboard.writeText(value);
          setCopied(true);
          setTimeout(() => setCopied(false), 1500);
        } catch {
          /* clipboard unavailable (non-secure context) */
        }
      }}
    >
      <span className="block max-w-64 overflow-hidden text-ellipsis whitespace-nowrap">
        {value}
      </span>
      <span
        aria-hidden="true"
        className="grid size-6 flex-none place-items-center rounded-md border border-edge2 bg-raise text-dim"
      >
        {copied ? (
          <svg
            viewBox="0 0 16 16"
            className="size-3.5 fill-none stroke-ok stroke-2"
          >
            <path
              strokeLinecap="round"
              strokeLinejoin="round"
              d="M3.5 8.5 6.5 11.5 12.5 4.5"
            />
          </svg>
        ) : (
          <svg
            viewBox="0 0 16 16"
            className="size-3.5 fill-none stroke-current stroke-[1.6]"
          >
            <rect x="5.5" y="5.5" width="7" height="7" rx="1.25" />
            <path d="M10.5 5.5V4.25A1.25 1.25 0 0 0 9.25 3h-5A1.25 1.25 0 0 0 3 4.25v5A1.25 1.25 0 0 0 4.25 10.5H5.5" />
          </svg>
        )}
      </span>
      <span className="sr-only">{copied ? "Copied" : "Copy"}</span>
    </button>
  );
}
