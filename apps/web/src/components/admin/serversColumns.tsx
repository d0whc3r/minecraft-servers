// Column definitions for the admin servers table (server identity, state,
// players and the start/stop/details quick actions).
import type { ServerStatus } from "@/types";
import type { DataTableColumn } from "@/components/data-table";
import { Button } from "@minecraft-servers/ui/button";
import { MONO, StateBadge } from "@/components/ui";

export function buildServersColumns({
  disabled,
  operationOf,
  onStart,
  onStopRequest,
  onDetails,
}: {
  disabled: boolean;
  /** The progress label of the operation that runs on a server, such as "Starting…". */
  operationOf: (name: string) => string | undefined;
  onStart: (name: string) => void;
  onStopRequest: (name: string) => void;
  onDetails: (name: string) => void;
}): DataTableColumn<ServerStatus>[] {
  return [
    {
      id: "server",
      header: "Server",
      meta: { label: "Server" },
      accessorFn: (s) => `${s.title} ${s.name} ${s.platform} ${s.mcVersion}`,
      enableHiding: false,
      cell: ({ row }) => (
        <div className="min-w-0">
          <button
            type="button"
            className="cursor-pointer border-0 bg-transparent p-0 text-left font-semibold text-ink hover:text-ok"
            onClick={() => onDetails(row.original.name)}
          >
            {row.original.title}
          </button>
          {row.original.custom && (
            <span
              title="Created from the panel (removable)"
              className="ml-1.5 inline-flex items-center rounded-md border border-edge px-1.5 align-middle text-xs text-dim"
            >
              custom
            </span>
          )}
          <span className="block font-mono text-[0.78rem] text-dim">{row.original.name}</span>
        </div>
      ),
    },
    {
      id: "state",
      header: "Status",
      meta: { label: "Status" },
      accessorKey: "state",
      filterFn: "equalsString",
      cell: ({ row }) => (
        <StateBadge state={row.original.state} operation={operationOf(row.original.name)} />
      ),
    },
    {
      id: "players",
      header: "Players",
      meta: { label: "Players" },
      accessorFn: (s) => s.players?.online ?? -1,
      cell: ({ row }) => (
        <span className={MONO}>
          {row.original.players
            ? `${row.original.players.online}/${row.original.players.max}`
            : "—"}
        </span>
      ),
    },
    {
      id: "actions",
      header: "Actions",
      meta: { label: "Actions" },
      enableSorting: false,
      enableHiding: false,
      cell: ({ row }) => {
        const s = row.original;
        const isUp = s.state === "running" || s.state === "starting";
        return (
          <div className="flex flex-nowrap gap-1.5">
            {isUp ? (
              <Button size="sm" disabled={disabled} onClick={() => onStopRequest(s.name)}>
                Stop
              </Button>
            ) : (
              <Button size="sm" disabled={disabled} onClick={() => onStart(s.name)}>
                Start
              </Button>
            )}
            <Button size="sm" onClick={() => onDetails(s.name)}>
              Details
            </Button>
          </div>
        );
      },
    },
  ];
}
