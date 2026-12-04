interface PortableProfile {
  name: string;
  type: string;
  version: string;
  memory: string;
  javaVersion?: string;
  modpack: string;
  difficulty: string;
  maxPlayers: string;
  motd: string;
  extraEnv: string;
}

export function profileEnvName(name: string) {
  return name.trim().toLowerCase() || "my-server";
}

export function profileExtraLines(extraEnv: string) {
  return extraEnv
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter((line) => line && !line.startsWith("#"));
}

function quoteEnvValue(value: string) {
  if (/[\s#"']/.test(value)) {
    return `"${value.replaceAll("\\", "\\\\").replaceAll('"', '\\"')}"`;
  }
  return value;
}

export function serializePortableProfile(profile: PortableProfile) {
  const name = profileEnvName(profile.name);
  const lines = [
    `# ${name} - Custom Minecraft server profile`,
    `SERVER_NAME=${name}`,
    `TYPE=${profile.type}`,
    `VERSION=${profile.version}`,
    `MEMORY=${profile.memory}`,
  ];
  if (profile.javaVersion) lines.push(`JAVA_VERSION=${profile.javaVersion}`);

  const modpack = profile.modpack.trim();
  if (modpack && profile.type === "MODRINTH") lines.push(`MODRINTH_MODPACK=${modpack}`);
  if (modpack && profile.type === "AUTO_CURSEFORGE") {
    const key = /^https?:\/\//.test(modpack) ? "CF_PAGE_URL" : "CF_SLUG";
    lines.push(`${key}=${modpack}`);
  }

  lines.push("ENABLE_RCON=true");
  const maxPlayers = profile.maxPlayers.trim();
  const motd = profile.motd.trim();
  if (maxPlayers) lines.push(`MAX_PLAYERS=${maxPlayers}`);
  if (profile.difficulty) lines.push(`DIFFICULTY=${profile.difficulty}`);
  if (motd) lines.push(`MOTD=${quoteEnvValue(motd)}`);
  lines.push(...profileExtraLines(profile.extraEnv));
  return `${lines.join("\n")}\n`;
}
