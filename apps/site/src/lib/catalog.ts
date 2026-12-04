// Build-time loader for the real pre-configured modpack profiles in config/modpacks/*.env.
import fs from "node:fs";
import path from "node:path";
import { parseEnv } from "node:util";

export interface ModpackEntry {
  name: string;
  title: string;
  mcVersion: string;
  memory: string;
  platform: "CurseForge" | "Modrinth" | "Paper" | "Forge" | "Other";
  url: string | null;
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
  "RCON_PORT",
]);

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

export function loadModpacks(): ModpackEntry[] {
  const files = fs
    .readdirSync(MODPACKS_DIR)
    .filter((f) => f.endsWith(".env"))
    .sort((a, b) => a.localeCompare(b));

  return files.map((file) => {
    const raw = fs.readFileSync(path.join(MODPACKS_DIR, file), "utf8");
    const env = parseEnv(raw);
    const name = path.basename(file, ".env");
    return {
      name,
      title: extractTitle(raw, name),
      mcVersion: env.VERSION || "latest",
      memory: env.MEMORY || "4G",
      platform: detectPlatform(env, raw),
      url: extractUrl(env, raw),
    };
  });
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
  const markdown = fs.readFileSync(path.join(GUIDES_DIR, `${name}.md`), "utf8");
  const intro = markdown.split(/^## Overview\s*$/m)[1] ?? markdown.replace(/^# .+\r?\n/, "");
  const overview = intro
    .trim()
    .split(/\r?\n\s*\r?\n/, 1)[0]
    .replace(/`([^`]+)`/g, "$1")
    .replace(/\s+/g, " ");
  if (!overview || /^[#*`[-]/.test(overview)) {
    throw new Error(`Missing introduction in docs/modpacks/${name}.md`);
  }
  return overview;
}
