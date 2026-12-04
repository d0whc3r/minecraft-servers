import { useEffect, useRef, useState } from "react";
import { DialogFrame } from "@minecraft-servers/ui/dialog";
import "../styles/catalog-dialog.css";

const profileParam = "modpack";

interface ProfileSelection {
  name: string;
  link?: HTMLAnchorElement;
}

export function CatalogDialog() {
  const [selection, setSelection] = useState<ProfileSelection | null>(null);
  const [profile, setProfile] = useState<HTMLElement | null>(null);
  const [failed, setFailed] = useState(false);
  const lastLink = useRef<HTMLAnchorElement | undefined>(undefined);
  const closePending = useRef(false);

  function dismissProfile() {
    if (closePending.current) return;
    if (history.state?.catalogModpack === true) {
      closePending.current = true;
      history.back();
      return;
    }

    const url = new URL(location.href);
    url.searchParams.delete(profileParam);
    history.replaceState(history.state, "", url);
    setSelection(null);
  }

  useEffect(() => {
    const catalog = document.getElementById("catalog")!;
    const links = Array.from(catalog.querySelectorAll<HTMLAnchorElement>("a[data-modpack]"));
    const profiles = new Map(links.map((link) => [link.dataset.modpack!, link]));

    function syncSelection() {
      closePending.current = false;
      const name = new URL(location.href).searchParams.get(profileParam);
      setProfile(null);
      setFailed(false);
      if (name === null) {
        setSelection(null);
        return;
      }

      const link = profiles.get(name);
      lastLink.current = link;
      setSelection({ name, link });
    }

    function openProfile(event: MouseEvent) {
      if (
        event.defaultPrevented ||
        event.button !== 0 ||
        event.metaKey ||
        event.ctrlKey ||
        event.shiftKey ||
        event.altKey
      ) {
        return;
      }

      const link =
        event.target instanceof Element
          ? event.target.closest<HTMLAnchorElement>("a[data-modpack]")
          : null;
      if (!link) return;

      event.preventDefault();
      const url = new URL(location.href);
      url.searchParams.set(profileParam, link.dataset.modpack!);
      url.hash = catalog.id;
      history.pushState({ ...history.state, catalogModpack: true }, "", url);
      syncSelection();
    }

    links.forEach((link) => link.setAttribute("aria-haspopup", "dialog"));
    catalog.addEventListener("click", openProfile);
    window.addEventListener("popstate", syncSelection);
    if (new URL(location.href).searchParams.has(profileParam) && !location.hash) {
      catalog.scrollIntoView();
    }
    syncSelection();

    return () => {
      links.forEach((link) => link.removeAttribute("aria-haspopup"));
      catalog.removeEventListener("click", openProfile);
      window.removeEventListener("popstate", syncSelection);
    };
  }, []);

  useEffect(() => {
    const url = selection?.link?.href;
    if (!url) return;
    const request = new AbortController();

    async function loadProfile(url: string) {
      try {
        const response = await fetch(url, { signal: request.signal });
        if (!response.ok) throw new Error(`Profile request returned ${response.status}`);
        const page = new DOMParser().parseFromString(await response.text(), "text/html");
        const article = page.querySelector<HTMLElement>("[data-modpack-profile]");
        if (!article) throw new Error("Missing modpack profile in response");
        if (!request.signal.aborted) setProfile(article);
      } catch (error) {
        if (request.signal.aborted) return;
        console.error("Could not load catalog profile", url, error);
        setFailed(true);
      }
    }

    void loadProfile(url);
    return () => request.abort();
  }, [selection]);

  const status = !selection?.link
    ? "Profile not found."
    : failed
      ? "Could not load this profile."
      : "Loading profile…";

  return (
    <DialogFrame
      open={selection !== null}
      onOpenChange={(open) => {
        if (!open) dismissProfile();
      }}
      className="catalog-dialog"
      overlayClassName="catalog-overlay"
      title={selection?.link?.textContent?.trim() || "Catalog profile"}
      onCloseAutoFocus={(event) => {
        event.preventDefault();
        const link = lastLink.current;
        const target = link?.getClientRects().length
          ? link
          : document.getElementById("catalog-search");
        target?.focus({ preventScroll: true });
      }}
    >
      <div key={selection?.name}>
        {profile ? (
          <div ref={(node) => node?.replaceChildren(profile)} />
        ) : (
          <p role="status">{status}</p>
        )}
        {failed && (
          <a className="catalog-dialog__fallback" href={selection?.link?.href}>
            Open profile page
          </a>
        )}
      </div>
    </DialogFrame>
  );
}
