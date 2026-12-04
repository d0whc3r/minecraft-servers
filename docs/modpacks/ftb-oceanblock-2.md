# FTB OceanBlock 2 Server

FTB OceanBlock 2 is an ocean survival and automation modpack. Build up resources and machinery while exploring a world covered in water.

**Tags**: ocean, survival, technology, automation, quests

- [Versions and configuration](#versions-and-configuration)
- [Quick start](#quick-start)
- [Client and connection](#client-and-connection)
- [Sources](#sources)

## Versions and configuration

| Component    | Selection                                                            |
| ------------ | -------------------------------------------------------------------- |
| Pack release | `1.23.0`                                                             |
| Minecraft    | `1.21.1`                                                             |
| Loader       | NeoForge                                                             |
| Java         | 21 via the `java21` image tag                                        |
| Installation | CurseForge release file URL                                          |
| Memory       | `8G`                                                                 |
| Profile      | [`ftb-oceanblock-2.env`](../../config/modpacks/ftb-oceanblock-2.env) |

Leave world generation to the pack's bundled configuration. Check that the ocean start generates correctly before inviting players. The memory setting is an initial allocation and does not imply a player capacity.

## Quick start

```bash
mcservers profile validate official:ftb-oceanblock-2
mcservers start ftb-oceanblock-2
docker logs -f mc-ftb-oceanblock-2
```

Wait for the server to log `Done!` before connecting. First boot and client connection have yet to be verified.

Stop and back up the server with the repository scripts.

```bash
mcservers stop ftb-oceanblock-2
mcservers tui  # select ftb-oceanblock-2 and press b to back up (or use the web panel)
```

## Client and connection

Install the matching FTB OceanBlock 2 1.23.0 release for Minecraft 1.21.1. Connect through mc-router at `ftb-oceanblock-2.<MC_ROUTER_DOMAIN>`.

## Sources

Checked on 2026-12-03.

- [Selected pack release](https://www.curseforge.com/minecraft/modpacks/ftb-oceanblock-2/files/9802977)
- [FTB dedicated-server installer for 1.23.0](https://www.feed-the-beast.com/modpacks/server-files/linux/128-ftb-oceanblock-2)
- [itzg Java image tags](https://docker-minecraft-server.readthedocs.io/en/latest/versions/java/)
- [itzg Auto CurseForge installation](https://docker-minecraft-server.readthedocs.io/en/latest/types-and-platforms/mod-platforms/auto-curseforge/)
