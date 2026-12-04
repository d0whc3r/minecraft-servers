// Server card for the dashboard grid view: identity, tags, connect address,
// metrics and the admin quick actions.
import { externalLinkProps } from "@minecraft-servers/ui/external-link";
import type { ServerStatus } from "@/types";
import { formatUptime } from "@/lib/client";
import { adminServerHref } from "@/lib/serverLinks";
import { cn } from "@minecraft-servers/ui/cn";
import { Button, buttonClass } from "@minecraft-servers/ui/button";
import { CopyValue, StateBadge } from "@/components/ui";

export function ServerCard({
  server: s,
  isAdmin,
  busy,
  operation,
  activeTags,
  onToggleTag,
  onOpen,
  onAction,
}: {
  server: ServerStatus;
  isAdmin: boolean;
  busy: boolean;
  /** The progress label of an operation that runs on this server, such as "Starting…". */
  operation?: string;
  activeTags: string[];
  onToggleTag: (tag: string) => void;
  onOpen: () => void;
  onAction: (name: string, action: "start" | "stop" | "restart") => void;
}) {
  const players = s.players;
  return (
    <article className="flex min-w-0 flex-col gap-3 rounded-xl border border-edge bg-panel p-4 transition-colors duration-150 focus-within:border-edge-hover">
      <header className="flex flex-wrap items-start gap-2.5">
        {s.favicon && (
          <img
            className="size-9 shrink-0 rounded-md border border-edge bg-raise [image-rendering:pixelated]"
            src={s.favicon}
            alt=""
            width="36"
            height="36"
            loading="lazy"
          />
        )}
        <div className="min-w-[min(9rem,100%)] flex-1">
          <h3 className="m-0 text-[1.05rem] leading-snug font-bold tracking-[-0.015em]">
            <button
              type="button"
              onClick={onOpen}
              className="cursor-pointer border-0 bg-transparent p-0 text-left font-inherit break-words text-ink hover:text-ok"
            >
              {s.title}
            </button>
          </h3>
          <span className="mt-0.5 block truncate font-mono text-[0.74rem] text-dim">{s.name}</span>
        </div>
        <StateBadge state={s.state} operation={operation} />
      </header>

      <div className="flex flex-wrap items-center gap-2 text-[0.77rem] text-dim">
        {s.modUrl ? (
          <a
            href={s.modUrl}
            {...externalLinkProps}
            title={`Open the official ${s.platform} page`}
            className="py-1 font-semibold text-dim underline decoration-edge-hover hover:text-ink"
          >
            {s.platform}
            <span className="sr-only"> (opens in a new tab)</span>
          </a>
        ) : (
          <span>{s.platform}</span>
        )}
        <span>MC {s.mcVersion}</span>
      </div>

      <div className="min-w-0 border-y border-edge py-2">
        <span className="mb-1 block text-xs font-medium text-dim">Connect address</span>
        <CopyValue value={s.connect} />
      </div>

      {s.tags.length > 0 && (
        <div className="flex flex-wrap gap-1.5">
          {s.tags.slice(0, 3).map((tag) => (
            <button
              key={tag}
              type="button"
              aria-pressed={activeTags.includes(tag)}
              title={`Show every ${tag} server`}
              className={cn(
                "min-h-7 cursor-pointer rounded-md border px-2 text-xs",
                activeTags.includes(tag)
                  ? "border-ok/50 bg-ok/12 text-ok"
                  : "border-edge bg-panel text-dim hover:text-ink",
              )}
              onClick={() => onToggleTag(tag)}
            >
              #{tag}
            </button>
          ))}
          {s.tags.length > 3 && (
            <span
              className="inline-flex items-center px-1 text-xs text-dim"
              title={s.tags
                .slice(3)
                .map((tag) => `#${tag}`)
                .join(", ")}
            >
              +{s.tags.length - 3}
            </span>
          )}
        </div>
      )}

      <div className="grid grid-cols-3 divide-x divide-edge">
        <Metric
          label="Players"
          value={players ? `${players.online}/${players.max}` : s.state === "running" ? "—" : "0"}
        />
        <Metric
          label="Uptime"
          value={s.state === "running" || s.state === "starting" ? formatUptime(s.uptimeSec) : "—"}
        />
        <Metric label="Memory" value={s.memUsed ?? s.memory} />
      </div>

      <footer className="mt-auto flex flex-wrap items-center gap-2 pt-1">
        {isAdmin &&
          (s.state === "running" || s.state === "starting" ? (
            <Button disabled={busy} onClick={() => onAction(s.name, "stop")}>
              Stop
            </Button>
          ) : (
            <Button variant="primary" disabled={busy} onClick={() => onAction(s.name, "start")}>
              Start
            </Button>
          ))}
        {isAdmin && (
          <a
            href={adminServerHref(s.name)}
            className={buttonClass("ghost")}
            aria-label={`Manage ${s.title} in admin`}
          >
            Manage
          </a>
        )}
        <Button className="ml-auto" variant="ghost" onClick={onOpen}>
          View details
        </Button>
      </footer>
    </article>
  );
}

function Metric({ label, value }: { label: string; value: string }) {
  return (
    <div className="min-w-0 px-3 first:pl-0 last:pr-0">
      <span className="block text-[0.7rem] font-medium text-dim">{label}</span>
      <span className="tabular mt-1 block truncate font-mono text-[0.82rem] font-semibold text-ink">
        {value}
      </span>
    </div>
  );
}
