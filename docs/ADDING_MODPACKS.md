# Adding Custom Modpacks

Add any CurseForge, Modrinth, Forge, NeoForge, Fabric, Paper, or Vanilla server using `mcservers`, the [Web `.env` Builder](https://d0whc3r.github.io/minecraft-servers/builder/), or the [Web Panel Admin UI](WEB_PANEL.md). For contributing a new official profile to this repository, see [Adding a Server Environment](ADDING_SERVER_ENV.md).

- [Fastest path: Web Builder or Admin UI](#fastest-path-web-builder-or-admin-ui)
- [CLI path: mcservers profile init](#cli-path-mcservers-profile-init)
- [Configuring by modpack type](#configuring-by-modpack-type)
- [Validating and starting](#validating-and-starting)
- [Naming rules and troubleshooting](#naming-rules-and-troubleshooting)

## Fastest Path: Web Builder or Admin UI

1. **From the Web Panel Admin UI**: Open `/panel/admin/`, click **New Server**, choose an official preset or custom `.env` settings, and save. The server appears immediately and can be started with one click.
2. **From the `.env` Builder**: Open the [Web `.env` Builder](https://d0whc3r.github.io/minecraft-servers/builder/), pick a preset or start from scratch, download `<name>.env` into `~/minecraft-servers/profiles/`, and run `mcservers create <name> local:<name>`.

## CLI Path: `mcservers profile init`

Create and validate a reusable local profile directly from the terminal:

```bash
# Scaffold ~/minecraft-servers/profiles/my-pack.env interactively
mcservers profile init my-pack

# Validate syntax, required variables, and memory format
mcservers profile validate local:my-pack

# Create the server instance and start it
mcservers create my-pack local:my-pack
mcservers start my-pack
mcservers logs my-pack
```

> [!TIP]
> All 49 official modpacks in the catalog are already embedded in `mcservers` — run `mcservers start <name>` directly without creating a profile first.

## Configuring by Modpack Type

Every profile sets at least `TYPE`, `VERSION`, and `MEMORY`. Add `JAVA_VERSION` (`java8`, `java17`, `java21`) to match the mod loader's Java requirement, and `TAGS` (comma-separated genres such as `rpg, quests, survival`) so the Web Panel can filter the server.

### CurseForge (`AUTO_CURSEFORGE`)

```dotenv
TYPE=AUTO_CURSEFORGE
CF_PAGE_URL=https://www.curseforge.com/minecraft/modpacks/<slug>
VERSION=1.21.1
MEMORY=8G
JAVA_VERSION=java21
TAGS=rpg, quests, adventure
```

Requires `CF_API_KEY` in `~/minecraft-servers/defaults.env`.

### Modrinth (`MODRINTH`)

```dotenv
TYPE=MODRINTH
MODRINTH_MODPACK=<project-slug>
VERSION=1.21.1
MEMORY=6G
JAVA_VERSION=java21
TAGS=survival, exploration
```

No API key required.

### Paper / Fabric / Forge / NeoForge

```dotenv
TYPE=PAPER
VERSION=1.21.4
MEMORY=4G
JAVA_VERSION=java21
TAGS=vanilla-plus, lightweight
```

Place custom mod JARs inside `~/minecraft-servers/servers/<name>/mods/` for `FORGE`, `NEOFORGE`, or `FABRIC` servers.

## Validating and Starting

```bash
mcservers profile validate local:my-pack
mcservers create my-pack local:my-pack
mcservers start my-pack
mcservers logs my-pack
```

Once the logs print `Done! For help, type "help"`, connect to the route displayed by `mcservers start` (or in the Web Panel Overview).

## Naming Rules and Troubleshooting

- **Server names**: lowercase letters, numbers, and hyphens only (DNS hostname label: `^[a-z0-9][a-z0-9-]*[a-z0-9]$`). Examples: `my-server`, `atm10`, `sky-01`.
- **Missing CurseForge API key**: Set `CF_API_KEY` in `~/minecraft-servers/defaults.env` (see [Standalone CLI](STANDALONE.md)).
- **Wrong Java version**: Check the modpack's Minecraft version (1.12.2 → `java8`, 1.18–1.20.4 → `java17`, 1.20.5+ → `java21`) and update `JAVA_VERSION`, then run `mcservers restart <name>`.
- **More options**: See [Custom Profiles](CUSTOM_PROFILES.md) and [Environment Variables](ENVIRONMENT_VARIABLES.md).
