// Dashboard ↔ admin deep links: the href must survive URL encoding of server
// names (they can contain spaces or unicode), preserve the configured Astro
// BASE_URL (e.g. GitHub Pages /minecraft-servers/panel), and its hash must
// decode to the exact DOM anchor id of the admin table row.
import { describe, expect, it } from "vitest";
import {
  adminHref,
  adminServerAnchor,
  adminServerHref,
  overviewHref,
  panelBase,
  panelPath,
} from "@/lib/serverLinks";

describe("panelBase and panelPath", () => {
  it("normalizes root and subpath bases without duplicate slashes", () => {
    expect(panelBase("/")).toBe("");
    expect(panelBase("")).toBe("");
    expect(panelBase("/minecraft-servers/panel")).toBe("/minecraft-servers/panel");
    expect(panelBase("/minecraft-servers/panel/")).toBe("/minecraft-servers/panel");
    expect(panelBase("minecraft-servers/panel/")).toBe("/minecraft-servers/panel");
  });

  it("prefixes overview, admin, and asset paths with BASE_URL", () => {
    expect(overviewHref("/")).toBe("/");
    expect(adminHref("/")).toBe("/admin");
    expect(panelPath("/favicon.svg", "/")).toBe("/favicon.svg");

    expect(overviewHref("/minecraft-servers/panel")).toBe("/minecraft-servers/panel/");
    expect(overviewHref("/minecraft-servers/panel/")).toBe("/minecraft-servers/panel/");
    expect(adminHref("/minecraft-servers/panel")).toBe("/minecraft-servers/panel/admin");
    expect(adminHref("/minecraft-servers/panel/")).toBe("/minecraft-servers/panel/admin");
    expect(panelPath("favicon.svg", "/minecraft-servers/panel/")).toBe(
      "/minecraft-servers/panel/favicon.svg",
    );
  });
});

describe("adminServerHref", () => {
  it("builds plain links for simple names at root", () => {
    expect(adminServerHref("vanilla", "/")).toBe("/admin?server=vanilla#admin-server-vanilla");
  });

  it("preserves a GitHub Pages subpath base with or without trailing slash", () => {
    expect(adminServerHref("vanilla", "/minecraft-servers/panel")).toBe(
      "/minecraft-servers/panel/admin?server=vanilla#admin-server-vanilla",
    );
    expect(adminServerHref("vanilla", "/minecraft-servers/panel/")).toBe(
      "/minecraft-servers/panel/admin?server=vanilla#admin-server-vanilla",
    );
  });

  it("encodes characters that would break the query or the hash", () => {
    const href = adminServerHref("all the mods & more", "/minecraft-servers/panel");
    const [beforeHash, hash] = href.split("#");
    const query = new URLSearchParams(beforeHash.split("?")[1]);
    // The query param must round-trip, not embed raw "&" (which would split
    // the parameter) or spaces.
    expect(beforeHash.startsWith("/minecraft-servers/panel/admin?")).toBe(true);
    expect(query.get("server")).toBe("all the mods & more");
    expect(hash).toBe(`admin-server-${encodeURIComponent("all the mods & more")}`);
  });

  it("hash decodes to the row's DOM anchor id", () => {
    for (const name of ["vanilla", "cobblemon", "better mc bmc5"]) {
      const href = adminServerHref(name);
      const hash = href.split("#")[1];
      // Browsers percent-decode location.hash, so the decoded hash must be
      // exactly the anchor the table renders.
      expect(decodeURIComponent(hash)).toBe(adminServerAnchor(name));
    }
  });
});

describe("adminServerAnchor", () => {
  it("is the raw name behind a fixed prefix", () => {
    expect(adminServerAnchor("pixelmon")).toBe("admin-server-pixelmon");
  });
});
