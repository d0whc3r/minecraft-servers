# SteamPunk [LPS] Server

Build machinery and trains in a steampunk progression pack. This profile pins the Minecraft 1.20.1 edition of v19.

**Tags**: tech, steampunk, exploration, quests

## Versions and sources

| Setting      | Value                                                                          |
| ------------ | ------------------------------------------------------------------------------ |
| Pack release | v19 (CurseForge file `8120708`)                                                |
| Minecraft    | 1.20.1                                                                         |
| Loader       | Forge 47.4.20                                                                  |
| Java         | 17 via `java17`                                                                |
| Memory       | 8G initial heap allocation                                                     |
| Profile      | [`config/modpacks/steampunk-lps.env`](../../config/modpacks/steampunk-lps.env) |

Sources checked on 2026-12-03.

- [Pinned client release](https://www.curseforge.com/minecraft/modpacks/steam-punk/files/8120708)
- [Published server files](https://www.curseforge.com/minecraft/modpacks/steam-punk/files/8120721)
- [Loader Java guidance](https://docs.minecraftforge.net/en/1.20.1/gettingstarted/)
- [Docker Java image tags](https://docker-minecraft-server.readthedocs.io/en/latest/versions/java/)
- [Auto CurseForge installation](https://docker-minecraft-server.readthedocs.io/en/latest/types-and-platforms/mod-platforms/auto-curseforge/)

## Setup and connection

Set `CF_API_KEY` in `defaults.env` (or `.env` in a repository checkout). Auto CurseForge reads the pinned main file's manifest to resolve the loader and mods.

SteamPunk also has a separately versioned Minecraft 1.19.2 branch. Use the 1.20.1 v19 files linked above.

```bash
mcservers profile validate official:steampunk-lps
mcservers start steampunk-lps
docker logs -f mc-steampunk-lps
```

Players install the pinned client release and connect to `steampunk-lps.<MC_ROUTER_DOMAIN>`. The first boot is complete when the logs show `Done! For help, type "help"`. First boot and client connection have yet to be verified.

## Server management

```bash
mcservers stop steampunk-lps
mcservers tui  # select steampunk-lps and press b to back up (or use the web panel)
```
