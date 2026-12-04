# Craftoria Server

Progress through guided technology and magic quests in a shared world. This profile pins the original Craftoria 1.37.0 release for Minecraft 1.21.1.

**Tags**: tech, magic, automation, quests

## Versions and sources

| Setting      | Value                                                                  |
| ------------ | ---------------------------------------------------------------------- |
| Pack release | 1.37.0 (CurseForge file `8874369`)                                     |
| Minecraft    | 1.21.1                                                                 |
| Loader       | NeoForge 21.1.249                                                      |
| Java         | 21 via `java21`                                                        |
| Memory       | 8G initial heap allocation                                             |
| Profile      | [`config/modpacks/craftoria.env`](../../config/modpacks/craftoria.env) |

Sources checked on 2026-12-03.

- [Pinned client release](https://www.curseforge.com/minecraft/modpacks/craftoria/files/8874369)
- [Published server files](https://www.curseforge.com/minecraft/modpacks/craftoria/files/8874371)
- [Loader Java guidance](https://docs.neoforged.net/user/docs/)
- [Docker Java image tags](https://docker-minecraft-server.readthedocs.io/en/latest/versions/java/)
- [Auto CurseForge installation](https://docker-minecraft-server.readthedocs.io/en/latest/types-and-platforms/mod-platforms/auto-curseforge/)
- [Publisher's server setup and exclusion list](https://github.com/TeamAOF/Craftoria/blob/main/server_files/server-setup-config.yaml)
- [Craftoria author wiki](https://teamaof.github.io/AOE-Wiki/modpacks/Craftoria/)
- [Apothic Nerf release list](https://www.curseforge.com/minecraft/mc-mods/apothic-nerf)

## Setup and connection

Set `CF_API_KEY` in `defaults.env` (or `.env` in a repository checkout). Auto CurseForge reads the pinned main file's manifest to resolve the loader and mods.

The official server ZIP contains a launcher and setup configuration. The profile uses the main pack manifest with the project's dedicated-server exclusion list. The launcher configuration sets a 5 GB maximum heap. This profile starts at 8 GB for local testing.

If the installer reports a restricted download for Apothic Nerf or another required mod, use the exact CurseForge file linked in its log and put the downloaded JAR in `servers/craftoria/data/`. The container reads that folder through `CF_DOWNLOADS_REPO` on the next start. Keep the required mod in the pack.

```bash
mcservers profile validate official:craftoria
mcservers start craftoria
docker logs -f mc-craftoria
```

Players install the pinned client release and connect to `craftoria.<MC_ROUTER_DOMAIN>`. The first boot is complete when the logs show `Done! For help, type "help"`. First boot and client connection have yet to be verified.

## Server management

```bash
mcservers stop craftoria
mcservers tui  # select craftoria and press b to back up (or use the web panel)
```
