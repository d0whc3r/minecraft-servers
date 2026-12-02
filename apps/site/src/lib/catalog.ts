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

const REPO_ROOT = path.resolve(process.cwd(), "../..");
const MODPACKS_DIR = path.join(REPO_ROOT, "config", "modpacks");
const CHARTS_DIR = path.join(REPO_ROOT, "charts");

function detectPlatform(
  env: Record<string, string | undefined>,
  raw: string,
): ModpackEntry["platform"] {
  const type = (env.TYPE ?? "").toUpperCase();
  if (type.includes("CURSEFORGE") || env.CF_PAGE_URL || env.CF_SLUG)
    return "CurseForge";
  if (
    type.includes("MODRINTH") ||
    env.MODRINTH_MODPACK ||
    /modrinth\.com/i.test(raw)
  )
    return "Modrinth";
  if (type === "PAPER" || type === "VANILLA") return "Paper";
  if (type === "FORGE" || type === "NEOFORGE") return "Forge";
  return "Other";
}

function extractTitle(raw: string, fallback: string): string {
  const firstLine = raw
    .split("\n")
    .find(
      (line) => line.trim().startsWith("#") && !/^#\s*=+/.test(line.trim()),
    );
  if (!firstLine) return fallback;
  return firstLine
    .replace(/^#\s*/, "")
    .replace(/\s+Server Configuration.*$/i, "")
    .replace(/\s+-\s+/g, ": ")
    .trim();
}

function extractUrl(
  env: Record<string, string | undefined>,
  raw: string,
): string | null {
  if (env.CF_PAGE_URL && /^https?:\/\//.test(env.CF_PAGE_URL)) {
    return env.CF_PAGE_URL;
  }
  const match = raw.match(
    /https?:\/\/(?:www\.)?(?:curseforge\.com|modrinth\.com)\/[^\s)]+/,
  );
  return match ? match[0] : null;
}

export function loadModpacks(): ModpackEntry[] {
  if (!fs.existsSync(MODPACKS_DIR)) return [];
  const files = fs
    .readdirSync(MODPACKS_DIR)
    .filter((f) => f.endsWith(".env"))
    .sort((a, b) => a.localeCompare(b));

  return files.map((file) => {
    const raw = fs.readFileSync(path.join(MODPACKS_DIR, file), "utf8");
    const env = parseEnv(raw);
    const name = env.SERVER_NAME || file.replace(/\.env$/, "");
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

export function loadChartNames(): string[] {
  if (!fs.existsSync(CHARTS_DIR)) return [];
  return fs
    .readdirSync(CHARTS_DIR, { withFileTypes: true })
    .filter((d) => d.isDirectory())
    .map((d) => d.name)
    .sort((a, b) => a.localeCompare(b));
}
