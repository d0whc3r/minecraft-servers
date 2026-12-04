import { ExternalLinkIcon } from "lucide-react";
import { ExternalLinkButton } from "@minecraft-servers/ui/external-link-button";
import type { ReactNode } from "react";
import type { ServerStatus } from "@/types";
import { buttonClass } from "@minecraft-servers/ui/button";
import { Chip, CopyValue, InfoField, Modal, MONO, StateBadge } from "@/components/ui";

interface ServerDetailsModalProps {
  server: ServerStatus;
  routerPort: number | null;
  onClose: () => void;
  actions?: ReactNode;
  adminHref?: string;
  /** The progress label of an operation that runs on the server, such as "Starting…". */
  operation?: string;
}

/** Shared server detail surface used by both the public dashboard and Admin. */
export function ServerDetailsModal({
  server: s,
  routerPort,
  onClose,
  actions,
  adminHref,
  operation,
}: ServerDetailsModalProps) {
  return (
    <Modal title={s.title} onClose={onClose} wide>
      <div className="flex flex-col gap-4">
        <div>
          <p className="m-0">
            <StateBadge state={s.state} operation={operation} />
            {s.statusText ? <span className="text-dim"> · {s.statusText}</span> : null}
          </p>
          {s.description ? <p className="text-dim">{s.description}</p> : null}
          <div className="mt-2 flex flex-wrap gap-1.5">
            {s.modUrl ? (
              <ExternalLinkButton
                href={s.modUrl}
                title="Open the official modpack page to verify the version your client needs"
              >
                Official {s.platform} page{" "}
                <ExternalLinkIcon className="size-3.5" aria-hidden="true" />
                <span className="sr-only"> (opens in a new tab)</span>
              </ExternalLinkButton>
            ) : (
              <Chip>{s.platform}</Chip>
            )}
            {s.tags.map((tag) => (
              <Chip key={tag} tone="mono">
                #{tag}
              </Chip>
            ))}
            <Chip>MC {s.mcVersion}</Chip>
            <Chip>{s.memory} RAM</Chip>
            <Chip tone="mono">{s.connect}</Chip>
            {s.pingMs !== null ? <Chip>{s.pingMs} ms</Chip> : null}
          </div>
        </div>

        <div className="grid grid-cols-[repeat(auto-fit,minmax(220px,1fr))] gap-3.5">
          <InfoField label="Players online">
            {s.players && s.players.names.length > 0 ? (
              <div className="flex flex-wrap gap-1.5">
                {s.players.names.map((name) => (
                  <Chip key={name}>{name}</Chip>
                ))}
              </div>
            ) : (
              <span className={MONO}>
                {s.players ? `${s.players.online}/${s.players.max}` : "—"}
              </span>
            )}
          </InfoField>
          <InfoField label="MOTD">
            <span className={MONO}>{s.motd ?? "—"}</span>
          </InfoField>
          <InfoField label="Reported version">
            <span className={MONO}>{s.versionName ?? s.mcVersion}</span>
          </InfoField>
        </div>

        <InfoField label="Connect address (host:port via mc-router)">
          <CopyValue value={connectAddress(s.connect, routerPort)} />
        </InfoField>

        {actions || adminHref ? (
          <div className="flex flex-wrap gap-2">
            {actions}
            {adminHref ? (
              <a href={adminHref} className={buttonClass()}>
                Manage in admin
              </a>
            ) : null}
          </div>
        ) : null}

        {adminHref ? (
          <p className="m-0 text-sm text-dim">
            Logs, console and backups are available in the admin area.
          </p>
        ) : null}
      </div>
    </Modal>
  );
}

function connectAddress(connect: string, routerPort: number | null): string {
  return routerPort ? `${connect}:${routerPort}` : connect;
}
