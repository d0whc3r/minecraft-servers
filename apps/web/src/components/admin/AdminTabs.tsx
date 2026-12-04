// Tab bar of the control room: servers, backups and system panels. The active
// tab is mirrored into the location hash (#backups, #system).
import { useState } from "react";
import type { ToastPush } from "@/components/ui";
import { Button, cn } from "@/components/ui";
import { ApiEndpointControl } from "@/components/ApiEndpointControl";
import { ServersTab } from "@/components/admin/ServersTab";
import { BackupsTab } from "@/components/admin/BackupsTab";
import { SystemTab } from "@/components/admin/SystemTab";

type Tab = "servers" | "backups" | "system";

const ADMIN_TABS: Tab[] = ["servers", "backups", "system"];

function initialTab(): Tab {
  if (typeof location === "undefined") return "servers";
  if (location.hash === "#backups" || location.hash === "#copias") return "backups";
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

export function AdminTabs({ onLogout, push }: { onLogout: () => void; push: ToastPush }) {
  const [tab, setTab] = useState<Tab>(initialTab);

  const selectTab = (next: Tab) => {
    setTab(next);
    history.replaceState(null, "", next === "servers" ? location.pathname : `#${next}`);
  };

  return (
    <>
      <section className="page-heading mb-3 sm:mb-5" aria-labelledby="admin-title">
        <div>
          <h1 id="admin-title">Control room</h1>
          <p>
            Manage server lifecycle, world backups and cluster or host resources from one place.
          </p>
        </div>
        <div className="flex min-w-0 flex-wrap items-center gap-2">
          <ApiEndpointControl className="min-w-0" />
          <Button variant="ghost" size="sm" onClick={onLogout}>
            Sign out
          </Button>
        </div>
      </section>
      <div className="mb-4 border-b border-edge sm:mb-6">
        <div role="tablist" aria-label="Admin sections" className="grid grid-cols-3 gap-1 sm:flex">
          {ADMIN_TABS.map((t) => (
            <button
              key={t}
              type="button"
              role="tab"
              id={`admin-${t}-tab`}
              aria-controls={`admin-${t}-panel`}
              aria-selected={tab === t}
              tabIndex={tab === t ? 0 : -1}
              className={cn(
                "relative inline-flex min-h-11 cursor-pointer items-center justify-center gap-1.5 rounded-t-md border-0 px-2 font-sans text-sm font-semibold transition-colors duration-150 sm:px-4",
                tab === t
                  ? "bg-raise text-ok after:absolute after:inset-x-0 after:bottom-0 after:h-0.5 after:bg-ok"
                  : "bg-transparent text-dim hover:bg-panel hover:text-ink",
              )}
              onClick={() => selectTab(t)}
              onKeyDown={(event) => {
                if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
                event.preventDefault();
                const offset = event.key === "ArrowRight" ? 1 : -1;
                const next =
                  ADMIN_TABS[
                    (ADMIN_TABS.indexOf(t) + offset + ADMIN_TABS.length) % ADMIN_TABS.length
                  ];
                selectTab(next);
                requestAnimationFrame(() => document.getElementById(`admin-${next}-tab`)?.focus());
              }}
            >
              <TabIcon tab={t} />
              {t === "servers" ? "Servers" : t === "backups" ? "Backups" : "System"}
            </button>
          ))}
        </div>
      </div>
      <div role="tabpanel" id={`admin-${tab}-panel`} aria-labelledby={`admin-${tab}-tab`}>
        {tab === "servers" && <ServersTab push={push} />}
        {tab === "backups" && <BackupsTab push={push} />}
        {tab === "system" && <SystemTab />}
      </div>
    </>
  );
}
