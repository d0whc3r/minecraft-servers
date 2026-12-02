// System tab: live host or cluster resources (memory, disk, CPU, runtime).
import { useEffect, useState } from "react";
import type { SystemInfo } from "@/types";
import { api, formatBytes, formatUptime, startPolling } from "@/lib/client";
import { cn, Meter, MONO } from "@/components/ui";

export function SystemTab() {
  const [info, setInfo] = useState<SystemInfo | null>(null);

  useEffect(() => {
    return startPolling(async () => {
      try {
        setInfo(await api<SystemInfo>("/api/system"));
      } catch {
        /* transient */
      }
    }, 5000);
  }, []);

  if (!info) {
    return (
      <div
        className="grid grid-cols-[repeat(auto-fit,minmax(260px,1fr))] gap-4"
        aria-busy="true"
        aria-label="Reading host information"
      >
        {Array.from({ length: 4 }).map((_, index) => (
          <div
            key={index}
            className="flex min-h-40 flex-col gap-3 rounded-xl border border-edge2 bg-panel p-5"
          >
            <div className="skeleton h-4 w-24" />
            <div className="skeleton h-6 w-40" />
            <div className="skeleton mt-auto h-2 w-full" />
          </div>
        ))}
      </div>
    );
  }

  const memUsed = info.memTotalBytes - info.memFreeBytes;
  const diskUsed = info.diskTotalBytes - info.diskFreeBytes;
  const pct = (a: number, b: number) =>
    b > 0 ? Math.min(100, Math.round((a / b) * 100)) : 0;
  const memPct = pct(memUsed, info.memTotalBytes);
  const diskPct = pct(diskUsed, info.diskTotalBytes);
  const isK8s = info.runtime === "kubernetes";

  return (
    <>
      <div className="mb-5">
        <h2 className="m-0 text-[1.1rem] font-bold tracking-[-0.015em]">
          {isK8s ? "Cluster & panel resources" : "Host resources"}
        </h2>
        <p className="mt-1 mb-0 text-[0.85rem] text-dim">
          {isK8s
            ? "Live capacity and Kubernetes runtime information for this control panel."
            : "Live capacity and runtime information for this machine."}
        </p>
      </div>
      <div className="grid grid-cols-[repeat(auto-fit,minmax(260px,1fr))] gap-4">
        <section className="flex min-h-40 flex-col justify-between gap-3 rounded-xl border border-edge bg-panel p-5">
          <div className="flex items-baseline justify-between gap-2">
            <h3 className="m-0 text-[0.92rem] font-semibold text-dim">
              Memory
            </h3>
            <span className={cn("text-lg font-bold text-ink", MONO)}>
              {memPct}%
            </span>
          </div>
          <p className={cn("m-0 text-sm text-dim", MONO)}>
            {formatBytes(memUsed)} / {formatBytes(info.memTotalBytes)}
          </p>
          <Meter value={memPct} />
        </section>

        <section className="flex min-h-40 flex-col justify-between gap-3 rounded-xl border border-edge bg-panel p-5">
          <div className="flex items-baseline justify-between gap-2">
            <h3 className="m-0 text-[0.92rem] font-semibold text-dim">
              Disk (project data)
            </h3>
            <span className={cn("text-lg font-bold text-ink", MONO)}>
              {diskPct}%
            </span>
          </div>
          <p className={cn("m-0 text-sm text-dim", MONO)}>
            {formatBytes(diskUsed)} / {formatBytes(info.diskTotalBytes)}
          </p>
          <Meter value={diskPct} />
        </section>

        <section className="flex min-h-40 flex-col justify-between gap-3 rounded-xl border border-edge bg-panel p-5">
          <div className="flex items-baseline justify-between gap-2">
            <h3 className="m-0 text-[0.92rem] font-semibold text-dim">CPU</h3>
            <span className={cn("text-sm font-semibold text-ink", MONO)}>
              {info.cpuCount} cores
            </span>
          </div>
          <p className="m-0 truncate text-sm text-dim" title={info.cpuModel}>
            {info.cpuModel}
          </p>
          <p className={cn("m-0 text-xs text-dim", MONO)}>
            load avg: {info.loadAvg.map((l) => l.toFixed(2)).join(" / ")}
          </p>
        </section>

        <section className="flex min-h-40 flex-col gap-3 rounded-xl border border-edge bg-panel p-5">
          <h3 className="m-0 text-[0.92rem] font-semibold text-dim">
            Environment
          </h3>
          <dl className="m-0 grid grid-cols-[auto_1fr] gap-x-4 gap-y-1.5 text-xs">
            <dt className="text-dim">Host</dt>
            <dd className={cn("m-0 truncate text-right text-ink", MONO)}>
              {info.hostname} ({info.platform}/{info.arch})
            </dd>
            <dt className="text-dim">{isK8s ? "Kubernetes" : "Docker"}</dt>
            <dd className={cn("m-0 truncate text-right text-ink", MONO)}>
              {info.dockerVersion ?? "unavailable"}
            </dd>
            {isK8s && info.namespace && (
              <>
                <dt className="text-dim">Namespace</dt>
                <dd className={cn("m-0 truncate text-right text-ok", MONO)}>
                  {info.namespace}
                </dd>
              </>
            )}
            <dt className="text-dim">Node</dt>
            <dd className={cn("m-0 truncate text-right text-ink", MONO)}>
              {info.nodeVersion}
            </dd>
            <dt className="text-dim">Uptime</dt>
            <dd className={cn("m-0 truncate text-right text-ink", MONO)}>
              {formatUptime(info.hostUptimeSec)}
            </dd>
          </dl>
        </section>
      </div>
    </>
  );
}
