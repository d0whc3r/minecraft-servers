# Society: Sunlit Valley Server

Run a farming, animal-raising, and trading world inspired by Stardew Valley. This profile pins 4.2.2 for Minecraft 1.20.1.

**Tags**: farming, economy, cozy, survival

## Versions and sources

| Setting      | Value                                                                            |
| ------------ | -------------------------------------------------------------------------------- |
| Pack release | 4.2.2 (CurseForge file `9792131`)                                                |
| Minecraft    | 1.20.1                                                                           |
| Loader       | Forge from the pinned manifest                                                   |
| Java         | 17 via `java17`                                                                  |
| Memory       | 6G initial heap allocation                                                       |
| Profile      | [`config/modpacks/society-sunlit.env`](../../config/modpacks/society-sunlit.env) |

Sources checked on 2026-12-03.

- [Pinned client release](https://www.curseforge.com/minecraft/modpacks/society-sunlit-valley/files/9792131)
- [Published server files](https://www.curseforge.com/minecraft/modpacks/society-sunlit-valley/files/9820420)
- [Loader Java guidance](https://docs.minecraftforge.net/en/1.20.1/gettingstarted/)
- [Docker Java image tags](https://docker-minecraft-server.readthedocs.io/en/latest/versions/java/)
- [Auto CurseForge installation](https://docker-minecraft-server.readthedocs.io/en/latest/types-and-platforms/mod-platforms/auto-curseforge/)

## Setup and connection

Set `CF_API_KEY` in `defaults.env` (or `.env` in a repository checkout). Auto CurseForge reads the pinned main file's manifest to resolve the loader and mods.

Upstream labels its matching server ZIP 4.2.2a. Its changelog identifies a fix to the server ZIP's launch arguments. The repository launcher supplies its own JVM arguments while installing the 4.2.2 manifest.

```bash
mcservers profile validate official:society-sunlit
mcservers start society-sunlit
docker logs -f mc-society-sunlit
```

Players install the pinned client release and connect to `society-sunlit.<MC_ROUTER_DOMAIN>`. The first boot is complete when the logs show `Done! For help, type "help"`. First boot and client connection have yet to be verified.

## Server management

```bash
mcservers stop society-sunlit
mcservers tui  # select society-sunlit and press b to back up (or use the web panel)
```
