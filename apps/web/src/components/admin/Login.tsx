// Admin sign-in screen: credentials form with show/hide toggle and shared
// management API endpoint configuration.
import { useEffect, useState, type FormEvent } from "react";
import {
  api,
  DEFAULT_REMOTE_API_BASE,
  getApiBase,
  isStaticPanel,
  setApiBase,
  setApiToken,
  subscribeApiBase,
} from "@/lib/client";
import { ApiEndpointControl } from "@/components/ApiEndpointControl";
import { cn } from "@minecraft-servers/ui/cn";
import { Button } from "@minecraft-servers/ui/button";
import { Field, inputClass } from "@/components/ui";

export function Login({ onDone }: { onDone: () => void }) {
  const staticMode = isStaticPanel();
  const [apiBase, setApiBaseState] = useState(getApiBase);
  const [apiUrl, setApiUrl] = useState(() => getApiBase() || DEFAULT_REMOTE_API_BASE);
  const [user, setUser] = useState("admin");
  const [password, setPassword] = useState("");
  const [showPass, setShowPass] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [sending, setSending] = useState(false);

  useEffect(() => {
    return subscribeApiBase(() => {
      const next = getApiBase();
      setApiBaseState(next);
      setApiUrl(next || DEFAULT_REMOTE_API_BASE);
    });
  }, []);

  const remoteMode = staticMode || Boolean(apiBase);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setSending(true);
    setError(null);
    try {
      if (staticMode) {
        setApiBase(apiUrl);
      }
      const res = await api<{ ok?: boolean; token?: string }>("/api/auth/login", {
        method: "POST",
        json: remoteMode ? { token: password } : { user, password },
      });
      if (res.token) {
        setApiToken(res.token);
      } else if (remoteMode) {
        setApiToken(password);
      }
      onDone();
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setSending(false);
    }
  };

  return (
    <section
      className="mx-auto mt-3 grid w-full max-w-[800px] gap-5 md:mt-12 md:grid-cols-[minmax(0,1.3fr)_minmax(0,1fr)] md:gap-8"
      aria-labelledby="admin-sign-in"
    >
      <div className="min-w-0 rounded-xl border border-edge bg-panel p-5 sm:p-7">
        <div className="page-heading mb-5">
          <div className="min-w-0">
            <h1 id="admin-sign-in">{remoteMode ? "Connect to mcservers" : "Admin sign in"}</h1>
            <p>
              {remoteMode
                ? "Enter your management API URL and token."
                : "Use your panel credentials to continue."}
            </p>
          </div>
        </div>
        <form className="flex flex-col gap-4" onSubmit={submit}>
          {error && (
            <p
              role="alert"
              className="m-0 rounded-lg border border-bad/45 bg-bad/10 px-3.5 py-2 text-sm text-ink"
            >
              {error}
            </p>
          )}
          {staticMode ? (
            <Field label="Management API URL">
              <input
                className={inputClass}
                name="apiUrl"
                type="url"
                spellCheck={false}
                placeholder={DEFAULT_REMOTE_API_BASE}
                value={apiUrl}
                onChange={(e) => setApiUrl(e.target.value)}
                required
              />
            </Field>
          ) : !remoteMode ? (
            <Field label="Username">
              <input
                className={inputClass}
                name="username"
                spellCheck={false}
                value={user}
                onChange={(e) => setUser(e.target.value)}
                autoComplete="username"
                required
              />
            </Field>
          ) : null}
          {/* Not Field(): a <label> cannot wrap the show-password button. */}
          <div className="flex flex-col gap-1.5 text-[0.84rem] text-dim">
            <label htmlFor="admin-password" className="font-medium">
              {remoteMode ? "API Token" : "Password"}
            </label>
            <div className="relative">
              <input
                id="admin-password"
                className={cn(inputClass, "w-full pr-16")}
                name="password"
                type={showPass ? "text" : "password"}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                autoComplete="current-password"
                required
              />
              <button
                type="button"
                onClick={() => setShowPass((v) => !v)}
                aria-pressed={showPass}
                aria-label={showPass ? "Hide credentials" : "Show credentials"}
                className="absolute inset-y-0 right-1.5 my-auto h-7 cursor-pointer rounded-md border-0 bg-transparent px-2 font-sans text-[0.78rem] font-semibold text-dim transition-colors duration-150 hover:bg-raise hover:text-ink"
              >
                {showPass ? "Hide" : "Show"}
              </button>
            </div>
          </div>
          <Button className="mt-1 w-full" variant="primary" type="submit" disabled={sending}>
            {sending ? "Checking…" : remoteMode ? "Connect" : "Sign in"}
          </Button>
        </form>
      </div>
      <aside className="flex min-w-0 flex-col items-start gap-3 border-t border-edge pt-4 md:border-t-0 md:border-l md:py-5 md:pl-7">
        <h2 className="m-0 text-lg font-bold tracking-tight">Your control room is protected.</h2>
        <p className="m-0 text-sm leading-relaxed text-dim">
          {remoteMode ? (
            <>
              Run <code className="font-mono text-ink">mcservers serve</code> on your host and
              connect to your management API URL with the Bearer token.
            </>
          ) : (
            "Sign in to start and stop servers, inspect live logs, run RCON commands, and manage world backups."
          )}
        </p>
        {!staticMode && <ApiEndpointControl className="min-w-0" />}
      </aside>
    </section>
  );
}
