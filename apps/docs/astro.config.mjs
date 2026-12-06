// @ts-check
import { defineConfig } from "astro/config";
import starlight from "@astrojs/starlight";
import react from "@astrojs/react";
import { satteri } from "@astrojs/markdown-satteri";
import { externalLinks } from "./src/lib/external-links";

const siteUrl = process.env.SITE_URL ?? "https://d0whc3r.github.io";
const docsBase = (process.env.DOCS_BASE ?? "/minecraft-servers/docs").replace(/\/$/, "");
const siteBase = docsBase.replace(/\/docs$/, "") || "/";
const siteRoot = siteBase === "/" ? "/" : `${siteBase}/`;

export default defineConfig({
  output: "static",
  site: siteUrl,
  base: docsBase,
  markdown: { processor: satteri({ hastPlugins: [externalLinks(siteUrl)] }) },
  integrations: [
    react(),
    starlight({
      title: "minecraft-servers",
      description:
        "Searchable documentation for running multiple Minecraft Java servers with Docker, Podman, or Kubernetes.",
      customCss: ["./src/styles/custom.css"],
      components: { SocialIcons: "./src/components/SocialIcons.astro" },
      favicon: new URL(`${siteRoot}favicon.svg`, siteUrl).href,
      expressiveCode: { styleOverrides: { borderRadius: "0" } },
      social: [
        {
          icon: "github",
          label: "GitHub",
          href: "https://github.com/d0whc3r/minecraft-servers",
        },
      ],
      sidebar: [
        { label: "Back to mcservers", link: new URL(siteRoot, siteUrl).href },
        {
          label: "Getting Started",
          items: [
            { label: "Documentation Index", slug: "index" },
            { label: "Standalone CLI (mcservers)", slug: "standalone" },
            { label: "Quick Start", slug: "quickstart" },
            { label: "Custom Profiles", slug: "custom-profiles" },
            { label: "Modpack Catalog", slug: "modpacks" },
            { label: "Adding Modpacks", slug: "adding-modpacks" },
            { label: "Adding a Server Environment", slug: "adding-server-env" },
            { label: "Environment Variables", slug: "environment-variables" },
          ],
        },
        {
          label: "Interfaces & Deployment",
          items: [
            { label: "Terminal UI (mcservers tui)", slug: "tui" },
            { label: "Web Panel & Admin UI", slug: "web-panel" },
            { label: "mc-router (Single Port)", slug: "router" },
            { label: "Kubernetes (Helm)", slug: "kubernetes" },
          ],
        },
        {
          label: "Operations",
          items: [
            { label: "Backup & Restore", slug: "backup-restore" },
            { label: "Monitoring & Health", slug: "monitoring" },
            { label: "Troubleshooting", slug: "troubleshooting" },
          ],
        },
        {
          label: "Architecture & CI",
          items: [
            { label: "Architecture", slug: "architecture" },
            { label: "CI/CD Pipeline", slug: "ci-cd" },
          ],
        },
        {
          label: "Modpack Guides",
          collapsed: true,
          items: [{ autogenerate: { directory: "modpacks" } }],
        },
        {
          label: "Archive",
          collapsed: true,
          items: [{ label: "Failed Servers Analysis", slug: "archive/failed-servers-analysis" }],
        },
        {
          label: "Project Links",
          items: [
            { label: ".env Builder", link: new URL(`${siteRoot}builder/`, siteUrl).href },
            { label: "Web Panel", link: new URL(`${siteRoot}panel/`, siteUrl).href },
          ],
        },
      ],
    }),
  ],
});
