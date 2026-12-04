// Admin sign-in screen: credentials form with show/hide toggle and optional
// remote management API endpoint when hosted statically (e.g. GitHub Pages).
import { useState, type FormEvent } from "react";
import {
  api,
  DEFAULT_REMOTE_API_BASE,
  getApiBase,
  isStaticPanel,
  setApiBase,
  setApiToken,
} from "@/lib/client";
import { Button, cn, Field, inputClass } from "@/components/ui";

export function Login({ onDone }: { onDone: () => void }) {
  const staticMode = isStaticPanel();
  const [apiUrl, setApiUrl] = useState(() => getApiBase() || DEFAULT_REMOTE_API_BASE);
  const [user, setUser] = useState("admin");
  const [password, setPassword] = useState("");
  const [showPass, setShowPass] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [sending, setSending] = useState(false);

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
        json: staticMode ? { token: password } : { user, password },
      });
      if (res.token) {
        setApiToken(res.token);
      } else if (staticMode) {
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
    <section className="mx-auto mt-[clamp(1rem,7vh,4.5rem)] grid w-full max-w-[840px] overflow-hidden rounded-2xl border border-edge bg-panel md:grid-cols-[1.05fr_1fr]">
      <div className="flex min-h-96 flex-col justify-between border-r border-edge2 bg-raise/45 p-8 max-md:min-h-56 max-md:border-r-0 max-md:border-b">
        <span className="grid size-11 place-items-center rounded-xl border border-ok/25 bg-ok/10 text-ok">
          <svg
            viewBox="0 0 24 24"
            className="size-5 fill-none stroke-current stroke-[1.7]"
            aria-hidden="true"
          >
            <path d="M12 3 5 6v5.5c0 4.4 2.7 7.4 7 9.5 4.3-2.1 7-5.1 7-9.5V6l-7-3Z" />
            <path d="M9.3 11.2V9.8a2.7 2.7 0 0 1 5.4 0v1.4M8.5 11.2h7v5h-7z" />
          </svg>
        </span>
        <div>
          <h1 className="m-0 max-w-xs text-[1.75rem] leading-[1.15] font-bold tracking-[-0.025em] sm:text-[2rem]">
            Your control room is protected.
          </h1>
          <p className="mt-3 mb-0 max-w-sm text-[0.92rem] leading-relaxed text-dim">
            {staticMode
              ? "Run `mcservers serve` on your host and connect to http://127.0.0.1:8080 (or your HTTPS endpoint) with the Bearer token."
              : "Sign in to start and stop servers, inspect live logs, run RCON commands, and manage world backups."}
          </p>
        </div>
      </div>
      <form className="flex flex-col justify-center gap-4 p-8 max-sm:p-5" onSubmit={submit}>
        <div className="mb-1">
          <h2 className="m-0 text-[1.2rem] font-bold tracking-[-0.02em]">
            {staticMode ? "Connect to mcservers" : "Admin sign in"}
          </h2>
          <p className="mt-1 mb-0 text-sm text-dim">
            {staticMode
              ? "Enter your local or HTTPS management API URL and token."
              : "Use your panel credentials to continue."}
          </p>
        </div>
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
        ) : (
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
        )}
        {/* Not Field(): a <label> cannot wrap the show-password button. */}
        <div className="flex flex-col gap-1.5 text-[0.84rem] text-dim">
          <label htmlFor="admin-password" className="font-medium">
            {staticMode ? "API Token" : "Password"}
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
          {sending ? "Checking…" : staticMode ? "Connect" : "Sign in"}
        </Button>
      </form>
    </section>
  );
}
