import { useEffect, useState, type FormEvent } from "react";
import { api } from "@/lib/client";
import { Button, cn, Field, inputClass, Modal, type useToasts } from "@/components/ui";

interface ServerTypeOption {
  id: string;
  label: string;
  defaultVersion: string;
  modpackRequired: boolean;
}

interface ProfilePresetOption {
  selector: string;
  id: string;
  source: string;
  type: string;
  version: string;
  memory: string;
  modpack?: string;
  difficulty?: string;
  maxPlayers?: string;
  motd?: string;
}

type TypeCatalog =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; types: ServerTypeOption[]; profiles: ProfilePresetOption[] };

const MEMORY_OPTIONS = ["2G", "4G", "6G", "8G", "12G", "16G"];

function matchTypeId(types: ServerTypeOption[], rawType: string): string | null {
  const upper = rawType.toUpperCase();
  const exact = types.find((t) => t.id.toUpperCase() === upper);
  if (exact) return exact.id;
  if (upper === "AUTO_CURSEFORGE") {
    return types.find((t) => t.id.toLowerCase().includes("curseforge"))?.id ?? null;
  }
  return types.find((t) => t.id.toLowerCase() === upper.toLowerCase())?.id ?? null;
}

function resolveEnvType(typeId: string): string {
  const upper = typeId.toUpperCase();
  if (upper === "CURSEFORGE") return "AUTO_CURSEFORGE";
  return upper;
}

function formatEnvValue(value: string): string {
  if (/[\s#"']/.test(value)) {
    return `"${value.replaceAll("\\", "\\\\").replaceAll('"', '\\"')}"`;
  }
  return value;
}

export function CreateServerModal({
  onClose,
  onCreated,
  push,
}: {
  onClose: () => void;
  onCreated: (name: string, start: boolean) => void;
  push: ReturnType<typeof useToasts>["push"];
}) {
  const [catalog, setCatalog] = useState<TypeCatalog>({ status: "loading" });
  const [loadAttempt, setLoadAttempt] = useState(0);
  const [selectedPreset, setSelectedPreset] = useState("");
  const [type, setType] = useState("paper");
  const [name, setName] = useState("");
  const [modpack, setModpack] = useState("");
  const [version, setVersion] = useState("");
  const [memory, setMemory] = useState("4G");
  const [maxPlayers, setMaxPlayers] = useState("20");
  const [difficulty, setDifficulty] = useState("normal");
  const [motd, setMotd] = useState("");
  const [extraEnv, setExtraEnv] = useState("");
  const [showEnvPreview, setShowEnvPreview] = useState(false);
  const [startNow, setStartNow] = useState(true);
  const [sending, setSending] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    api<{ types: ServerTypeOption[]; profiles?: ProfilePresetOption[] }>("/api/servers", {
      signal: controller.signal,
    })
      .then(({ types, profiles = [] }) => {
        if (controller.signal.aborted) return;
        if (!types.length) throw new Error("No server types are available.");
        setCatalog({ status: "ready", types, profiles });
        setType((current) =>
          types.some((option) => option.id === current) ? current : types[0].id,
        );
      })
      .catch((err: Error) => {
        if (!controller.signal.aborted) {
          setCatalog({ status: "error", message: err.message });
        }
      });
    return () => controller.abort();
  }, [loadAttempt]);

  const types = catalog.status === "ready" ? catalog.types : [];
  const profiles = catalog.status === "ready" ? catalog.profiles : [];
  const typeSpec = types.find((t) => t.id === type);

  const applyPreset = (selector: string) => {
    setSelectedPreset(selector);
    const preset = profiles.find((p) => p.selector === selector);
    if (!preset) return;
    const matched = matchTypeId(types, preset.type);
    if (matched) setType(matched);
    if (!name.trim()) setName(`my-${preset.id}`.slice(0, 40).replace(/-+$/, ""));
    setModpack(preset.modpack ?? "");
    setVersion(preset.version || "");
    if (preset.memory && MEMORY_OPTIONS.includes(preset.memory.toUpperCase())) {
      setMemory(preset.memory.toUpperCase());
    }
    if (preset.maxPlayers) setMaxPlayers(preset.maxPlayers);
    if (preset.difficulty && ["peaceful", "easy", "normal", "hard"].includes(preset.difficulty)) {
      setDifficulty(preset.difficulty);
    }
    setMotd(preset.motd ?? "");
  };

  const buildEnvPreview = () => {
    const serverName = name.trim().toLowerCase() || "my-server";
    const envType = resolveEnvType(type);
    const lines = [
      `# ${serverName} - Custom Minecraft server profile`,
      `SERVER_NAME=${serverName}`,
      `TYPE=${envType}`,
      `VERSION=${version.trim() || typeSpec?.defaultVersion || "LATEST"}`,
      `MEMORY=${memory}`,
    ];
    if (modpack.trim()) {
      if (envType === "MODRINTH") {
        lines.push(`MODRINTH_MODPACK=${modpack.trim()}`);
      } else if (envType === "AUTO_CURSEFORGE") {
        const key = /^https?:\/\//.test(modpack.trim()) ? "CF_PAGE_URL" : "CF_SLUG";
        lines.push(`${key}=${modpack.trim()}`);
      }
    }
    lines.push("ENABLE_RCON=true");
    if (maxPlayers.trim()) lines.push(`MAX_PLAYERS=${maxPlayers.trim()}`);
    if (difficulty) lines.push(`DIFFICULTY=${difficulty}`);
    if (motd.trim()) lines.push(`MOTD=${formatEnvValue(motd.trim())}`);
    for (const line of extraEnv.split(/\r?\n/)) {
      const trimmed = line.trim();
      if (trimmed && !trimmed.startsWith("#")) lines.push(trimmed);
    }
    return `${lines.join("\n")}\n`;
  };

  const copyEnv = async () => {
    try {
      await navigator.clipboard.writeText(buildEnvPreview());
      push("ok", "Copied .env", "Profile copied to clipboard.");
    } catch {
      push("err", "Copy failed", "Could not access the clipboard.");
    }
  };

  const downloadEnv = () => {
    const serverName = name.trim().toLowerCase() || "my-server";
    const blob = new Blob([buildEnvPreview()], { type: "text/plain;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = `${serverName}.env`;
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
  };

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    if (sending || !typeSpec) return;
    setSending(true);
    setError(null);
    try {
      const res = await api<{ name: string }>("/api/servers", {
        method: "POST",
        json: {
          name: name.trim().toLowerCase(),
          type,
          modpack: modpack.trim() || undefined,
          version: version.trim() || undefined,
          memory,
          maxPlayers: Number(maxPlayers),
          difficulty,
          motd: motd.trim() || undefined,
          extraEnv: extraEnv.trim() || undefined,
        },
      });
      onCreated(res.name, startNow);
    } catch (err) {
      setError((err as Error).message);
      push("err", "Create server: error", (err as Error).message);
    } finally {
      setSending(false);
    }
  };

  return (
    <Modal title="New server" onClose={onClose} dismissible={!sending} wide>
      <form onSubmit={submit} aria-busy={sending}>
        <fieldset disabled={sending} className="m-0 flex min-w-0 flex-col gap-3.5 border-0 p-0">
          {catalog.status === "loading" && (
            <p role="status" className="m-0 text-sm text-dim">
              Loading server types…
            </p>
          )}
          {catalog.status === "error" && (
            <div className="rounded-lg border border-bad/50 bg-bad/10 px-3.5 py-2">
              <p role="alert" className="mb-2 text-sm">
                Could not load server types: {catalog.message}
              </p>
              <Button
                onClick={() => {
                  setCatalog({ status: "loading" });
                  setLoadAttempt((attempt) => attempt + 1);
                }}
              >
                Retry
              </Button>
            </div>
          )}
          {error && (
            <p
              role="alert"
              className="m-0 rounded-lg border border-bad/50 bg-bad/10 px-3.5 py-2 text-[0.9rem]"
            >
              {error}
            </p>
          )}
          {profiles.length > 0 && (
            <Field label="Start from a profile (optional)">
              <select
                name="profile-preset"
                className={cn(inputClass, "w-full font-mono text-[0.85rem]")}
                value={selectedPreset}
                onChange={(e) => applyPreset(e.target.value)}
              >
                <option value="">Start from scratch</option>
                {profiles.map((p) => (
                  <option key={p.selector} value={p.selector}>
                    {p.selector} ({p.type}, {p.memory})
                  </option>
                ))}
              </select>
            </Field>
          )}
          <div className="grid grid-cols-[repeat(auto-fit,minmax(220px,1fr))] gap-3.5">
            <Field label="Server type">
              <select
                name="server-type"
                className={cn(inputClass, "w-full")}
                value={type}
                disabled={catalog.status !== "ready"}
                onChange={(e) => setType(e.target.value)}
              >
                {!types.length && <option value={type}>Unavailable</option>}
                {types.map((t) => (
                  <option key={t.id} value={t.id}>
                    {t.label}
                  </option>
                ))}
              </select>
            </Field>
            <Field label="Server name (players connect via <name>.domain)">
              <input
                name="server-name"
                className={cn(inputClass, "font-mono")}
                value={name}
                onChange={(e) =>
                  setName(
                    e.target.value
                      .toLowerCase()
                      .replace(/[^a-z0-9-]+/g, "-")
                      .replace(/^-+/g, ""),
                  )
                }
                placeholder="my-server"
                pattern="[a-z0-9][a-z0-9\-]{0,38}[a-z0-9]"
                maxLength={40}
                autoComplete="off"
                spellCheck={false}
                required
              />
            </Field>
          </div>
          {typeSpec?.modpackRequired && (
            <Field label={`Modpack (${typeSpec.label}: URL or slug)`}>
              <input
                name="modpack"
                className={cn(inputClass, "font-mono")}
                value={modpack}
                onChange={(e) => setModpack(e.target.value)}
                placeholder={
                  type === "modrinth"
                    ? "https://modrinth.com/modpack/…"
                    : "https://www.curseforge.com/minecraft/modpacks/…"
                }
                autoComplete="off"
                spellCheck={false}
                required
              />
            </Field>
          )}
          <div className="grid grid-cols-[repeat(auto-fit,minmax(150px,1fr))] gap-3.5">
            <Field label="Minecraft version">
              <input
                name="minecraft-version"
                className={cn(inputClass, "font-mono")}
                value={version}
                onChange={(e) => setVersion(e.target.value)}
                placeholder={typeSpec?.defaultVersion || "pack decides"}
                autoComplete="off"
                spellCheck={false}
              />
            </Field>
            <Field label="Memory">
              <select
                name="memory"
                className={cn(inputClass, "w-full")}
                value={memory}
                onChange={(e) => setMemory(e.target.value)}
              >
                {MEMORY_OPTIONS.map((m) => (
                  <option key={m} value={m}>
                    {m}
                  </option>
                ))}
              </select>
            </Field>
            <Field label="Max players">
              <input
                name="max-players"
                className={inputClass}
                type="number"
                min={1}
                max={1000}
                value={maxPlayers}
                onChange={(e) => setMaxPlayers(e.target.value)}
                required
              />
            </Field>
            <Field label="Difficulty">
              <select
                name="difficulty"
                className={cn(inputClass, "w-full")}
                value={difficulty}
                onChange={(e) => setDifficulty(e.target.value)}
              >
                {["peaceful", "easy", "normal", "hard"].map((d) => (
                  <option key={d} value={d}>
                    {d}
                  </option>
                ))}
              </select>
            </Field>
          </div>
          <Field label="MOTD (optional)">
            <input
              name="motd"
              className={inputClass}
              value={motd}
              onChange={(e) => setMotd(e.target.value)}
              placeholder="Welcome to my server!"
              maxLength={120}
              autoComplete="off"
            />
          </Field>
          <Field label="Extra settings (optional, one KEY=VALUE per line)">
            <textarea
              name="extra-settings"
              className={cn(inputClass, "min-h-20 font-mono text-[0.85rem]")}
              value={extraEnv}
              onChange={(e) => setExtraEnv(e.target.value)}
              placeholder={"VIEW_DISTANCE=12\nPVP=true"}
              spellCheck={false}
            />
          </Field>
          <label className="inline-flex items-center gap-1.5 text-[0.88rem] text-dim">
            <input
              name="start-now"
              type="checkbox"
              checked={startNow}
              onChange={(e) => setStartNow(e.target.checked)}
            />
            Start the server right after creating it
          </label>
          <p className="m-0 text-[0.82rem] text-dim">
            The config is written to disk immediately (a free RCON port is assigned automatically);
            the first start downloads the server or modpack and can take several minutes.
          </p>
          <div className="flex flex-wrap items-center gap-2">
            <Button onClick={() => setShowEnvPreview((v) => !v)}>
              {showEnvPreview ? "Hide .env preview" : "Preview .env"}
            </Button>
            <Button onClick={copyEnv}>Copy .env</Button>
            <Button onClick={downloadEnv}>Download .env</Button>
          </div>
          {showEnvPreview && (
            <pre className="m-0 max-h-48 overflow-auto rounded-lg border border-border bg-black/30 p-3 font-mono text-[0.8rem] leading-relaxed">
              {buildEnvPreview()}
            </pre>
          )}
          <div className="flex flex-wrap gap-2">
            <Button variant="primary" type="submit" disabled={sending || !typeSpec}>
              {sending ? "Creating…" : "Create server"}
            </Button>
            <Button onClick={onClose}>Cancel</Button>
          </div>
        </fieldset>
      </form>
    </Modal>
  );
}
