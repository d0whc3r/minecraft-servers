// Tab bar of the control room: servers, backups and system panels. The active
// tab is mirrored into the location hash (#backups, #system).
import { useState } from "react";
import { ArchiveIcon, ServerIcon, SquareActivityIcon } from "lucide-react";
import type { ToastApi } from "@/components/ui";
import { handleTabKey } from "@minecraft-servers/ui/tabs";
import { Button } from "@minecraft-servers/ui/button";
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

const TAB_ICONS = { servers: ServerIcon, backups: ArchiveIcon, system: SquareActivityIcon };

function TabIcon({ tab }: { tab: Tab }) {
  const Icon = TAB_ICONS[tab];
  return <Icon className="size-4" aria-hidden="true" />;
}

export function AdminTabs({ onLogout, toasts }: { onLogout: () => void; toasts: ToastApi }) {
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
        <div
          role="tablist"
          aria-label="Admin sections"
          className="grid grid-cols-3 gap-1 sm:flex"
          onKeyDown={(event) => handleTabKey(event.nativeEvent)}
        >
          {ADMIN_TABS.map((t) => (
            <button
              key={t}
              type="button"
              role="tab"
              id={`admin-${t}-tab`}
              aria-controls={`admin-${t}-panel`}
              aria-selected={tab === t}
              tabIndex={tab === t ? 0 : -1}
              className="mc-choice text-sm font-semibold"
              onClick={() => selectTab(t)}
            >
              <TabIcon tab={t} />
              {t === "servers" ? "Servers" : t === "backups" ? "Backups" : "System"}
            </button>
          ))}
        </div>
      </div>
      {ADMIN_TABS.map((section) => (
        <div
          key={section}
          role="tabpanel"
          id={`admin-${section}-panel`}
          aria-labelledby={`admin-${section}-tab`}
          hidden={tab !== section}
        >
          {tab === section && section === "servers" && <ServersTab toasts={toasts} />}
          {tab === section && section === "backups" && <BackupsTab toasts={toasts} />}
          {tab === section && section === "system" && <SystemTab />}
        </div>
      ))}
    </>
  );
}
