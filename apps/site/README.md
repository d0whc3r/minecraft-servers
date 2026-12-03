# Minecraft server catalog

This Astro site publishes the Minecraft server catalog to GitHub Pages. It builds each profile page from `config/modpacks/` and the introduction in its matching `docs/modpacks/` guide. Update those sources to change a listing or its overview.

## Check the production build locally

From the repository root, run `pnpm run site:build` and `pnpm run site:preview`. Check the catalog links and `sitemap.xml` under the site's base path. GitHub Pages supplies the production origin and base through `SITE_URL` and `SITE_BASE`.

## Submit the sitemap after deployment

In Google Search Console, verify the URL-prefix property `https://d0whc3r.github.io/minecraft-servers/` and submit `https://d0whc3r.github.io/minecraft-servers/sitemap.xml` in **Sitemaps**. Use **URL Inspection** on the homepage and a profile to monitor crawl and index status. On the shared GitHub Pages origin, the crawler reads `robots.txt` at the host root, outside this project path. Submitting the sitemap through Search Console works with the project URL.
