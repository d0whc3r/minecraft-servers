# Documentation Index

Technical documentation for the Minecraft Multi-Server System. For a product overview
and quick start, see the [main README](../README.md).

- [Getting started](#getting-started)
- [Interfaces](#interfaces)
- [Operations](#operations)
- [Design and development](#design--development)
- [Modpack guides](#modpack-guides)
- [Archive](#archive)

## Getting Started

| Document                                            | Description                                              |
| --------------------------------------------------- | -------------------------------------------------------- |
| [Standalone CLI](STANDALONE.md)                     | Install one executable for local Docker servers          |
| [Custom Profiles](CUSTOM_PROFILES.md)               | Create your own `.env` profile via CLI, web, or manually |
| [Quick Start](QUICKSTART.md)                        | First server in ~5 minutes, daily operations             |
| [Modpack Catalog](MODPACKS.md)                      | Server versions and memory                               |
| [Adding Modpacks](ADDING_MODPACKS.md)               | Templates and manual creation of new servers             |
| [Adding a Server Environment](ADDING_SERVER_ENV.md) | Step-by-step procedure to add a new server               |
| [Environment Variables](ENVIRONMENT_VARIABLES.md)   | Complete per-server configuration reference              |

## Interfaces

| Document                           | Description                                              |
| ---------------------------------- | -------------------------------------------------------- |
| [Web Panel](../apps/web/README.md) | Browser dashboard + admin panel (start/stop, RCON, logs) |
| [Terminal UI](TUI.md)              | Full-screen terminal dashboard (mc-tui)                  |
| [Router](ROUTER.md)                | The single entry point: domains, nip.io, routes API      |

## Operations

| Document                              | Description                                            |
| ------------------------------------- | ------------------------------------------------------ |
| [Backup & Restore](BACKUP_RESTORE.md) | Backup strategy, checksums, restore, disaster recovery |
| [Monitoring](MONITORING.md)           | Health checks, JSON output, auto-restart daemon        |
| [Troubleshooting](TROUBLESHOOTING.md) | Diagnosis and fixes for common problems                |

## Design & Development

| Document                           | Description                                            |
| ---------------------------------- | ------------------------------------------------------ |
| [Architecture](ARCHITECTURE.md)    | Template orchestration, env layering, component design |
| [CI/CD](CI_CD.md)                  | GitHub Actions workflows, caching, test pipeline       |
| [Scripts](../scripts/README.md)    | Management scripts and the shared `common.sh` library  |
| [Contributing](../CONTRIBUTING.md) | How to contribute: setup, tests, PR process            |

## Modpack Guides

One page per pre-configured server with requirements, connection info, and tuning tips:

| Server                        | Guide                                                                      |
| ----------------------------- | -------------------------------------------------------------------------- |
| Aged                          | [aged](modpacks/aged.md)                                                   |
| All of Create Aeronautics     | [all-of-create-aero](modpacks/all-of-create-aero.md)                       |
| All The Mods 10               | [all-the-mods-10](modpacks/all-the-mods-10.md)                             |
| All the Mods 9                | [all-the-mods-9](modpacks/all-the-mods-9.md)                               |
| All the Mons                  | [all-the-mons](modpacks/all-the-mons.md)                                   |
| Amazing FPS Booster           | [amazing-fps-booster](modpacks/amazing-fps-booster.md)                     |
| BlockFront                    | [blockfront](modpacks/blockfront.md)                                       |
| Cobbleverse                   | [cobbleverse](modpacks/cobbleverse.md)                                     |
| Craft to Exile 2              | [craft-to-exile-2](modpacks/craft-to-exile-2.md)                           |
| Craftoria                     | [craftoria](modpacks/craftoria.md)                                         |
| Create: Astral                | [create-astral](modpacks/create-astral.md)                                 |
| DeceasedCraft                 | [deceasedcraft](modpacks/deceasedcraft.md)                                 |
| Enigmatica 2: Expert          | [enigmatica-2-expert](modpacks/enigmatica-2-expert.md)                     |
| FTB Evolution 2               | [ftb-evolution-2](modpacks/ftb-evolution-2.md)                             |
| FTB OceanBlock 2              | [ftb-oceanblock-2](modpacks/ftb-oceanblock-2.md)                           |
| GregTech: New Horizons        | [gt-new-horizons](modpacks/gt-new-horizons.md)                             |
| Landscapes Reimagined Genesis | [landscapes-reimagined-genesis](modpacks/landscapes-reimagined-genesis.md) |
| Menagerie                     | [menagerie](modpacks/menagerie.md)                                         |
| Menagerie: Paradoxical Wilds  | [menagerie-paradoxical-wilds](modpacks/menagerie-paradoxical-wilds.md)     |
| My Hero Adventure             | [my-hero-adventure](modpacks/my-hero-adventure.md)                         |
| Parasites: Reloaded           | [parasites-reloaded](modpacks/parasites-reloaded.md)                       |
| Plants vs. Zombies+           | [plants-vs-zombies](modpacks/plants-vs-zombies.md)                         |
| Prehistoric World             | [prehistoric-world](modpacks/prehistoric-world.md)                         |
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

## Archive

Point-in-time analyses kept for historical context (may reference servers or decisions
that no longer exist):

- [Failed Servers Analysis](archive/FAILED_SERVERS_ANALYSIS.md)
