# Minecraft server catalog

This Astro site publishes the Minecraft server catalog to GitHub Pages. It builds each profile page from `config/modpacks/` and the introduction in its matching `docs/modpacks/` guide. Update those sources to change a listing or its overview.

- [Check the production build locally](#check-the-production-build-locally)
- [Show the standalone installer](#show-the-standalone-installer)
- [Submit the sitemap after deployment](#submit-the-sitemap-after-deployment)

## Check the production build locally

From the repository root, run `pnpm run site:build` and `pnpm run site:preview`. Check the catalog links and `sitemap.xml` under the site's base path. GitHub Pages supplies the production origin and base through `SITE_URL` and `SITE_BASE`.

## Show the standalone installer

The homepage links to the standalone CLI guide in every build. The Pages workflow sets `MCSERVERS_RELEASE_TAG` when GitHub has a published stable release with the installer, its checksum file, and the version marker. Builds with that tag show the release download and a `curl | sh` command for the latest stable release. Pages rebuilds after a successful tagged release workflow. The Pages workflow can also be run manually.

## Submit the sitemap after deployment

In Google Search Console, verify the URL-prefix property `https://d0whc3r.github.io/minecraft-servers/` and submit `https://d0whc3r.github.io/minecraft-servers/sitemap.xml` in **Sitemaps**. Use **URL Inspection** on the homepage and a profile to monitor crawl and index status. On the shared GitHub Pages origin, the crawler reads `robots.txt` at the host root, outside this project path. Submitting the sitemap through Search Console works with the project URL.
