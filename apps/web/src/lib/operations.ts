// Labels for the server operations the panel runs, so the table, the cards,
// the detail views, and the toasts name a running operation the same way.

export type ServerOperation =
  | "start"
  | "stop"
  | "restart"
  | "backup"
  | "restore"
  | "delete"
  | "create";

const PROGRESS: Record<ServerOperation, string> = {
  start: "Starting",
  stop: "Stopping",
  restart: "Restarting",
  backup: "Backing up",
  restore: "Restoring",
  delete: "Removing",
  create: "Creating",
};

/** "Starting…" for start: the label of an operation while it runs. */
export function operationProgress(operation: ServerOperation): string {
  return `${PROGRESS[operation]}…`;
}

/** "Starting aged…": the text of the toast that tracks an operation on `server`. */
export function operationPending(operation: ServerOperation, server: string): string {
  return `${PROGRESS[operation]} ${server}…`;
}

/** The key that marks one running operation: "<server>:<operation>". */
export function busyKey(server: string, operation: ServerOperation): string {
  return `${server}:${operation}`;
}

/** The progress label of the operation that runs on `server`, if any. */
export function busyLabel(busy: string | null, server: string): string | undefined {
  if (!busy?.startsWith(`${server}:`)) return undefined;
  const operation = busy.slice(server.length + 1) as ServerOperation;
  return operation in PROGRESS ? operationProgress(operation) : undefined;
}
