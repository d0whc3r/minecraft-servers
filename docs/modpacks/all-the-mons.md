# All the Mons Server

All the Mons combines ATM10-style technology and progression with Cobblemon catching and battles.

**Tags**: cobblemon, technology, exploration, automation, quests

- [Versions and configuration](#versions-and-configuration)
- [Quick start](#quick-start)
- [Client and connection](#client-and-connection)
- [Sources](#sources)

## Versions and configuration

| Component    | Selection                                                    |
| ------------ | ------------------------------------------------------------ |
| Pack release | `2.2.1`                                                      |
| Minecraft    | `1.21.1`                                                     |
| Loader       | NeoForge                                                     |
| Java         | 21 via the `java21` image tag                                |
| Installation | CurseForge release file URL                                  |
| Memory       | `10G`                                                        |
| Profile      | [`all-the-mons.env`](../../config/modpacks/all-the-mons.env) |

The pack combines automation and creature spawning. Start with the configured allocation and measure memory and tick time under load before raising the player limit. The memory setting is an initial allocation and does not imply a player capacity.

## Quick start

```bash
./scripts/validate-config.sh all-the-mons
./scripts/start-server.sh all-the-mons
docker logs -f mc-all-the-mons
```

Wait for the server to log `Done!` before connecting. First boot and client connection have yet to be verified.

Stop and back up the server with the repository scripts.

```bash
./scripts/stop-server.sh all-the-mons
./scripts/backup.sh all-the-mons
```

## Client and connection

Install the matching All the Mons 2.2.1 release for Minecraft 1.21.1. Connect through mc-router at `all-the-mons.<MC_ROUTER_DOMAIN>`.

## Sources

Checked on 2026-12-03.

- [Selected pack release](https://www.curseforge.com/minecraft/modpacks/all-the-mons/files/9900138)
- [2.2.1 server pack](https://www.curseforge.com/minecraft/modpacks/all-the-mons/files/9900591)
- [itzg Java image tags](https://docker-minecraft-server.readthedocs.io/en/latest/versions/java/)
- [itzg Auto CurseForge installation](https://docker-minecraft-server.readthedocs.io/en/latest/types-and-platforms/mod-platforms/auto-curseforge/)
