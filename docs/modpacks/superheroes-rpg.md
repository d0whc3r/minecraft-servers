# SuperHeroes RPG Server

**Tags**: superheroes, adventure, rpg, quests

## Overview

SuperHeroes RPG is a Marvel-inspired adventure pack. Players pick a hero, unlock suits and
powers, complete custom quests, and fight bosses. This guide pins the `1.21.1-10.8.0` release
and runs it on NeoForge 21.1.268.

## Verified Versions

| Component    | Selection                                                   |
| ------------ | ----------------------------------------------------------- |
| Pack release | `SuperHeroes RPG 1.21.1-10.8.0` (CurseForge file `9878068`) |
| Minecraft    | `1.21.1`                                                    |
| Loader       | NeoForge `21.1.268` (declared by the pack manifest)         |
| Java         | 21 via `JAVA_VERSION=java21`                                |
| Installation | `TYPE=AUTO_CURSEFORGE`, `CF_FILE_ID=9878068`                |
| Memory       | `10G`                                                       |
| Profile      | `config/modpacks/superheroes-rpg.env`                       |

## Sources

Verified on `2026-12-02`:

- [Project page](https://www.curseforge.com/minecraft/modpacks/superheroes-rpg) lists Minecraft
  1.21.1, NeoForge, and `1.21.1-10.8.0` as the latest release.
- [Release file](https://www.curseforge.com/minecraft/modpacks/superheroes-rpg/files/9878068)
  confirms file ID `9878068`, a 2026-11-28 upload, and a server pack file `9878075`.
- The release `manifest.json` declares `neoforge-21.1.268`, Minecraft `1.21.1`, and
  `recommendedRam: 9792`.
- [Auto CurseForge documentation](https://docker-minecraft-server.readthedocs.io/en/latest/types-and-platforms/mod-platforms/auto-curseforge/)
  documents `CF_FILE_ID` and client-mod exclusion behavior.
- The CurseForge API reported `allowModDistribution: true` for project `1311252` and a
  `downloadUrl` for file `9878068` on `2026-12-04`, so the image downloads the pack itself.
- [Java image tags](https://docker-minecraft-server.readthedocs.io/en/latest/versions/java/)
  confirm the `java21` tag exists for the `itzg/minecraft-server` image.

The loader version and memory figure are author-declared. `JAVA_VERSION=java21` is derived from
the Minecraft 1.21.1 and NeoForge 21.1 requirements.

## Quick Start

```bash
mcservers profile validate official:superheroes-rpg
mcservers start superheroes-rpg
docker logs -f mc-superheroes-rpg
```

The first boot is complete when the logs contain `Done! For help, type "help"`.

## Client Requirements

Players install the same CurseForge pack, `SuperHeroes RPG 1.21.1-10.8.0`, through the CurseForge
App or another CurseForge-compatible launcher. The client needs Java 21 and about 10GB of
allocated memory for smooth play.

## Connection

Players connect to `superheroes-rpg.<MC_ROUTER_DOMAIN>`. Replace `<MC_ROUTER_DOMAIN>` with the
value from the shared repository configuration.

## Configuration Decisions

- **Release pin:** `CF_FILE_ID=9878068` pins the release, so a new pack release does not change
  the server until the profile changes.
- **Java:** NeoForge 21.1 targets Java 21, and Minecraft 1.21.1 requires Java 21 or newer. The
  `java21` image tag matches that requirement.
- **Memory:** the manifest recommends 9792MB. `MEMORY=10G` rounds that up and leaves room for the
  JVM. This is an author recommendation, not a measured player capacity.
- **World generation:** the pack uses standard overworld, Nether, and End generation. No preset or
  bundled world is declared.
- **Excluded mods:** the server drops Easy Anvils, Easy Magic, and Visual Workbench with `CF_EXCLUDE_MODS`. While NeoForge constructs them, Puzzles Lib builds a resource manager. Thematic hooks that resource manager and crashes the boot when its own mod is not constructed yet. On the test host, 3 of 3 boots crashed with the mods and 4 of 4 boots reached `Done` without them. Thematic 1.7.2 and Puzzles Lib 21.1.66 were the latest releases on `2026-12-04` and have no fix. The server loses the anvil, enchanting table, and crafting table changes of those mods.

## First-Boot Verification

Verified on `2026-12-02`:

- Installation kept the pinned `CF_FILE_ID` and installed 173 server mods. Since `2026-12-04` the
  image downloads the pack zip itself.
- NeoForge `21.1.268` started, and the server reached `Done (14.482s)!` on Minecraft 1.21.1.
- RCON answered on port 26599 with `0 of a max of 20 players online`.
- The first attempt stopped with an Easy Anvils initializer error: `thematic` could not find its
  loader content helper. The profile now excludes the mods that trigger it (see Configuration
  Decisions).
- Mod update checks log `SSLHandshakeException` warnings. A local network filter intercepts some
  vendor endpoints. The failures stay inside the update checks, and the server started normally.

## Server Management

```bash
# Start
mcservers start superheroes-rpg

# Follow logs
docker logs -f mc-superheroes-rpg

# Stop
mcservers stop superheroes-rpg

# Back up
mcservers tui  # select superheroes-rpg and press b to back up (or use the web panel)
```

## Troubleshooting

- `The modpack authors have indicated this file is not allowed for project distribution`: the
  author turned off third-party distribution again. Download the release zip in a browser, put it
  in `servers/superheroes-rpg/data/`, and set `CF_MODPACK_ZIP=/data/<file name>` in the profile.
- `Access to https://api.curseforge.com is forbidden`: `CF_API_KEY` is missing, expired, or
  invalid. Generate a key at <https://console.curseforge.com/>.
- `No bond.thematic.api.platform.ContentHelper implementation` or `WorldHelper implementation`, followed by `Easy Anvils (easyanvils) has failed to load correctly`: the profile must keep `CF_EXCLUDE_MODS=easy-anvils,easy-magic,visual-workbench`. On an install made without it, set `CF_FORCE_SYNCHRONIZE=true` for one restart so the image removes the three mods.
- A client-only mod crashes the server: add its project slug to `CF_EXCLUDE_MODS`, then set
  `CF_FORCE_SYNCHRONIZE=true` for one restart.
