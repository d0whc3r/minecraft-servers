# RLCraft Dregora Server

RLCraft Dregora is a separate hardcore survival campaign with custom OpenTerrainGenerator biomes and structures. This profile requires the author's dedicated server files to be prepared before the first start.

**Tags**: hardcore, survival, rpg, exploration, dungeons

- [Versions and configuration](#versions-and-configuration)
- [Quick start](#quick-start)
- [Client and connection](#client-and-connection)
- [Sources](#sources)

## Versions and configuration

| Component    | Selection                                                          |
| ------------ | ------------------------------------------------------------------ |
| Pack release | `1.1.2b`                                                           |
| Minecraft    | `1.12.2`                                                           |
| Loader       | Forge 14.23.5.2860                                                 |
| Java         | 8 via the `java8` image tag                                        |
| Installation | Official dedicated server ZIP deployed through `GENERIC_PACK`      |
| Memory       | `8G`                                                               |
| Profile      | [`rlcraft-dregora.env`](../../config/modpacks/rlcraft-dregora.env) |

The pack author recommends 8 GB for the server. OTG uses both the level type and the world directory name to choose the DregoraRL preset. Keep at least a 20,000-block world-border radius so built-in teleporters can reach their destinations.

## Quick start

### Prepare the dedicated files

1. Download the [1.1.2b server ZIP](https://www.curseforge.com/minecraft/modpacks/rlcraft-dregora/files/7285709) and read the included `SERVER README OR DIE.txt`.
2. Inspect the ZIP. If it contains a wrapper directory or bundled launch files, repackage its server content so `mods/`, `config/` and any other pack data are at the root. Leave out the Forge installer or server JAR and launch scripts. The container installs and starts Forge.
3. Stage the ZIP at `servers/rlcraft-dregora/mods/rlcraft-dregora-1.1.2b-server.zip`. The profile requires that file on first start and applies it to the mounted data directory. Keep the world-generation settings from the profile, including `LEVEL=DregoraRL` and `LEVEL_TYPE=OTG`.

```bash
mcservers profile validate official:rlcraft-dregora
mcservers start rlcraft-dregora
docker logs -f mc-rlcraft-dregora
```

Wait for the server to log `Done!` before connecting. First boot and client connection have yet to be verified.

Stop and back up the server with the repository scripts.

```bash
mcservers stop rlcraft-dregora
mcservers tui  # select rlcraft-dregora and press b to back up (or use the web panel)
```

## Client and connection

Install the matching RLCraft Dregora 1.1.2b release for Minecraft 1.12.2. Connect through mc-router at `rlcraft-dregora.<MC_ROUTER_DOMAIN>`.

## Sources

Checked on 2026-12-03.

- [Selected pack release](https://www.curseforge.com/minecraft/modpacks/rlcraft-dregora/files/7285701)
- [Server pack 7285709](https://www.curseforge.com/minecraft/modpacks/rlcraft-dregora/files/7285709) · [Author setup and memory guidance](https://www.curseforge.com/minecraft/modpacks/rlcraft-dregora)
- [itzg Java image tags](https://docker-minecraft-server.readthedocs.io/en/latest/versions/java/)
- [itzg Forge installation](https://docker-minecraft-server.readthedocs.io/en/latest/types-and-platforms/server-types/forge/)
- [itzg generic server packs](https://docker-minecraft-server.readthedocs.io/en/latest/mods-and-plugins/#generic-pack)
