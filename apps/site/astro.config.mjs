// @ts-check
import { defineConfig } from "astro/config";

export default defineConfig({
  output: "static",
  site: process.env.SITE_URL ?? "https://d0whc3r.github.io",
  base: process.env.SITE_BASE ?? "/minecraft-servers",
});
