// Admin area root: login gate, then the tabbed control room.
import { useEffect, useRef, useState } from "react";
import type { AuthMe } from "@/types";
import { api, getApiBase, setApiToken, subscribeApiBase } from "@/lib/client";
import { useToasts } from "@/components/ui";
import { Login } from "@/components/admin/Login";
import { AdminTabs } from "@/components/admin/AdminTabs";

export default function AdminApp() {
  const [me, setMe] = useState<AuthMe | null>(null);
  const [apiBase, setApiBaseState] = useState(getApiBase);
  const authCheck = useRef<AbortController | null>(null);
  const { toasts, list: toastList } = useToasts();

  useEffect(() => {
    return subscribeApiBase(() => {
      authCheck.current?.abort();
      setMe(null);
      setApiBaseState(getApiBase());
    });
  }, []);

  useEffect(() => {
    const request = new AbortController();
    authCheck.current = request;
    api<AuthMe>("/api/auth/me", { signal: request.signal })
      .then((res) => {
        if (!request.signal.aborted) setMe(res);
      })
      .catch((error) => {
        if (request.signal.aborted) return;
        console.error("Could not check the admin session", error);
        setMe({ authed: false, user: null, publicView: true });
      });
    return () => request.abort();
  }, [apiBase]);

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
    return (
      <Login
        onDone={() => {
          authCheck.current?.abort();
          setMe({ authed: true, user: "admin", publicView: true });
        }}
      />
    );
  return (
    <>
      <AdminTabs
        onLogout={async () => {
          await api("/api/auth/logout", { method: "POST", json: {} }).catch(() => undefined);
          setApiToken("");
          setMe({ authed: false, user: null, publicView: true });
        }}
        toasts={toasts}
      />
      {toastList}
    </>
  );
}
