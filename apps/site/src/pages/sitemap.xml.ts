import type { APIRoute } from "astro";
import { loadModpacks } from "../lib/catalog";
import { absoluteSiteUrl, builderPath, homePath, modpackPath } from "../lib/site";

export const GET: APIRoute = ({ site }) => {
  const paths = [homePath, builderPath, ...loadModpacks().map(({ name }) => modpackPath(name))];
  const entries = paths.map((path) => {
    const url = absoluteSiteUrl(path, site)
      .replaceAll("&", "&amp;")
      .replaceAll("<", "&lt;")
      .replaceAll(">", "&gt;");
    return `  <url><loc>${url}</loc></url>`;
  });

  return new Response(
    [
      '<?xml version="1.0" encoding="UTF-8"?>',
      '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">',
      ...entries,
      "</urlset>",
      "",
    ].join("\n"),
    { headers: { "content-type": "application/xml; charset=utf-8" } },
  );
};
