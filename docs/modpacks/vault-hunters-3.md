# Vault Hunters Third Edition Server

Vault Hunters Third Edition is a progression RPG built around vault runs, loot and character builds.

**Tags**: rpg, dungeons, progression, exploration, loot

- [Versions and configuration](#versions-and-configuration)
- [Quick start](#quick-start)
- [Client and connection](#client-and-connection)
- [Sources](#sources)

## Versions and configuration

| Component    | Selection                                                          |
| ------------ | ------------------------------------------------------------------ |
| Pack release | `3.22.1`                                                           |
| Minecraft    | `1.18.2`                                                           |
| Loader       | Forge                                                              |
| Java         | 17 via the `java17` image tag                                      |
| Installation | CurseForge release file URL                                        |
| Memory       | `8G`                                                               |
| Profile      | [`vault-hunters-3.env`](../../config/modpacks/vault-hunters-3.env) |

Install the official Third Edition release, 3.22.1. Vault Hunters Third Edition Remastered is a separate pack. The memory setting is an initial allocation and does not imply a player capacity.

## Quick start

```bash
mcservers profile validate official:vault-hunters-3
mcservers start vault-hunters-3
docker logs -f mc-vault-hunters-3
```

Wait for the server to log `Done!` before connecting. First boot and client connection have yet to be verified.

Stop and back up the server with the repository scripts.

```bash
mcservers stop vault-hunters-3
mcservers tui  # select vault-hunters-3 and press b to back up (or use the web panel)
```

## Client and connection

Install the matching Vault Hunters Third Edition 3.22.1 release for Minecraft 1.18.2. Connect through mc-router at `vault-hunters-3.<MC_ROUTER_DOMAIN>`.

## Sources

Checked on 2026-12-03.

- [Selected pack release](https://www.curseforge.com/minecraft/modpacks/vault-hunters-1-18-2/files/9761906)
- [3.22.1 dedicated server files](https://www.curseforge.com/minecraft/modpacks/vault-hunters-1-18-2/files/9761906/additional-files)
- [itzg Java image tags](https://docker-minecraft-server.readthedocs.io/en/latest/versions/java/)
- [itzg Auto CurseForge installation](https://docker-minecraft-server.readthedocs.io/en/latest/types-and-platforms/mod-platforms/auto-curseforge/)
