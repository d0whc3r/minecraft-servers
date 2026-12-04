// Filtering helpers for the admin official catalog picker.
import type { CatalogProfile } from "@/types.js";

export type CatalogStatusFilter = "all" | "enabled" | "available";

export const CATALOG_STATUS_OPTIONS: Array<[CatalogStatusFilter, string]> = [
  ["all", "All"],
  ["enabled", "Enabled"],
  ["available", "Available"],
];

export function profilePlatformLabel(profile: CatalogProfile): string {
  if (profile.platform?.trim()) return profile.platform.trim();
  const upper = profile.type.trim().toUpperCase();
  if (upper.includes("CURSEFORGE")) return "CurseForge";
  if (upper.includes("MODRINTH")) return "Modrinth";
  if (upper.includes("PAPER")) return "Paper";
  if (upper.includes("FABRIC")) return "Fabric";
  if (upper.includes("VANILLA")) return "Vanilla";
  if (upper.includes("NEOFORGE")) return "NeoForge";
  if (upper.includes("FORGE")) return "Forge";
  if (!upper) return "Unknown";
  return upper[0] + upper.slice(1).toLowerCase();
}

export function officialCatalogProfiles(profiles: CatalogProfile[]): CatalogProfile[] {
  return profiles
    .filter((profile) => profile.source === "official")
    .sort((a, b) => a.id.localeCompare(b.id));
}

export function catalogStatusCounts(
  profiles: CatalogProfile[],
  enabledNames: ReadonlySet<string>,
): Record<CatalogStatusFilter, number> {
  const official = officialCatalogProfiles(profiles);
  let enabled = 0;
  for (const profile of official) {
    if (enabledNames.has(profile.id)) enabled++;
  }
  return {
    all: official.length,
    enabled,
    available: official.length - enabled,
  };
}

export function filterCatalogProfiles(
  profiles: CatalogProfile[],
  enabledNames: ReadonlySet<string>,
  options: {
    query: string;
    platform: string;
    status: CatalogStatusFilter;
  },
): CatalogProfile[] {
  const query = options.query.trim().toLowerCase();
  const platform = options.platform.trim();

  return officialCatalogProfiles(profiles).filter((profile) => {
    const isEnabled = enabledNames.has(profile.id);
    if (options.status === "enabled" && !isEnabled) return false;
    if (options.status === "available" && isEnabled) return false;
    if (platform && profilePlatformLabel(profile) !== platform) return false;
    if (!query) return true;
    return [
      profile.id,
      profile.title ?? "",
      profilePlatformLabel(profile),
      profile.type,
      profile.version,
      profile.modpack ?? "",
      profile.motd ?? "",
    ].some((value) => value.toLowerCase().includes(query));
  });
}
