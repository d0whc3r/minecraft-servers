// @ts-check
import fs from "node:fs";
import path from "node:path";
import { parseEnv } from "node:util";
import { fileURLToPath } from "node:url";
import { defineConfig } from "astro/config";
import react from "@astrojs/react";
import node from "@astrojs/node";
import tailwindcss from "@tailwindcss/vite";

// A Vite dev server never populates process.env from .env files (only the
// built server sees real environment variables), so without this the panel
// would ignore apps/web/.env on `astro dev` — the MCPANEL_USER/MCPANEL_PASSWORD
// credentials would only work in Docker. Load the .env here so dev and native
// runs configure exactly like the container one: variables already present in
// the environment always win, and empty values stay unset so the
// "leave MCPANEL_PASSWORD empty to auto-generate" behavior is preserved.
const dotenvFiles = [".env", ".env.local"];
const dotenv = {};
for (const name of dotenvFiles) {
  try {
    Object.assign(dotenv, parseEnv(fs.readFileSync(path.resolve(process.cwd(), name), "utf8")));
  } catch {
    // The file is optional.
  }
}
for (const [key, value] of Object.entries(dotenv)) {
  if (value !== "" && process.env[key] === undefined) process.env[key] = value;
}

const isStatic = process.env.PANEL_STATIC === "1";

// In static mode (GitHub Pages), Astro still sees `prerender = false` on src/pages/api/*,
// so we keep the node adapter during build and promote dist/client/ to dist/ on completion.
const promoteStaticClient = {
  name: "promote-static-client",
  hooks: {
    "astro:build:done": () => {
      const distDir = path.resolve(process.cwd(), "dist");
      const clientDir = path.join(distDir, "client");
      const serverDir = path.join(distDir, "server");
      if (!fs.existsSync(clientDir)) return;
      fs.rmSync(serverDir, { recursive: true, force: true });
      for (const entry of fs.readdirSync(clientDir)) {
        fs.renameSync(path.join(clientDir, entry), path.join(distDir, entry));
      }
      fs.rmdirSync(clientDir);
    },
  },
};

// SSR by default for Docker/Node; static SPA build when PANEL_STATIC=1 (GitHub Pages).
export default defineConfig({
  output: isStatic ? "static" : "server",
  ...(isStatic ? { base: process.env.PANEL_BASE ?? "/minecraft-servers/panel" } : {}),
  adapter: node({ mode: "standalone" }),
  integrations: isStatic ? [react(), promoteStaticClient] : [react()],
  resolve: {
    alias: {
      "@": fileURLToPath(new URL("./src", import.meta.url)),
    },
  },
  vite: {
    // Serve even small font subsets as files so the same-origin CSP can load them.
    build: { assetsInlineLimit: 0 },
    plugins: [tailwindcss()],
    define: {
      "import.meta.env.PUBLIC_PANEL_STATIC": JSON.stringify(isStatic ? "1" : "0"),
    },
  },
  server: {
    // Never expose the dev toolbar/provenance in a management panel
    security: { checkOrigin: true },
  },
});
