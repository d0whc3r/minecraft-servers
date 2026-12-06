// Build-time loader for the real pre-configured modpack profiles in config/modpacks/*.env
// enriched with metadata (tags, pack type, overview, features) from docs/modpacks/*.md.
import fs from "node:fs";
import path from "node:path";
import { parseEnv } from "node:util";

export interface ModpackEntry {
  name: string;
  title: string;
  mcVersion: string;
  memory: string;
  weight: "Light" | "Medium" | "Heavy";
  difficulty: string;
  maxPlayers: string;
  platform: "CurseForge" | "Modrinth" | "Paper" | "Forge" | "Other";
  url: string | null;
  tags: string[];
  packType: string | null;
  summary: string;
  features: string[];
}

export interface CategoryFilter {
  id: string;
  label: string;
  count: number;
}

export interface ProfilePreset {
  name: string;
  title: string;
  type: string;
  version: string;
  memory: string;
  javaVersion: string;
  modpack: string;
  difficulty: string;
  maxPlayers: string;
  motd: string;
  extra: string;
}

const CORE_PRESET_KEYS = new Set([
  "SERVER_NAME",
  "TYPE",
  "VERSION",
  "MEMORY",
  "JAVA_VERSION",
  "CF_PAGE_URL",
  "CF_SLUG",
  "MODRINTH_MODPACK",
  "DIFFICULTY",
  "MAX_PLAYERS",
  "MOTD",
  "ENABLE_RCON",
]);

const CATEGORY_DEFINITIONS: Array<{ id: string; label: string; aliases?: string[] }> = [
  { id: "rpg", label: "RPG" },
  { id: "survival", label: "Survival" },
  { id: "tech", label: "Tech", aliases: ["technology", "automation"] },
  { id: "magic", label: "Magic" },
  { id: "quests", label: "Quests" },
  { id: "exploration", label: "Exploration", aliases: ["adventure"] },
  { id: "kitchen-sink", label: "Kitchen Sink" },
  { id: "vanilla-plus", label: "Vanilla+", aliases: ["vanilla"] },
  { id: "skyblock", label: "Skyblock" },
  { id: "hardcore", label: "Hardcore" },
  { id: "anime", label: "Anime" },
  { id: "pokemon", label: "Pokemon" },
  { id: "zombie-apocalypse", label: "Zombies", aliases: ["horror", "zombies"] },
];

const REPO_ROOT = path.resolve(process.cwd(), "../..");
const MODPACKS_DIR = path.join(REPO_ROOT, "config", "modpacks");
const GUIDES_DIR = path.join(REPO_ROOT, "docs", "modpacks");
const CHARTS_DIR = path.join(REPO_ROOT, "charts");

function detectPlatform(
  env: Record<string, string | undefined>,
  raw: string,
): ModpackEntry["platform"] {
  const type = (env.TYPE ?? "").toUpperCase();
  if (type.includes("CURSEFORGE") || env.CF_PAGE_URL || env.CF_SLUG) return "CurseForge";
  if (type.includes("MODRINTH") || env.MODRINTH_MODPACK || /modrinth\.com/i.test(raw))
    return "Modrinth";
  if (type === "PAPER" || type === "VANILLA") return "Paper";
  if (type === "FORGE" || type === "NEOFORGE") return "Forge";
  return "Other";
}

function classifyWeight(memory: string): ModpackEntry["weight"] {
  const match = memory.trim().match(/^(\d+(?:\.\d+)?)\s*([GM])?$/i);
  if (!match) return "Medium";
  const value = Number.parseFloat(match[1]);
  const unit = (match[2] ?? "G").toUpperCase();
  const gb = unit === "M" ? value / 1024 : value;
  if (gb <= 4) return "Light";
  if (gb <= 8) return "Medium";
  return "Heavy";
}

function extractTitle(raw: string, fallback: string): string {
  const firstLine = raw
    .split("\n")
    .find((line) => line.trim().startsWith("#") && !/^#\s*=+/.test(line.trim()));
  if (!firstLine) return fallback;
  return firstLine
    .replace(/^#\s*/, "")
    .replace(/\s+(?:(?:Server|Modpack)\s+)?Configuration.*$/i, "")
    .replace(/\s+-\s+/g, ": ")
    .trim();
}

function extractUrl(env: Record<string, string | undefined>, raw: string): string | null {
  for (const url of [env.MODPACK_URL, env.CF_PAGE_URL]) {
    if (url && /^https?:\/\//.test(url)) return url;
  }
  const match = raw.match(/https?:\/\/(?:www\.)?(?:curseforge\.com|modrinth\.com)\/[^\s)]+/);
  return match ? match[0] : null;
}

function parseTagList(raw: string | undefined): string[] {
  if (!raw) return [];
  return [
    ...new Set(
      raw
        .replace(/\\+/g, "")
        .split(/[,\s]+/)
        .map((t) => t.trim().toLowerCase())
        .filter(Boolean),
    ),
  ];
}

function stripMarkdown(text: string): string {
  return text
    .replace(/\[([^\]]+)\]\([^)]+\)/g, "$1")
    .replace(/[`*_~]/g, "")
    .replace(/\s+/g, " ")
    .trim();
}

interface ModpackDocDetails {
  tags: string[];
  packType: string | null;
  overview: string;
  features: string[];
}

function readModpackDoc(name: string): ModpackDocDetails {
  const markdown = fs.readFileSync(path.join(GUIDES_DIR, `${name}.md`), "utf8");

  const tagsMatch = markdown.match(/^\*{0,2}tags\*{0,2}:\s*(.+)$/im);
  const tags = parseTagList(tagsMatch?.[1]);

  const typeMatch = markdown.match(/^\*{0,2}type\*{0,2}:\s*(.+)$/im);
  const packType = typeMatch ? stripMarkdown(typeMatch[1]) : null;

  const intro = markdown.split(/^## Overview\s*$/m)[1] ?? markdown.replace(/^# .+\r?\n/, "");
  const overview = intro
    .trim()
    .split(/\r?\n\s*\r?\n/, 1)[0]
    .replace(/`([^`]+)`/g, "$1")
    .replace(/\s+/g, " ");
  if (!overview || /^[#*`[-]/.test(overview)) {
    throw new Error(`Missing introduction in docs/modpacks/${name}.md`);
  }

  const features: string[] = [];
  const featureSection = markdown.match(
    /^##\s+(?:Features|Key Features|Gameplay Features|Mod Highlights)\s*\r?\n([\s\S]*?)(?:\r?\n##\s+|$)/im,
  );
  if (featureSection) {
    for (const line of featureSection[1].split(/\r?\n/)) {
      const bullet = line.match(/^\s*[-*]\s+(.+)$/);
      if (!bullet) continue;
      const cleaned = stripMarkdown(bullet[1]).replace(
        /^[\p{Extended_Pictographic}\uFE0F\s]+/u,
        "",
      );
      if (cleaned) features.push(cleaned);
      if (features.length >= 6) break;
    }
  }

  return { tags, packType, overview, features };
}

export function loadModpacks(): ModpackEntry[] {
  const files = fs
    .readdirSync(MODPACKS_DIR)
    .filter((f) => f.endsWith(".env"))
    .sort((a, b) => a.localeCompare(b));

  return files.map((file) => {
    const raw = fs.readFileSync(path.join(MODPACKS_DIR, file), "utf8");
    const env = parseEnv(raw);
    const name = path.basename(file, ".env");
    const memory = env.MEMORY || "4G";
    const doc = readModpackDoc(name);
    const tags = [...new Set([...doc.tags, ...parseTagList(env.TAGS)])];

    return {
      name,
      title: extractTitle(raw, name),
      mcVersion: env.VERSION || "latest",
      memory,
      weight: classifyWeight(memory),
      difficulty: (env.DIFFICULTY || "normal").toLowerCase(),
      maxPlayers: env.MAX_PLAYERS || "20",
      platform: detectPlatform(env, raw),
      url: extractUrl(env, raw),
      tags,
      packType: doc.packType,
      summary: doc.overview,
      features: doc.features,
    };
  });
}

export function categoryIdsForModpack(tags: string[]): string[] {
  const tagSet = new Set(tags);
  const matched: string[] = [];
  for (const cat of CATEGORY_DEFINITIONS) {
    const keys = [cat.id, ...(cat.aliases ?? [])];
    if (keys.some((k) => tagSet.has(k))) {
      matched.push(cat.id);
    }
  }
  return matched;
}

export function buildCategoryFilters(modpacks: ModpackEntry[]): CategoryFilter[] {
  return CATEGORY_DEFINITIONS.map((cat) => {
    const count = modpacks.filter((pack) =>
      categoryIdsForModpack(pack.tags).includes(cat.id),
    ).length;
    return { id: cat.id, label: cat.label, count };
  }).filter((cat) => cat.count > 0);
}

export function loadProfilePresets(): ProfilePreset[] {
  const files = fs
    .readdirSync(MODPACKS_DIR)
    .filter((f) => f.endsWith(".env"))
    .sort((a, b) => a.localeCompare(b));

  return files.map((file) => {
    const raw = fs.readFileSync(path.join(MODPACKS_DIR, file), "utf8");
    const env = parseEnv(raw);
    const name = path.basename(file, ".env");
    const extraLines = Object.entries(env)
      .filter(([key, value]) => !CORE_PRESET_KEYS.has(key) && value !== undefined && value !== "")
      .map(([key, value]) => `${key}=${value}`);

    return {
      name,
      title: extractTitle(raw, name),
      type: (env.TYPE || "PAPER").toUpperCase(),
      version: env.VERSION || "LATEST",
      memory: env.MEMORY || "4G",
      javaVersion: env.JAVA_VERSION || "",
      modpack: env.MODRINTH_MODPACK || env.CF_PAGE_URL || env.CF_SLUG || "",
      difficulty: (env.DIFFICULTY || "normal").toLowerCase(),
      maxPlayers: env.MAX_PLAYERS || "20",
      motd: env.MOTD || "",
      extra: extraLines.join("\n"),
    };
  });
}

export function loadChartNames(): string[] {
  if (!fs.existsSync(CHARTS_DIR)) return [];
  return fs
    .readdirSync(CHARTS_DIR, { withFileTypes: true })
    .filter((d) => d.isDirectory())
    .map((d) => d.name)
    .sort((a, b) => a.localeCompare(b));
}

export function officialStartCommand(name: string): string {
  return `mcservers start ${name}`;
}

export function loadModpackOverview(name: string): string {
  return readModpackDoc(name).overview;
}
