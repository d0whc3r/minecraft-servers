# Craft to Exile 2 Server

Choose classes, collect gear, and explore instanced endgame maps with other players. This profile pins 2.1.4 for Minecraft 1.20.1.

**Tags**: rpg, quests, combat, exploration

## Versions and sources

| Setting      | Value                                                                                |
| ------------ | ------------------------------------------------------------------------------------ |
| Pack release | 2.1.4 (CurseForge file `8853074`)                                                    |
| Minecraft    | 1.20.1                                                                               |
| Loader       | Forge 47.4.23                                                                        |
| Java         | 17 via `java17`                                                                      |
| Memory       | 8G initial heap allocation                                                           |
| Profile      | [`config/modpacks/craft-to-exile-2.env`](../../config/modpacks/craft-to-exile-2.env) |

Sources checked on 2026-12-03.

- [Pinned client release](https://www.curseforge.com/minecraft/modpacks/craft-to-exile-2/files/8853074)
- [Published server files](https://www.curseforge.com/minecraft/modpacks/craft-to-exile-2/files/8853081)
- [Loader Java guidance](https://docs.minecraftforge.net/en/1.20.1/gettingstarted/)
- [Docker Java image tags](https://docker-minecraft-server.readthedocs.io/en/latest/versions/java/)
- [Auto CurseForge installation](https://docker-minecraft-server.readthedocs.io/en/latest/types-and-platforms/mod-platforms/auto-curseforge/)
- [Publisher's server setup instructions](https://github.com/mahjerion/Craft-to-Exile-2/wiki/Server-Setup,-Updating,-LAN,-Administrative-Commands)

## Setup and connection

Set `CF_API_KEY` in `defaults.env` (or `.env` in a repository checkout). Auto CurseForge reads the pinned main file's manifest to resolve the loader and mods.

The pack author's server instructions specify Java 17. Include entry to a shared map instance with two clients when checking gameplay.

```bash
mcservers profile validate official:craft-to-exile-2
mcservers start craft-to-exile-2
docker logs -f mc-craft-to-exile-2
```

Players install the pinned client release and connect to `craft-to-exile-2.<MC_ROUTER_DOMAIN>`. The first boot is complete when the logs show `Done! For help, type "help"`. First boot and client connection have yet to be verified.

## Server management

```bash
mcservers stop craft-to-exile-2
mcservers tui  # select craft-to-exile-2 and press b to back up (or use the web panel)
```
