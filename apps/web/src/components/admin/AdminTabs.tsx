// Tab bar of the control room: servers, backups and system panels. The active
// tab is mirrored into the location hash (#backups, #system).
import { useState } from "react";
import type { ToastPush } from "@/components/ui";
import { Button, cn } from "@/components/ui";
import { ServersTab } from "@/components/admin/ServersTab";
import { BackupsTab } from "@/components/admin/BackupsTab";
import { SystemTab } from "@/components/admin/SystemTab";

type Tab = "servers" | "backups" | "system";

const ADMIN_TABS: Tab[] = ["servers", "backups", "system"];

function initialTab(): Tab {
  if (typeof location === "undefined") return "servers";
  if (location.hash === "#backups" || location.hash === "#copias")
    return "backups";
  if (location.hash === "#system") return "system";
  return "servers";
}

function TabIcon({ tab }: { tab: Tab }) {
  if (tab === "servers") {
    return (
      <svg
        viewBox="0 0 16 16"
        aria-hidden="true"
        className="size-4 fill-none stroke-current stroke-[1.6]"
      >
        <rect x="2" y="2.5" width="12" height="4.5" rx="1" />
        <rect x="2" y="9" width="12" height="4.5" rx="1" />
        <path strokeLinecap="round" d="M4.5 4.75h.01M4.5 11.25h.01" />
      </svg>
    );
  }
  if (tab === "backups") {
    return (
      <svg
        viewBox="0 0 16 16"
        aria-hidden="true"
        className="size-4 fill-none stroke-current stroke-[1.6]"
      >
        <path d="M2.5 4.5h11v9h-11z" />
        <path d="M2.5 4.5 4 2.5h8l1.5 2" />
        <path strokeLinecap="round" d="M6.5 8.5h3" />
      </svg>
    );
  }
  return (
    <svg
      viewBox="0 0 16 16"
      aria-hidden="true"
      className="size-4 fill-none stroke-current stroke-[1.6]"
    >
      <rect x="2.5" y="2.5" width="11" height="11" rx="1.5" />
      <path strokeLinecap="round" d="M5.5 6h5M5.5 8.5h5M5.5 11h3" />
    </svg>
  );
}

export function AdminTabs({
  onLogout,
  push,
}: {
  onLogout: () => void;
  push: ToastPush;
}) {
  const [tab, setTab] = useState<Tab>(initialTab);

  const selectTab = (next: Tab) => {
    setTab(next);
    history.replaceState(
      null,
      "",
      next === "servers" ? location.pathname : `#${next}`,
    );
  };

  return (
    <>
      <section className="page-heading" aria-labelledby="admin-title">
        <div>
          <h1 id="admin-title">Control room</h1>
          <p>
            Manage server lifecycle, world backups and cluster or host resources
            from one place.
          </p>
        </div>
        <Button variant="ghost" onClick={onLogout}>
          Sign out
        </Button>
      </section>
      <div className="mb-6 flex flex-wrap items-center justify-between gap-3 border-b border-edge2">
        <div role="tablist" aria-label="Admin sections" className="flex gap-1">
          {ADMIN_TABS.map((t) => (
            <button
              key={t}
              type="button"
              role="tab"
              id={`admin-${t}-tab`}
              aria-controls={`admin-${t}-panel`}
              aria-selected={tab === t}
              className={cn(
                "relative inline-flex min-h-11 cursor-pointer items-center gap-2 border-0 bg-transparent px-4 font-sans text-sm font-semibold transition-colors duration-150 after:absolute after:inset-x-2 after:bottom-0 after:h-0.5 after:rounded-full after:bg-transparent",
                tab === t ? "text-ink after:bg-ok" : "text-dim hover:text-ink",
              )}
              onClick={() => selectTab(t)}
              onKeyDown={(event) => {
                if (event.key !== "ArrowLeft" && event.key !== "ArrowRight")
                  return;
                event.preventDefault();
                const offset = event.key === "ArrowRight" ? 1 : -1;
                const next =
                  ADMIN_TABS[
                    (ADMIN_TABS.indexOf(t) + offset + ADMIN_TABS.length) %
                      ADMIN_TABS.length
                  ];
                selectTab(next);
                requestAnimationFrame(() =>
                  document.getElementById(`admin-${next}-tab`)?.focus(),
                );
              }}
            >
              <TabIcon tab={t} />
              {t === "servers"
                ? "Servers"
                : t === "backups"
                  ? "Backups"
                  : "System"}
            </button>
          ))}
        </div>
      </div>
      <div
        role="tabpanel"
        id={`admin-${tab}-panel`}
        aria-labelledby={`admin-${tab}-tab`}
      >
        {tab === "servers" && <ServersTab push={push} />}
        {tab === "backups" && <BackupsTab push={push} />}
        {tab === "system" && <SystemTab />}
      </div>
    </>
  );
}
