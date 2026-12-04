export const siteName = "minecraft-servers";
export const repoUrl = "https://github.com/d0whc3r/minecraft-servers";
export const homePath = `${import.meta.env.BASE_URL.replace(/\/$/, "")}/`;
export const builderPath = `${homePath}builder/`;
export const docsPath = `${homePath}docs/`;

export function modpackPath(name: string): string {
  return `${homePath}modpacks/${encodeURIComponent(name)}/`;
}

export function modpackDocPath(name: string): string {
  return `${docsPath}modpacks/${encodeURIComponent(name)}/`;
}

export function absoluteSiteUrl(path: string, site: URL | undefined): string {
  if (!site) throw new Error("Astro site must be configured to generate public URLs.");
  return new URL(path, site).href;
}
