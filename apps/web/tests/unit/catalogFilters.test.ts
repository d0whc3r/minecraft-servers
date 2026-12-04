import { describe, expect, it } from "vitest";
import type { CatalogProfile } from "@/types.js";
import {
  catalogStatusCounts,
  filterCatalogProfiles,
  officialCatalogProfiles,
  profilePlatformLabel,
} from "@/lib/catalogFilters.js";

const PROFILES: CatalogProfile[] = [
  {
    selector: "official:vanilla",
    id: "vanilla",
    title: "Vanilla",
    source: "official",
    type: "PAPER",
    platform: "Paper",
    version: "1.21.4",
    memory: "4G",
    motd: "Clean survival",
  },
  {
    selector: "official:all-the-mods-10",
    id: "all-the-mods-10",
    title: "All The Mods 10",
    source: "official",
    type: "AUTO_CURSEFORGE",
    platform: "CurseForge",
    version: "1.21.1",
    memory: "10G",
    modpack: "all-the-mods-10",
    motd: "Kitchen sink modpack",
  },
  {
    selector: "official:cobblemon",
    id: "cobblemon",
    title: "Cobblemon",
    source: "official",
    type: "MODRINTH",
    version: "1.21.1",
    memory: "6G",
    modpack: "cobblemon-official-modpack",
  },
  {
    selector: "local:my-custom",
    id: "my-custom",
    title: "My Custom",
    source: "local",
    type: "FABRIC",
    platform: "Fabric",
    version: "1.21.4",
    memory: "4G",
  },
];

describe("catalogFilters", () => {
  it("excludes local profiles and sorts official profiles alphabetically", () => {
    const official = officialCatalogProfiles(PROFILES);
    expect(official.map((p) => p.id)).toEqual(["all-the-mods-10", "cobblemon", "vanilla"]);
  });

  it("derives platform label from platform field or type fallback", () => {
    expect(profilePlatformLabel(PROFILES[0])).toBe("Paper");
    expect(profilePlatformLabel(PROFILES[1])).toBe("CurseForge");
    expect(profilePlatformLabel(PROFILES[2])).toBe("Modrinth");
  });

  it("computes enabled and available counts over official profiles only", () => {
    const enabled = new Set(["vanilla", "my-custom"]);
    expect(catalogStatusCounts(PROFILES, enabled)).toEqual({
      all: 3,
      enabled: 1,
      available: 2,
    });
  });

  it("filters by status (all / enabled / available)", () => {
    const enabled = new Set(["all-the-mods-10"]);
    expect(
      filterCatalogProfiles(PROFILES, enabled, {
        query: "",
        platform: "",
        status: "enabled",
      }).map((p) => p.id),
    ).toEqual(["all-the-mods-10"]);

    expect(
      filterCatalogProfiles(PROFILES, enabled, {
        query: "",
        platform: "",
        status: "available",
      }).map((p) => p.id),
    ).toEqual(["cobblemon", "vanilla"]);
  });

  it("filters by platform and free-text query across id, title, version, modpack and motd", () => {
    const enabled = new Set<string>();
    expect(
      filterCatalogProfiles(PROFILES, enabled, {
        query: "",
        platform: "Modrinth",
        status: "all",
      }).map((p) => p.id),
    ).toEqual(["cobblemon"]);

    expect(
      filterCatalogProfiles(PROFILES, enabled, {
        query: "kitchen sink",
        platform: "",
        status: "all",
      }).map((p) => p.id),
    ).toEqual(["all-the-mods-10"]);

    expect(
      filterCatalogProfiles(PROFILES, enabled, {
        query: "1.21.4",
        platform: "",
        status: "all",
      }).map((p) => p.id),
    ).toEqual(["vanilla"]);
  });

  it("returns empty array when no official profile matches", () => {
    expect(
      filterCatalogProfiles(PROFILES, new Set(), {
        query: "nonexistent-pack",
        platform: "",
        status: "all",
      }),
    ).toEqual([]);
  });
});
