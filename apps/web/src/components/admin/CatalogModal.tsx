// Official catalog modal: browse official server profiles and enable or disable
// them with one click so they appear in both Admin and the Overview dashboard.
import { externalLinkProps } from "@minecraft-servers/ui/external-link";
import { useEffect, useMemo, useState } from "react";
import type { CatalogProfile, ServerStatus } from "@/types";
import { api } from "@/lib/client";
import {
  CATALOG_STATUS_OPTIONS,
  catalogStatusCounts,
  filterCatalogProfiles,
  officialCatalogProfiles,
  profilePlatformLabel,
  type CatalogStatusFilter,
} from "@/lib/catalogFilters";
import { cn } from "@minecraft-servers/ui/cn";
import { Button } from "@minecraft-servers/ui/button";
import {
  CountedFilterGroup,
  FilterSearch,
  inputClass,
  Modal,
  MONO,
  type ToastPush,
} from "@/components/ui";

type CatalogState =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; profiles: CatalogProfile[] };

export function CatalogModal({
  servers,
  onClose,
  onChanged,
  push,
}: {
  servers: ServerStatus[];
  onClose: () => void;
  onChanged: () => void;
  push: ToastPush;
}) {
  const [catalog, setCatalog] = useState<CatalogState>({ status: "loading" });
  const [loadAttempt, setLoadAttempt] = useState(0);
  const [query, setQuery] = useState("");
  const [platformFilter, setPlatformFilter] = useState("");
  const [statusFilter, setStatusFilter] = useState<CatalogStatusFilter>("all");
  const [busyId, setBusyId] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    api<{ profiles?: CatalogProfile[] }>("/api/servers", { signal: controller.signal })
      .then(({ profiles = [] }) => {
        if (controller.signal.aborted) return;
        setCatalog({ status: "ready", profiles });
      })
      .catch((err: Error) => {
        if (!controller.signal.aborted) {
          setCatalog({ status: "error", message: err.message });
        }
      });
    return () => controller.abort();
  }, [loadAttempt]);

  const serversByName = useMemo(
    () => new Map(servers.map((server) => [server.name, server])),
    [servers],
  );
  const enabledNames = useMemo(() => new Set(serversByName.keys()), [serversByName]);

  const allProfiles = useMemo(
    () => (catalog.status === "ready" ? officialCatalogProfiles(catalog.profiles) : []),
    [catalog],
  );

  const platforms = useMemo(
    () =>
      [...new Set(allProfiles.map((profile) => profilePlatformLabel(profile)))].sort((a, b) =>
        a.localeCompare(b),
      ),
    [allProfiles],
  );

  const counts = useMemo(
    () => catalogStatusCounts(allProfiles, enabledNames),
    [allProfiles, enabledNames],
  );

  const visibleProfiles = useMemo(
    () =>
      filterCatalogProfiles(allProfiles, enabledNames, {
        query,
        platform: platformFilter,
        status: statusFilter,
      }),
    [allProfiles, enabledNames, query, platformFilter, statusFilter],
  );

  const toggleProfile = async (profile: CatalogProfile, currentlyEnabled: boolean) => {
    if (busyId !== null) return;
    setBusyId(profile.id);
    setActionError(null);
    try {
      if (currentlyEnabled) {
        await api(`/api/servers/${profile.id}`, { method: "DELETE" });
        push(
          "ok",
          `Disabled ${profile.id}`,
          "Removed from Admin and Overview. World data and backups on disk are kept.",
        );
      } else {
        await api("/api/servers", {
          method: "POST",
          json: { name: profile.id, profile: profile.selector },
        });
        push(
          "ok",
          `Enabled ${profile.id}`,
          "Added with its full official configuration. It now appears in Admin and Overview.",
        );
      }
      onChanged();
    } catch (err) {
      const msg = (err as Error).message;
      setActionError(msg);
      push("err", `${currentlyEnabled ? "Disable" : "Enable"} ${profile.id}: error`, msg);
    } finally {
      setBusyId(null);
    }
  };

  const hasFilters = query.trim() !== "" || platformFilter !== "" || statusFilter !== "all";

  return (
    <Modal title="Official server catalog" onClose={onClose} dismissible={busyId === null} wide>
      <div className="flex flex-col gap-3.5">
        <p className="m-0 text-[0.88rem] text-dim">
          Enable official servers to list them in Admin and the Overview dashboard with their full
          official configuration. Disabling removes the server from the list while keeping world
          data and backups on disk.
        </p>

        {actionError && (
          <p
            role="alert"
            className="m-0 rounded-lg border border-bad/50 bg-bad/10 px-3.5 py-2 text-[0.88rem]"
          >
            {actionError}
          </p>
        )}

        {catalog.status === "loading" && (
          <p role="status" className="m-0 py-6 text-center text-sm text-dim">
            Loading official catalog…
          </p>
        )}

        {catalog.status === "error" && (
          <div className="rounded-lg border border-bad/50 bg-bad/10 px-3.5 py-2.5">
            <p role="alert" className="mb-2 text-sm">
              Could not load official catalog: {catalog.message}
            </p>
            <Button
              onClick={() => {
                setCatalog({ status: "loading" });
                setLoadAttempt((attempt) => attempt + 1);
              }}
            >
              Retry
            </Button>
          </div>
        )}

        {catalog.status === "ready" && (
          <>
            <div className="flex flex-wrap items-center gap-2.5 border-y border-edge py-2.5">
              <FilterSearch
                name="catalog-search"
                placeholder="Search modpacks, versions or platforms"
                value={query}
                onChange={setQuery}
                label="Search official catalog"
              />
              <CountedFilterGroup
                label="Filter official catalog by status"
                value={statusFilter}
                onChange={setStatusFilter}
                options={CATALOG_STATUS_OPTIONS.map(([value, label]) => ({
                  value,
                  label,
                  count: counts[value],
                }))}
              />
              <select
                name="catalog-platform-filter"
                className={cn(inputClass, "min-w-0 flex-1 sm:max-w-44")}
                value={platformFilter}
                onChange={(event) => setPlatformFilter(event.target.value)}
                aria-label="Filter official catalog by platform"
              >
                <option value="">Platform: all</option>
                {platforms.map((platform) => (
                  <option key={platform} value={platform}>
                    {platform}
                  </option>
                ))}
              </select>
              {hasFilters && (
                <button
                  type="button"
                  className="ml-auto cursor-pointer border-0 bg-transparent px-2 py-1.5 text-[0.8rem] font-semibold text-dim underline underline-offset-3 hover:text-ink"
                  onClick={() => {
                    setQuery("");
                    setPlatformFilter("");
                    setStatusFilter("all");
                  }}
                >
                  Clear filters
                </button>
              )}
            </div>

            {visibleProfiles.length === 0 ? (
              <p className="m-0 py-8 text-center text-sm text-dim">
                {allProfiles.length === 0
                  ? "No official profiles are available."
                  : "No official servers match the current filters."}
              </p>
            ) : (
              <ul className="m-0 flex max-h-[52dvh] list-none flex-col divide-y divide-edge2 overflow-y-auto rounded-xl border border-edge bg-raise/40 p-0">
                {visibleProfiles.map((profile) => {
                  const server = serversByName.get(profile.id);
                  const isEnabled = Boolean(server);
                  const isRunning = server?.state === "running" || server?.state === "starting";
                  const isBuiltIn = Boolean(server && !server.custom);
                  const isBusy = busyId === profile.id;
                  const platform = profilePlatformLabel(profile);

                  return (
                    <li
                      key={profile.selector}
                      className="flex flex-wrap items-center justify-between gap-3 px-4 py-3"
                    >
                      <div className="min-w-0 flex-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="font-semibold text-ink">
                            {profile.title || profile.id}
                          </span>
                          <span className={cn(MONO, "text-[0.78rem] text-dim")}>{profile.id}</span>
                          {isEnabled && (
                            <span className="rounded-full border border-ok/40 bg-ok/15 px-2 py-0.5 text-[0.72rem] font-semibold text-ok">
                              {isRunning ? "Running" : "Enabled"}
                            </span>
                          )}
                        </div>
                        <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-[0.8rem] text-dim">
                          <span>{platform}</span>
                          {profile.version && <span className={MONO}>{profile.version}</span>}
                          {profile.memory && <span className={MONO}>{profile.memory}</span>}
                          {profile.modUrl && (
                            <a
                              href={profile.modUrl}
                              {...externalLinkProps}
                              className="text-dim underline underline-offset-2 hover:text-ink"
                            >
                              Modpack page
                              <span className="sr-only"> (opens in a new tab)</span>
                            </a>
                          )}
                        </div>
                      </div>

                      <div className="flex shrink-0 items-center gap-2">
                        {isBuiltIn ? (
                          <span className="rounded-md border border-edge px-2.5 py-1 text-[0.78rem] font-medium text-dim">
                            Built-in
                          </span>
                        ) : isRunning ? (
                          <Button
                            size="sm"
                            disabled
                            title="Stop the server before disabling it from the catalog"
                          >
                            Stop first
                          </Button>
                        ) : (
                          <Button
                            size="sm"
                            variant={isEnabled ? "default" : "primary"}
                            disabled={busyId !== null}
                            aria-pressed={isEnabled}
                            onClick={() => toggleProfile(profile, isEnabled)}
                          >
                            {isBusy
                              ? isEnabled
                                ? "Disabling…"
                                : "Enabling…"
                              : isEnabled
                                ? "Disable"
                                : "Enable"}
                          </Button>
                        )}
                      </div>
                    </li>
                  );
                })}
              </ul>
            )}
          </>
        )}

        <div className="flex justify-end">
          <Button onClick={onClose} disabled={busyId !== null}>
            Done
          </Button>
        </div>
      </div>
    </Modal>
  );
}
