# All of Create Aeronautics Server

Build Create machinery and fly player-built aircraft together. This profile pins the 3.3 release for Minecraft 1.21.1.

**Tags**: tech, automation, exploration, vehicles

## Versions and sources

| Setting      | Value                                                                                    |
| ------------ | ---------------------------------------------------------------------------------------- |
| Pack release | 3.3 (CurseForge file `9916647`)                                                          |
| Minecraft    | 1.21.1                                                                                   |
| Loader       | NeoForge from the pinned manifest                                                        |
| Java         | 21 via `java21`                                                                          |
| Memory       | 8G initial heap allocation                                                               |
| Profile      | [`config/modpacks/all-of-create-aero.env`](../../config/modpacks/all-of-create-aero.env) |

Sources checked on 2026-12-03.

- [Pinned client release](https://www.curseforge.com/minecraft/modpacks/all-of-create-aeronautics/files/9916647)
- [Published server files](https://www.curseforge.com/minecraft/modpacks/all-of-create-aeronautics/files/9916663)
- [Loader Java guidance](https://docs.neoforged.net/user/docs/)
- [Docker Java image tags](https://docker-minecraft-server.readthedocs.io/en/latest/versions/java/)
- [Auto CurseForge installation](https://docker-minecraft-server.readthedocs.io/en/latest/types-and-platforms/mod-platforms/auto-curseforge/)

## Setup and connection

Set `CF_API_KEY` in `defaults.env` (or `.env` in a repository checkout). Auto CurseForge reads the pinned main file's manifest to resolve the loader and mods.

The flight setting allows legitimate movement aboard aircraft. Include aircraft assembly and movement with two clients in the first gameplay check.

```bash
mcservers profile validate official:all-of-create-aero
mcservers start all-of-create-aero
docker logs -f mc-all-of-create-aero
```

Players install the pinned client release and connect to `all-of-create-aero.<MC_ROUTER_DOMAIN>`. The first boot is complete when the logs show `Done! For help, type "help"`. First boot and client connection have yet to be verified.

## Server management

```bash
mcservers stop all-of-create-aero
mcservers tui  # select all-of-create-aero and press b to back up (or use the web panel)
```
