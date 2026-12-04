# All the Mods 9 Server

Run a broad technology, magic, and exploration pack on Forge 1.20.1. This profile pins the main ATM9 1.1.1 release.

**Tags**: tech, magic, automation, quests

## Versions and sources

| Setting      | Value                                                                            |
| ------------ | -------------------------------------------------------------------------------- |
| Pack release | 1.1.1 (CurseForge file `7097953`)                                                |
| Minecraft    | 1.20.1                                                                           |
| Loader       | Forge 47.4.0                                                                     |
| Java         | 17 via `java17`                                                                  |
| Memory       | 10G initial heap allocation                                                      |
| Profile      | [`config/modpacks/all-the-mods-9.env`](../../config/modpacks/all-the-mods-9.env) |

Sources checked on 2026-12-03.

- [Pinned client release](https://www.curseforge.com/minecraft/modpacks/all-the-mods-9/files/7097953)
- [Published server files](https://www.curseforge.com/minecraft/modpacks/all-the-mods-9/files/7097957)
- [Loader Java guidance](https://docs.minecraftforge.net/en/1.20.1/gettingstarted/)
- [Docker Java image tags](https://docker-minecraft-server.readthedocs.io/en/latest/versions/java/)
- [Auto CurseForge installation](https://docker-minecraft-server.readthedocs.io/en/latest/types-and-platforms/mod-platforms/auto-curseforge/)
- [All the Mods server guidance](https://allthemods.github.io/alltheguides/help/server/)

## Setup and connection

Set `CF_API_KEY` in `defaults.env` (or `.env` in a repository checkout). Auto CurseForge reads the pinned main file's manifest to resolve the loader and mods.

This release belongs to the main ATM9 project. Install the pinned client file to match the server's mod list.

```bash
mcservers profile validate official:all-the-mods-9
mcservers start all-the-mods-9
docker logs -f mc-all-the-mods-9
```

Players install the pinned client release and connect to `all-the-mods-9.<MC_ROUTER_DOMAIN>`. The first boot is complete when the logs show `Done! For help, type "help"`. First boot and client connection have yet to be verified.

## Server management

```bash
mcservers stop all-the-mods-9
mcservers tui  # select all-the-mods-9 and press b to back up (or use the web panel)
```
