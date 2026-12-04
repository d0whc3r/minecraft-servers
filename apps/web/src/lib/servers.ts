// Server registry: reads the repo layout (config/modpacks/*.env + shared .env +
// docs/modpacks/*.md) and exposes the list of manageable servers. Servers
// created live from the panel live in the panel data dir (kubernetes: the
// catalog ConfigMap is read-only) and override catalog entries on name clash.
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { RUNTIME } from "@/lib/runtime.js";
import { listEnvFiles, parseEnvFile } from "@/lib/envFile.js";
import {
  detectPlatform,
  modpackUrl,
  parseTags,
  prettifyName,
  readDocMeta,
} from "@/lib/serverMeta.js";

export interface ServerDef {
  name: string;
  title: string;
  platform: string;
  mcVersion: string;
  memory: string;
  type: string;
  /** Player-facing address: "<server-name>.<MC_ROUTER_DOMAIN>" via mc-router. */
  connect: string;
  /** False when the server sets ENABLE_RCON=false; the image enables RCON by default. */
  rconEnabled: boolean;
  maxPlayers: number;
  description: string;
  /** Search/category tags (doc "**Tags**:" line + TAGS env), lowercase, deduped. */
  tags: string[];
  /** Official modpack page (CurseForge/Modrinth) so players can verify the pack against their client. */
  modUrl: string | null;
  /** "custom" when the panel created (and may delete) this server. */
  source: "catalog" | "custom";
  /** Merged env (shared .env overridden by server env) with secrets intact */
  env: Record<string, string>;
}

function findProjectRoot(): string {
  if (
    process.env.MCPANEL_ROOT &&
    fs.existsSync(path.join(process.env.MCPANEL_ROOT, "config/modpacks"))
  ) {
    return path.resolve(process.env.MCPANEL_ROOT);
  }
  const candidates = [process.cwd(), fileURLToPath(new URL(".", import.meta.url))];
  for (const start of candidates) {
    let dir = path.resolve(start);
    for (let i = 0; i < 8; i++) {
      if (fs.existsSync(path.join(dir, "config/modpacks"))) return dir;
      const parent = path.dirname(dir);
      if (parent === dir) break;
      dir = parent;
    }
  }
  return path.resolve(process.cwd());
}

export const PROJECT_ROOT = findProjectRoot();

/** Persistent panel dir (auth records, servers created from the panel). */
export function panelDataDir(): string {
  return process.env.MCPANEL_DATA_DIR
    ? path.resolve(process.env.MCPANEL_DATA_DIR)
    : path.join(PROJECT_ROOT, "apps", "web", "data");
}

/**
 * Servers created from the panel live here (one <name>.env each). They survive
 * panel restarts in every runtime: a repo dir natively, a named volume in the
 * containerized docker setup, a PVC in kubernetes.
 */
export function panelServersDir(): string {
  return path.join(panelDataDir(), "servers");
}

/**
 * Where createServer writes new configs: the repo catalog on the docker
 * runtime (the checkout is writable there, and the bash scripts + git see the
 * new server like any add-modpack.sh one); on kubernetes the catalog mounts
 * read-only from a ConfigMap, so new servers go to the panel data dir.
 */
export function writableServerDir(): string {
  if (RUNTIME === "kubernetes") return panelServersDir();
  return path.join(PROJECT_ROOT, "config/modpacks");
}

const CATALOG_DIR = () => path.join(PROJECT_ROOT, "config/modpacks");

/** Header line marking a config as panel-created (and panel-deletable). */
export const MANAGED_MARKER = "# managed-by: mc-panel";

/** Every server name: repo catalog plus panel-created ones (catalog wins ties
 *  in listing order; buildRegistry resolves the file with the reverse rule). */
export function listServerNames(): string[] {
  const names = new Set<string>();
  for (const f of listEnvFiles(CATALOG_DIR())) names.add(f.slice(0, -4));
  for (const f of listEnvFiles(panelServersDir())) names.add(f.slice(0, -4));
  return [...names].sort();
}

/** Env file for a server: the panel dir overrides the read-only catalog. */
export function serverEnvPath(name: string): string {
  const custom = path.join(panelServersDir(), `${name}.env`);
  if (fs.existsSync(custom)) return custom;
  return path.join(CATALOG_DIR(), `${name}.env`);
}

interface Registry {
  servers: Map<string, ServerDef>;
  router: RouterConfig;
  loadedAt: number;
}

let registry: Registry | null = null;
let routerConfig: RouterConfig | null = null;
const REGISTRY_TTL_MS = 30_000;

export interface RouterConfig {
  /** Where the panel connects to mc-router (127.0.0.1 natively, or the
   *  container name "minecraft-router" when the panel runs containerized). */
  host: string;
  /** Suffix for player routes: players use "<server>.<domain>". */
  domain: string;
  /** Public entry point where mc-router listens. */
  port: number;
}

const DEFAULT_ROUTER: RouterConfig = {
  host: process.env.MCPANEL_ROUTER_HOST || "127.0.0.1",
  domain: "mc.local",
  port: 25565,
};

export function getRouterConfig(): RouterConfig {
  buildRegistry();
  return routerConfig ?? DEFAULT_ROUTER;
}

export function getServerRegistry(): Map<string, ServerDef> {
  buildRegistry();
  return registry!.servers;
}

function buildRegistry() {
  const now = Date.now();
  if (registry && now - registry.loadedAt < REGISTRY_TTL_MS) return;

  const shared = parseEnvFile(path.join(PROJECT_ROOT, ".env"));
  const router: RouterConfig = {
    host: DEFAULT_ROUTER.host,
    domain: shared.MC_ROUTER_DOMAIN || DEFAULT_ROUTER.domain,
    port: shared.MC_ROUTER_PORT ? Number(shared.MC_ROUTER_PORT) : DEFAULT_ROUTER.port,
  };

  const servers = new Map<string, ServerDef>();
  for (const name of listServerNames()) {
    const envPath = serverEnvPath(name);
    const serverEnv = parseEnvFile(envPath);
    const env = { ...shared, ...serverEnv };
    const type = env.TYPE ?? "";
    const doc = readDocMeta(PROJECT_ROOT, name);
    const slug = env.SERVER_NAME || name;
    servers.set(name, {
      name,
      title: doc.title ?? env.SERVER_NAME ?? prettifyName(name),
      platform: detectPlatform(serverEnv, type),
      mcVersion: env.VERSION ?? "?",
      memory: env.MEMORY ?? "?",
      type,
      connect: `${slug}.${router.domain}`,
      rconEnabled: env.ENABLE_RCON?.toLowerCase() !== "false",
      maxPlayers: env.MAX_PLAYERS ? Number(env.MAX_PLAYERS) : 20,
      description: doc.description ?? "",
      tags: [...new Set([...(doc.tags ?? []), ...parseTags(env.TAGS)])],
      modUrl: modpackUrl(env),
      source: isManagedFile(envPath) ? "custom" : "catalog",
      env,
    });
  }
  routerConfig = router;
  registry = { servers, router, loadedAt: now };
}

export function getServerDef(name: string): ServerDef | null {
  return getServerRegistry().get(name) ?? null;
}

/** True when the env file is panel-managed: it lives in the panel dir (the
 *  only writable place on kubernetes) or carries the managed marker. */
function isManagedFile(envPath: string): boolean {
  if (envPath.startsWith(panelServersDir() + path.sep)) return true;
  // parseEnvFile drops comments, so match the marker against the raw file
  try {
    return fs
      .readFileSync(envPath, "utf8")
      .split(/\r?\n/)
      .some((line) => line.trim() === MANAGED_MARKER);
  } catch {
    return false;
  }
}

/** Drop the in-memory cache so the next read sees created/deleted servers. */
export function invalidateRegistry() {
  registry = null;
}

export function rconPassword(def: ServerDef): string | null {
  return def.env.RCON_PASSWORD || null;
}

/** Mask values of sensitive keys before exposing config to the client. */
export function maskSecrets(env: Record<string, string>): Record<string, string> {
  const masked: Record<string, string> = {};
  for (const [k, v] of Object.entries(env)) {
    masked[k] = /PASSWORD|API_KEY|TOKEN|SECRET/i.test(k) ? "••••••••" : v;
  }
  return masked;
}
