// Backups tab: per-server backup library with create, download and restore.
import { useEffect, useMemo, useState } from "react";
import type { BackupFile, ServerStatus, StatusResponse } from "@/types";
import {
  api,
  downloadBackupFile,
  formatBytes,
  getApiBase,
  getApiToken,
  timeAgo,
} from "@/lib/client";
import { DataTable, type DataTableColumn } from "@/components/data-table";
import { trackOperation, type ToastApi } from "@/components/ui";
import { busyKey, busyLabel, operationPending } from "@/lib/operations";
import { cn } from "@minecraft-servers/ui/cn";
import { Button, buttonClass } from "@minecraft-servers/ui/button";
import { CountedFilterGroup, FilterSearch, inputClass, MONO } from "@/components/ui";
import { ConfirmModal } from "@/components/admin/ConfirmModal";

type BackupFilter = "all" | "checksum" | "unchecked";

const BACKUP_FILTERS: Array<[BackupFilter, string]> = [
  ["all", "All"],
  ["checksum", "Checksum"],
  ["unchecked", "No checksum"],
];

export function BackupsTab({ toasts }: { toasts: ToastApi }) {
  const { push } = toasts;
  const [busy, setBusy] = useState<string | null>(null);
  const [servers, setServers] = useState<ServerStatus[]>([]);
  const [selected, setSelected] = useState<string | null>(null);
  const [files, setFiles] = useState<BackupFile[]>([]);
  const [query, setQuery] = useState("");
  const [backupFilter, setBackupFilter] = useState<BackupFilter>("all");
  const [confirming, setConfirming] = useState<BackupFile | null>(null);

  useEffect(() => {
    api<StatusResponse>("/api/status").then((data) => {
      setServers(data.servers);
      setSelected((cur) => cur ?? data.servers[0]?.name ?? null);
    });
  }, []);

  useEffect(() => {
    if (!selected) return;
    api<{ files: BackupFile[] }>(`/api/backups/${selected}`).then((res) => setFiles(res.files));
  }, [selected]);

  const createBackup = async () => {
    if (!selected) return;
    const server = selected;
    setBusy(busyKey(server, "backup"));
    const res = await trackOperation(
      toasts,
      `${operationPending("backup", server)} This can take several minutes.`,
      () =>
        api<{ ok: boolean; output: string }>(`/api/action/${server}/backup`, {
          method: "POST",
          json: {},
        }),
      (r) => [r.ok ? "ok" : "err", `Backup of ${server}: ${r.ok ? "done" : "failed"}`, r.output],
      `Backup of ${server}: failed`,
    );
    setBusy(null);
    if (res?.ok) {
      const listing = await api<{ files: BackupFile[] }>(`/api/backups/${server}`).catch(
        () => null,
      );
      if (listing) setFiles(listing.files);
    }
  };

  const restore = async (file: BackupFile) => {
    if (!selected) return;
    const server = selected;
    setConfirming(null);
    setBusy(busyKey(server, "restore"));
    await trackOperation(
      toasts,
      `${operationPending("restore", server)} (${file.file})`,
      () =>
        api<{ ok: boolean; output: string }>(`/api/backups/${server}/restore`, {
          method: "POST",
          json: { file: file.file },
        }),
      (r) => [r.ok ? "ok" : "err", `Restore of ${server}: ${r.ok ? "done" : "failed"}`, r.output],
      `Restore of ${server}: failed`,
    );
    setBusy(null);
  };

  const columns = useMemo<DataTableColumn<BackupFile>[]>(
    () => [
      {
        id: "file",
        header: "File",
        meta: { label: "File" },
        accessorKey: "file",
        enableHiding: false,
        cell: ({ row }) => <span className={cn(MONO, "break-all")}>{row.original.file}</span>,
      },
      {
        id: "size",
        header: "Size",
        meta: { label: "Size" },
        accessorKey: "sizeBytes",
        sortDescFirst: true,
        cell: ({ row }) => <span className={MONO}>{formatBytes(row.original.sizeBytes)}</span>,
      },
      {
        id: "date",
        header: "Date",
        meta: { label: "Date" },
        accessorFn: (f) => new Date(f.modified).getTime(),
        sortDescFirst: true,
        cell: ({ row }) => <span className={MONO}>{timeAgo(row.original.modified)}</span>,
      },
      {
        id: "checksum",
        header: "Checksum",
        meta: { label: "Checksum" },
        accessorFn: (f) => (f.hasChecksum ? 1 : 0),
        enableGlobalFilter: false,
        cell: ({ row }) =>
          row.original.hasChecksum ? (
            <span className="inline-flex items-center gap-1 text-ok">
              <svg
                viewBox="0 0 16 16"
                aria-hidden="true"
                className="size-3.5 fill-none stroke-current stroke-2"
              >
                <path strokeLinecap="round" strokeLinejoin="round" d="M3.5 8.5 6.5 11.5 12.5 4.5" />
              </svg>
              <span className="sr-only">Verified</span>
            </span>
          ) : (
            <span className="text-dim">No checksum</span>
          ),
      },
      {
        id: "actions",
        header: "Actions",
        meta: { label: "Actions" },
        enableSorting: false,
        enableHiding: false,
        cell: ({ row }) => {
          const f = row.original;
          return (
            <div className="flex flex-wrap gap-1.5">
              {getApiBase() || getApiToken() ? (
                <Button
                  size="sm"
                  onClick={() => {
                    if (!selected) return;
                    void downloadBackupFile(selected, f.file).catch((err: Error) =>
                      push("err", err.message),
                    );
                  }}
                >
                  Download
                </Button>
              ) : (
                <a
                  className={buttonClass("default", "sm")}
                  href={`/api/backups/${selected}/file?name=${encodeURIComponent(f.file)}`}
                >
                  Download
                </a>
              )}
              <Button
                size="sm"
                variant="danger"
                disabled={busy !== null}
                onClick={() => setConfirming(f)}
              >
                Restore
              </Button>
            </div>
          );
        },
      },
    ],
    [busy, push, selected],
  );

  const visibleFiles = useMemo(() => {
    let list = files;
    if (backupFilter === "checksum") list = list.filter((file) => file.hasChecksum);
    if (backupFilter === "unchecked") list = list.filter((file) => !file.hasChecksum);
    const normalizedQuery = query.trim().toLowerCase();
    if (normalizedQuery)
      list = list.filter((file) => file.file.toLowerCase().includes(normalizedQuery));
    return list;
  }, [backupFilter, files, query]);

  const filterCounts: Record<BackupFilter, number> = {
    all: files.length,
    checksum: files.filter((file) => file.hasChecksum).length,
    unchecked: files.filter((file) => !file.hasChecksum).length,
  };
  const hasActiveFilters = query.trim() !== "" || backupFilter !== "all";

  return (
    <>
      <div className="admin-section-heading">
        <div>
          <h2>Backup library</h2>
          <p>Create, download or restore a world snapshot.</p>
        </div>
        <Button variant="primary" disabled={!selected || busy !== null} onClick={createBackup}>
          {(selected && busyLabel(busy, selected)) ?? "Create backup now"}
        </Button>
      </div>

      <div className="mb-2 flex flex-wrap items-center gap-x-4 gap-y-2 border-y border-edge py-2.5">
        <select
          name="backup-server-filter"
          className={cn(inputClass, "w-full min-w-0 sm:w-auto sm:max-w-72")}
          value={selected ?? ""}
          onChange={(event) => {
            setSelected(event.target.value);
            setFiles([]);
          }}
          aria-label="Filter backups by server"
        >
          {servers.length === 0 && <option value="">No servers</option>}
          {servers.map((server) => (
            <option key={server.name} value={server.name}>
              {server.title}
            </option>
          ))}
        </select>
        <FilterSearch
          name="backup-search"
          placeholder="Search backup files"
          value={query}
          onChange={setQuery}
          label="Search backups"
        />
        <CountedFilterGroup
          label="Filter backups by checksum"
          value={backupFilter}
          onChange={setBackupFilter}
          options={BACKUP_FILTERS.map(([value, label]) => ({
            value,
            label,
            count: filterCounts[value],
          }))}
        />
      </div>

      {hasActiveFilters && (
        <div className="mb-3 flex justify-end">
          <button
            type="button"
            className="cursor-pointer border-0 bg-transparent px-1 text-[0.78rem] font-semibold text-dim underline underline-offset-3 hover:text-ink"
            onClick={() => {
              setQuery("");
              setBackupFilter("all");
            }}
          >
            Clear filters
          </button>
        </div>
      )}

      <div className="sr-only" aria-live="polite">
        {visibleFiles.length} backups match the current filters.
      </div>

      <DataTable
        data={visibleFiles}
        columns={columns}
        initialSorting={[{ id: "date", desc: true }]}
        externalFiltering
        emptyMessage={
          hasActiveFilters
            ? "No backups match the current filters."
            : selected
              ? "No backups for this server yet. Create the first one."
              : "Pick a server."
        }
      />

      {confirming && (
        <ConfirmModal
          title="Confirm restore"
          confirmLabel="Yes, restore"
          onConfirm={() => void restore(confirming)}
          onCancel={() => setConfirming(null)}
        >
          <p>
            This will restore <span className={MONO}>{confirming.file}</span> into{" "}
            <span className={MONO}>{selected}</span>.<br />
            <strong>The current world will be replaced</strong> by the backup contents. This cannot
            be undone.
          </p>
        </ConfirmModal>
      )}
    </>
  );
}
