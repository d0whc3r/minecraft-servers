# Documentation Index

Technical documentation for the Minecraft Multi-Server System. Browse the searchable web version at the [Documentation Portal](https://d0whc3r.github.io/minecraft-servers/docs/), or start with the [main README](../README.md).

- [Getting started](#getting-started)
- [Interfaces & deployment](#interfaces--deployment)
- [Operations](#operations)
- [Design & development](#design--development)
- [Modpack guides](#modpack-guides)
- [Archive](#archive)

## Getting Started

| Document                                            | Description                                              |
| --------------------------------------------------- | -------------------------------------------------------- |
| [Standalone CLI](STANDALONE.md)                     | Install one executable for local Docker/Podman servers   |
| [Quick Start](QUICKSTART.md)                        | First server in ~5 minutes, daily operations             |
| [Custom Profiles](CUSTOM_PROFILES.md)               | Create your own `.env` profile via CLI, web, or manually |
| [Modpack Catalog](MODPACKS.md)                      | Server versions, memory, and per-modpack guides          |
| [Adding Modpacks](ADDING_MODPACKS.md)               | Create custom CurseForge, Modrinth, Forge, Fabric, Paper |
| [Adding a Server Environment](ADDING_SERVER_ENV.md) | Step-by-step procedure to contribute an official profile |
| [Environment Variables](ENVIRONMENT_VARIABLES.md)   | Complete per-server configuration reference              |

## Interfaces & Deployment

| Document                           | Description                                               |
| ---------------------------------- | --------------------------------------------------------- |
| [Terminal UI](TUI.md)              | Built-in keyboard-driven terminal dashboard (`mcservers`) |
| [Web Panel](../apps/web/README.md) | Browser dashboard + admin panel (start/stop, RCON, logs)  |
| [Router](ROUTER.md)                | Single entry point: domains, nip.io, routes API           |
| [Kubernetes](KUBERNETES.md)        | Helm charts: run mc-router, panel, and servers in-cluster |

## Operations

| Document                              | Description                                            |
| ------------------------------------- | ------------------------------------------------------ |
| [Backup & Restore](BACKUP_RESTORE.md) | Backup strategy, checksums, restore, disaster recovery |
| [Monitoring](MONITORING.md)           | Health checks, JSON output, auto-restart daemon        |
| [Troubleshooting](TROUBLESHOOTING.md) | Diagnosis and fixes for common problems                |

## Design & Development

| Document                                    | Description                                            |
| ------------------------------------------- | ------------------------------------------------------ |
| [Architecture](ARCHITECTURE.md)             | Template orchestration, env layering, component design |
| [CI/CD](CI_CD.md)                           | GitHub Actions workflows, caching, test pipeline       |
| [Presentation Site](../apps/site/README.md) | GitHub Pages catalog and `.env` builder                |
| [Scripts](../scripts/README.md)             | Repository helper scripts and shared `common.sh`       |
| [Contributing](../CONTRIBUTING.md)          | How to contribute: setup, tests, PR process            |

## Modpack Guides

One page per pre-configured server (49 total) with requirements, connection info, and tuning tips:

| Server                        | Guide                                                                      |
| ----------------------------- | -------------------------------------------------------------------------- |
| Aged                          | [aged](modpacks/aged.md)                                                   |
| All of Create Aeronautics     | [all-of-create-aero](modpacks/all-of-create-aero.md)                       |
| All The Mods 10               | [all-the-mods-10](modpacks/all-the-mods-10.md)                             |
| All The Mods 10: To the Sky   | [all-the-mods-10-sky](modpacks/all-the-mods-10-sky.md)                     |
| All The Mods 11               | [all-the-mods-11](modpacks/all-the-mods-11.md)                             |
| All the Mods 9                | [all-the-mods-9](modpacks/all-the-mods-9.md)                               |
| All the Mons                  | [all-the-mons](modpacks/all-the-mons.md)                                   |
| Amazing FPS Booster           | [amazing-fps-booster](modpacks/amazing-fps-booster.md)                     |
| Better MC [FORGE] BMC4        | [better-mc-bmc4](modpacks/better-mc-bmc4.md)                               |
| Better MC [NEOFORGE] BMC5     | [better-mc-bmc5](modpacks/better-mc-bmc5.md)                               |
| BlockFront                    | [blockfront](modpacks/blockfront.md)                                       |
| Cobblemon Official [Fabric]   | [cobblemon](modpacks/cobblemon.md)                                         |
| Cobbleverse                   | [cobbleverse](modpacks/cobbleverse.md)                                     |
| Craft to Exile 2              | [craft-to-exile-2](modpacks/craft-to-exile-2.md)                           |
| Craftoria                     | [craftoria](modpacks/craftoria.md)                                         |
| Create: Astral                | [create-astral](modpacks/create-astral.md)                                 |
| Cursed Walking                | [cursed-walking](modpacks/cursed-walking.md)                               |
| DawnCraft                     | [dawncraft](modpacks/dawncraft.md)                                         |
| DeceasedCraft                 | [deceasedcraft](modpacks/deceasedcraft.md)                                 |
| Enigmatica 2: Expert          | [enigmatica-2-expert](modpacks/enigmatica-2-expert.md)                     |
| FTB Evolution 2               | [ftb-evolution-2](modpacks/ftb-evolution-2.md)                             |
| FTB OceanBlock 2              | [ftb-oceanblock-2](modpacks/ftb-oceanblock-2.md)                           |
| FTB StoneBlock 4              | [stoneblock4](modpacks/stoneblock4.md)                                     |
| GregTech: New Horizons        | [gt-new-horizons](modpacks/gt-new-horizons.md)                             |
| Homestead                     | [homestead](modpacks/homestead.md)                                         |
| Landscapes Reimagined Genesis | [landscapes-reimagined-genesis](modpacks/landscapes-reimagined-genesis.md) |
| Menagerie                     | [menagerie](modpacks/menagerie.md)                                         |
| Menagerie: Paradoxical Wilds  | [menagerie-paradoxical-wilds](modpacks/menagerie-paradoxical-wilds.md)     |
| My Hero Adventure             | [my-hero-adventure](modpacks/my-hero-adventure.md)                         |
| Parasites: Reloaded           | [parasites-reloaded](modpacks/parasites-reloaded.md)                       |
| Pixelmon                      | [pixelmon](modpacks/pixelmon.md)                                           |
| Plants vs. Zombies+           | [plants-vs-zombies](modpacks/plants-vs-zombies.md)                         |
| Prehistoric World             | [prehistoric-world](modpacks/prehistoric-world.md)                         |
| Prominence II: Hasturian Era  | [prominence-2](modpacks/prominence-2.md)                                   |
| RLCraft                       | [rlcraft](modpacks/rlcraft.md)                                             |
| RLCraft Dregora               | [rlcraft-dregora](modpacks/rlcraft-dregora.md)                             |
| SkyFactory 4                  | [skyfactory4](modpacks/skyfactory4.md)                                     |
| Slimes Adventure              | [slimes-adventure](modpacks/slimes-adventure.md)                           |
| Society: Sunlit Valley        | [society-sunlit](modpacks/society-sunlit.md)                               |
| Solo Leveling: Level Up       | [solo-leveling-level-up](modpacks/solo-leveling-level-up.md)               |
| Solo Leveling: Reawakening    | [solo-leveling-reawakening](modpacks/solo-leveling-reawakening.md)         |
| Solo Leveling: Shadows        | [solo-leveling-shadows](modpacks/solo-leveling-shadows.md)                 |
| SoloCraft                     | [solocraft-modpack](modpacks/solocraft-modpack.md)                         |
| SteamPunk [LPS]               | [steampunk-lps](modpacks/steampunk-lps.md)                                 |
| SuperHeroes RPG               | [superheroes-rpg](modpacks/superheroes-rpg.md)                             |
| Unofficial Dragon Block C     | [unofficial-dragon-block-c](modpacks/unofficial-dragon-block-c.md)         |
| Vanilla (Paper)               | [vanilla](modpacks/vanilla.md)                                             |
| Vault Hunters Third Edition   | [vault-hunters-3](modpacks/vault-hunters-3.md)                             |
| Zombie Invade 100 Days        | [zombie-invade-100-days](modpacks/zombie-invade-100-days.md)               |

## Archive

Point-in-time analyses kept for historical context (may reference servers or decisions that no longer exist):

- [Failed Servers Analysis](archive/FAILED_SERVERS_ANALYSIS.md)
