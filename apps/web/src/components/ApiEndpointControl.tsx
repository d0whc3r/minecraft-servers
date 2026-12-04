// Shared API endpoint indicator and modal editor used by both Overview and Admin.
import { useEffect, useState, type FormEvent } from "react";
import {
  DEFAULT_REMOTE_API_BASE,
  getApiBase,
  isStaticPanel,
  setApiBase,
  subscribeApiBase,
} from "@/lib/client";
import { cn } from "@minecraft-servers/ui/cn";
import { Button } from "@minecraft-servers/ui/button";
import { Field, inputClass, Modal, MONO } from "@/components/ui";

export function ApiEndpointControl({
  triggerLabel,
  className,
}: {
  triggerLabel?: string;
  className?: string;
}) {
  const staticMode = isStaticPanel();
  const [current, setCurrent] = useState(getApiBase);
  const [open, setOpen] = useState(false);
  const [draft, setDraft] = useState("");
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    return subscribeApiBase(() => setCurrent(getApiBase()));
  }, []);

  const openModal = () => {
    setDraft(current);
    setError(null);
    setOpen(true);
  };

  const handleSave = (event: FormEvent) => {
    event.preventDefault();
    setError(null);
    try {
      const next = setApiBase(draft);
      setCurrent(next);
      setOpen(false);
    } catch (err) {
      setError((err as Error).message);
    }
  };

  const handleReset = () => {
    setError(null);
    const next = setApiBase("");
    setCurrent(next);
    setOpen(false);
  };

  const displayTarget = current || "Same origin";
  const defaultHint = staticMode
    ? `Leave empty to reset to ${DEFAULT_REMOTE_API_BASE}. For remote hosts over HTTPS, use a Cloudflare Named Tunnel (mcservers serve --tunnel-token) or Tailscale Serve.`
    : "Leave empty to use this panel's built-in API (same origin), or enter a remote mcservers serve / Cloudflare Tunnel URL.";

  return (
    <>
      <Button
        variant="ghost"
        size="sm"
        className={cn("max-w-[260px]", className)}
        onClick={openModal}
        title={`API URL: ${displayTarget}`}
        aria-label={
          triggerLabel
            ? `${triggerLabel} (${displayTarget})`
            : `Configure API URL (${displayTarget})`
        }
      >
        <svg
          viewBox="0 0 16 16"
          aria-hidden="true"
          className="size-3.5 shrink-0 fill-none stroke-current stroke-[1.6]"
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            d="M6.5 9.5 9.5 6.5M5.2 11.8l-1 1a2.5 2.5 0 0 1-3.5-3.5l2-2a2.5 2.5 0 0 1 3.5 0M10.8 4.2l1-1a2.5 2.5 0 0 1 3.5 3.5l-2 2a2.5 2.5 0 0 1-3.5 0"
          />
        </svg>
        <span className={cn("truncate", !triggerLabel && MONO)}>
          {triggerLabel ?? displayTarget}
        </span>
      </Button>

      {open && (
        <Modal title="API connection URL" onClose={() => setOpen(false)}>
          <form noValidate className="flex flex-col gap-4" onSubmit={handleSave}>
            <p className="m-0 text-sm text-dim">
              Choose the management API endpoint this panel connects to. The same URL is shared
              between the overview dashboard and the admin area.
            </p>
            {error && (
              <p
                role="alert"
                className="m-0 rounded-lg border border-bad/45 bg-bad/10 px-3.5 py-2 text-sm text-ink"
              >
                {error}
              </p>
            )}
            <Field label="API URL">
              <input
                className={cn(inputClass, MONO)}
                name="apiBaseUrl"
                type="url"
                spellCheck={false}
                placeholder={staticMode ? DEFAULT_REMOTE_API_BASE : "http://192.168.1.50:8080"}
                value={draft}
                onChange={(event) => setDraft(event.target.value)}
              />
            </Field>
            <p className="m-0 text-xs text-dim">{defaultHint}</p>
            <div className="flex flex-wrap items-center justify-between gap-2 pt-1">
              <Button type="button" variant="ghost" size="sm" onClick={handleReset}>
                Reset to default
              </Button>
              <div className="flex gap-2">
                <Button type="button" variant="ghost" onClick={() => setOpen(false)}>
                  Cancel
                </Button>
                <Button type="submit" variant="primary">
                  Save URL
                </Button>
              </div>
            </div>
          </form>
        </Modal>
      )}
    </>
  );
}
