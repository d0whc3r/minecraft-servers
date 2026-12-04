# FTB Evolution 2 Server

FTB Evolution 2 combines technology, magic and questing in a generalist pack for Minecraft 26.1.2.

**Tags**: technology, magic, quests, automation, exploration

- [Versions and configuration](#versions-and-configuration)
- [Quick start](#quick-start)
- [Client and connection](#client-and-connection)
- [Sources](#sources)

## Versions and configuration

| Component    | Selection                                                          |
| ------------ | ------------------------------------------------------------------ |
| Pack release | `1.12.0`                                                           |
| Minecraft    | `26.1.2`                                                           |
| Loader       | NeoForge                                                           |
| Java         | 25 via the `java25` image tag                                      |
| Installation | CurseForge release file URL                                        |
| Memory       | `8G`                                                               |
| Profile      | [`ftb-evolution-2.env`](../../config/modpacks/ftb-evolution-2.env) |

Minecraft 26.1 requires Java 25. The pack release number 1.12.0 is separate from the Minecraft version 26.1.2. The memory setting is an initial allocation and does not imply a player capacity.

## Quick start

```bash
mcservers profile validate official:ftb-evolution-2
mcservers start ftb-evolution-2
docker logs -f mc-ftb-evolution-2
```

Wait for the server to log `Done!` before connecting. First boot and client connection have yet to be verified.

Stop and back up the server with the repository scripts.

```bash
mcservers stop ftb-evolution-2
mcservers tui  # select ftb-evolution-2 and press b to back up (or use the web panel)
```

## Client and connection

Install the matching FTB Evolution 2 1.12.0 release for Minecraft 26.1.2. Connect through mc-router at `ftb-evolution-2.<MC_ROUTER_DOMAIN>`.

## Sources

Checked on 2026-12-03.

- [Selected pack release](https://www.curseforge.com/minecraft/modpacks/ftb-evolution-2/files/9972545)
- [FTB release notes and dedicated-server installer](https://www.feed-the-beast.com/modpacks/135-FTB-Evolution-2/versions)
- [itzg Java image tags](https://docker-minecraft-server.readthedocs.io/en/latest/versions/java/)
- [Minecraft 26.1 Java requirement](https://feedback.minecraft.net/hc/en-us/articles/44551668333837-Minecraft-Java-Edition-26-1)
- [itzg Auto CurseForge installation](https://docker-minecraft-server.readthedocs.io/en/latest/types-and-platforms/mod-platforms/auto-curseforge/)
