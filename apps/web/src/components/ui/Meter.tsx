// Meter: horizontal usage bar (memory, disk) with semantic threshold tinting.
import { cn } from "@/components/ui/cn.js";

export function Meter({ value, max = 100 }: { value: number; max?: number }) {
  const pct = Math.max(0, Math.min(100, (value / Math.max(1, max)) * 100));
  const tone = pct >= 90 ? "bg-bad" : pct >= 75 ? "bg-warn" : "bg-ok";
  return (
    <div
      className="h-1.5 overflow-hidden rounded-full bg-raise"
      aria-hidden="true"
    >
      <div
        className={cn(
          "h-full origin-left rounded-full transition-transform duration-200",
          tone,
        )}
        style={{ transform: `scaleX(${pct / 100})` }}
      />
    </div>
  );
}
