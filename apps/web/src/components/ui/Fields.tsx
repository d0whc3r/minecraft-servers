// Form fields and filter controls: labels, the shared input class, the search
// box and the counted segmented filter group.
import type { ReactNode } from "react";
import { cn } from "@minecraft-servers/ui/cn";

export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <label className="flex flex-col gap-1.5 text-[0.84rem] text-dim">
      <span className="font-medium text-dim">{label}</span>
      {children}
    </label>
  );
}

/** Label/value group for read-only details; unlike Field, emits no form label. */
export function InfoField({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-1 text-[0.84rem] text-dim">
      <span className="font-medium">{label}</span>
      {children}
    </div>
  );
}

export const inputClass = "mc-field";

export function FilterSearch({
  value,
  onChange,
  placeholder,
  label,
  name,
  className,
}: {
  value: string;
  onChange: (value: string) => void;
  placeholder: string;
  label: string;
  name: string;
  className?: string;
}) {
  return (
    <div className={cn("relative min-w-[min(280px,100%)] flex-1", className)}>
      <svg
        viewBox="0 0 20 20"
        aria-hidden="true"
        className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 fill-none stroke-dim stroke-[1.75]"
      >
        <circle cx="8.5" cy="8.5" r="5.5" />
        <path strokeLinecap="round" d="m12.5 12.5 4 4" />
      </svg>
      <input
        type="search"
        name={name}
        autoComplete="off"
        placeholder={placeholder}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        aria-label={label}
        className={cn(inputClass, "w-full [--mc-field-start:2.25rem]")}
      />
    </div>
  );
}

export function CountedFilterGroup<T extends string>({
  label,
  value,
  options,
  onChange,
}: {
  label: string;
  value: T;
  options: Array<{ value: T; label: string; count: number }>;
  onChange: (value: T) => void;
}) {
  return (
    <div
      role="group"
      aria-label={label}
      className="flex max-w-full flex-wrap items-center gap-x-1 gap-y-0.5"
    >
      {options.map((option) => {
        const active = value === option.value;
        return (
          <button
            key={option.value}
            type="button"
            aria-pressed={active}
            className="mc-choice text-xs font-semibold [--mc-choice-padding:0.5rem]"
            onClick={() => onChange(option.value)}
          >
            {option.label}
            <span
              className={cn("tabular font-mono text-[0.7rem]", active ? "text-ok" : "text-dim")}
            >
              {option.count}
            </span>
          </button>
        );
      })}
    </div>
  );
}
