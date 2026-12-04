# Create: Astral Server

Build a shared industrial base and progress from Create machinery to space exploration. This profile pins 2.1.5b for Minecraft 1.18.2.

**Tags**: tech, automation, space, quests

## Versions and sources

| Setting      | Value                                                                          |
| ------------ | ------------------------------------------------------------------------------ |
| Pack release | 2.1.5b (CurseForge file `8718266`)                                             |
| Minecraft    | 1.18.2                                                                         |
| Loader       | Fabric Loader 0.18.4                                                           |
| Java         | 17 via `java17`                                                                |
| Memory       | 6G initial heap allocation                                                     |
| Profile      | [`config/modpacks/create-astral.env`](../../config/modpacks/create-astral.env) |

Sources checked on 2026-12-03.

- [Pinned client release](https://www.curseforge.com/minecraft/modpacks/create-astral/files/8718266)
- [Published server files](https://www.curseforge.com/minecraft/modpacks/create-astral/files/8718267)
- [Loader Java guidance](https://wiki.fabricmc.net/player%3Atutorials%3Ajava%3Awindows)
- [Docker Java image tags](https://docker-minecraft-server.readthedocs.io/en/latest/versions/java/)
- [Auto CurseForge installation](https://docker-minecraft-server.readthedocs.io/en/latest/types-and-platforms/mod-platforms/auto-curseforge/)
- [Publisher's release notes](https://github.com/Laskyyy/Create-Astral/releases)
- [Publisher's Vinery instructions](https://www.curseforge.com/minecraft/modpacks/create-astral/files/8388495/additional-files)

## Setup and connection

Set `CF_API_KEY` in `defaults.env` (or `.env` in a repository checkout). Auto CurseForge reads the pinned main file's manifest to resolve the loader and mods.

Upstream documents that the CurseForge server ZIP omits `vinery-1.1.4.jar`. If the installer requests the file, copy that exact JAR from the 2.1.5b client instance into `servers/create-astral/data/` and start again. If the manifest install completes but Fabric reports missing Vinery, copy the JAR into `servers/create-astral/data/mods/` before restarting. Keep Astral Vinery and its dependency installed together.

```bash
mcservers profile validate official:create-astral
mcservers start create-astral
docker logs -f mc-create-astral
```

Players install the pinned client release and connect to `create-astral.<MC_ROUTER_DOMAIN>`. The first boot is complete when the logs show `Done! For help, type "help"`. First boot and client connection have yet to be verified.

## Server management

```bash
mcservers stop create-astral
mcservers tui  # select create-astral and press b to back up (or use the web panel)
```
