import { describe, expect, it } from "vitest";
import { serializePortableProfile } from "@minecraft-servers/profiles/portable-env";

const fields = {
  name: "  My-SERVER ",
  type: "AUTO_CURSEFORGE",
  version: "LATEST",
  memory: "512M",
  modpack: "",
  difficulty: "hard",
  maxPlayers: " 20 ",
  motd: 'A "quoted" # server',
  extraEnv: "  # comment\r\n PVP=true\r\n\r\n VIEW_DISTANCE=10 ",
};

describe("portable server profiles", () => {
  it.each([
    ["AUTO_CURSEFORGE", " the-pack ", "CF_SLUG=the-pack"],
    [
      "AUTO_CURSEFORGE",
      " https://www.curseforge.com/minecraft/modpacks/the-pack ",
      "CF_PAGE_URL=https://www.curseforge.com/minecraft/modpacks/the-pack",
    ],
    ["MODRINTH", " the-pack ", "MODRINTH_MODPACK=the-pack"],
  ])("formats the %s modpack source %s", (type, modpack, expected) => {
    expect(serializePortableProfile({ ...fields, type, modpack })).toContain(`\n${expected}\n`);
  });

  it("preserves the Builder profile with Java, MOTD and extra variables", () => {
    expect(serializePortableProfile({ ...fields, javaVersion: "java21" })).toBe(
      [
        "# my-server - Custom Minecraft server profile",
        "SERVER_NAME=my-server",
        "TYPE=AUTO_CURSEFORGE",
        "VERSION=LATEST",
        "MEMORY=512M",
        "JAVA_VERSION=java21",
        "ENABLE_RCON=true",
        "MAX_PLAYERS=20",
        "DIFFICULTY=hard",
        'MOTD="A \\"quoted\\" # server"',
        "PVP=true",
        "VIEW_DISTANCE=10",
        "",
      ].join("\n"),
    );
  });

  it("preserves the Admin defaults with no Java override or blank optional fields", () => {
    const env = serializePortableProfile({
      ...fields,
      name: "",
      type: "PAPER",
      version: "1.21.4",
      memory: "4G",
      difficulty: "",
      maxPlayers: "",
      motd: "",
      extraEnv: "",
      modpack: "ignored-for-paper",
    });
    expect(env).toBe(
      "# my-server - Custom Minecraft server profile\nSERVER_NAME=my-server\nTYPE=PAPER\nVERSION=1.21.4\nMEMORY=4G\nENABLE_RCON=true\n",
    );
  });
});
