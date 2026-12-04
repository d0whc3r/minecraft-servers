// Cards/table view switcher, persisted by the parent in localStorage.
import { LayoutGridIcon, Table2Icon } from "lucide-react";

export type DashboardView = "cards" | "table";

export function ViewToggle({
  view,
  onChange,
}: {
  view: DashboardView;
  onChange: (view: DashboardView) => void;
}) {
  return (
    <div
      role="group"
      aria-label="View mode"
      className="inline-flex shrink-0 rounded-lg border border-edge bg-panel p-0.5"
    >
      {(["cards", "table"] as DashboardView[]).map((v) => (
        <button
          key={v}
          type="button"
          aria-pressed={view === v}
          className="mc-choice text-xs font-semibold"
          onClick={() => onChange(v)}
        >
          <ViewIcon view={v} />
          <span>{v === "cards" ? "Cards" : "Table"}</span>
        </button>
      ))}
    </div>
  );
}

function ViewIcon({ view }: { view: DashboardView }) {
  const Icon = view === "cards" ? LayoutGridIcon : Table2Icon;
  return <Icon className="size-3.5" aria-hidden="true" />;
}
