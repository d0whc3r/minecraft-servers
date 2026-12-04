# GregTech: New Horizons Server

GregTech: New Horizons is an expert progression pack built around large factories and long, interconnected quests.

**Tags**: expert, technology, automation, progression, quests

- [Versions and configuration](#versions-and-configuration)
- [Quick start](#quick-start)
- [Client and connection](#client-and-connection)
- [Sources](#sources)

## Versions and configuration

| Component    | Selection                                                          |
| ------------ | ------------------------------------------------------------------ |
| Pack release | `2.9.2`                                                            |
| Minecraft    | `1.7.10`                                                           |
| Loader       | Forge with lwjgl3ify                                               |
| Java         | 25 via the `java25` image tag                                      |
| Installation | Native itzg installer with `GTNH_PACK_VERSION=2.9.2`               |
| Memory       | `6G`                                                               |
| Profile      | [`gt-new-horizons.env`](../../config/modpacks/gt-new-horizons.env) |

The native GTNH installer selects the official Java 17–26 server archive on Java 25. The profile uses the Realistic World Generation preset from the itzg GTNH example. Install the matching GTNH 2.9.2 release from the project before connecting. The memory setting is an initial allocation and does not imply a player capacity.

## Quick start

```bash
mcservers profile validate official:gt-new-horizons
mcservers start gt-new-horizons
docker logs -f mc-gt-new-horizons
```

Wait for the server to log `Done!` before connecting. First boot and client connection have yet to be verified.

Stop and back up the server with the repository scripts.

```bash
mcservers stop gt-new-horizons
mcservers tui  # select gt-new-horizons and press b to back up (or use the web panel)
```

## Client and connection

Install the matching GregTech: New Horizons 2.9.2 release for Minecraft 1.7.10. Connect through mc-router at `gt-new-horizons.<MC_ROUTER_DOMAIN>`.

## Sources

Checked on 2026-12-03.

- [Selected pack release](https://www.gtnewhorizons.com/version-history/)
- [itzg native GTNH installation example](https://github.com/itzg/docker-minecraft-server/blob/master/examples/gtnh/docker-compose-type-gtnh.yaml)
- [itzg Java image tags](https://docker-minecraft-server.readthedocs.io/en/latest/versions/java/)
- [itzg GTNH server defaults](https://github.com/itzg/docker-minecraft-server/blob/master/examples/gtnh/docker-compose.yaml)
