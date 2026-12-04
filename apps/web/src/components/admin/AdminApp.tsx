// Admin area root: login gate, then the tabbed control room.
import { useEffect, useState } from "react";
import type { AuthMe } from "@/types";
import { api, setApiToken } from "@/lib/client";
import { useToasts } from "@/components/ui";
import { Login } from "@/components/admin/Login";
import { AdminTabs } from "@/components/admin/AdminTabs";

export default function AdminApp() {
  const [me, setMe] = useState<AuthMe | null>(null);
  const { push, list: toasts } = useToasts();

  useEffect(() => {
    api<AuthMe>("/api/auth/me")
      .then(setMe)
      .catch(() => setMe({ authed: false, user: null, publicView: true }));
  }, []);

  if (!me) {
    return (
      <div className="flex flex-col gap-5 py-4" aria-busy="true" aria-label="Loading">
        <div className="flex items-end justify-between gap-4">
          <div className="flex flex-col gap-2">
            <div className="skeleton h-8 w-48" />
            <div className="skeleton h-4 w-80 max-w-full" />
          </div>
          <div className="skeleton h-9 w-24" />
        </div>
        <div className="skeleton h-11 w-72" />
        <div className="skeleton h-64 w-full rounded-xl" />
      </div>
    );
  }
  if (!me.authed)
    return <Login onDone={() => setMe({ authed: true, user: "admin", publicView: true })} />;
  return (
    <>
      <AdminTabs
        onLogout={async () => {
          await api("/api/auth/logout", { method: "POST", json: {} }).catch(() => undefined);
          setApiToken("");
          setMe({ authed: false, user: null, publicView: true });
        }}
        push={push}
      />
      {toasts}
    </>
  );
}
