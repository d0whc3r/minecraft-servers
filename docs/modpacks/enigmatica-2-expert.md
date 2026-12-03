# Enigmatica 2: Expert Server

Enigmatica 2: Expert links technology and magic through a shared progression and quest book. Release 1.93a moved to the Cleanroom loader.

**Tags**: expert, quests, technology, magic, automation

- [Versions and configuration](#versions-and-configuration)
- [Quick start](#quick-start)
- [Client and connection](#client-and-connection)
- [Sources](#sources)

## Versions and configuration

| Component    | Selection                                                                  |
| ------------ | -------------------------------------------------------------------------- |
| Pack release | `1.93a`                                                                    |
| Minecraft    | `1.12.2`                                                                   |
| Loader       | Cleanroom                                                                  |
| Java         | 25 via the `java25` image tag                                              |
| Installation | CurseForge release file URL                                                |
| Memory       | `6G`                                                                       |
| Profile      | [`enigmatica-2-expert.env`](../../config/modpacks/enigmatica-2-expert.env) |

Use an itzg Java 25 image that includes Cleanroom integration from release 2026.10.1 or later. The image manages the Cleanroom loader as in the upstream example. The author recommends starting 1.93a with a fresh installation because of removed and replaced mods. The memory setting is an initial allocation and does not imply a player capacity.

## Quick start

```bash
./scripts/validate-config.sh enigmatica-2-expert
./scripts/start-server.sh enigmatica-2-expert
docker logs -f mc-enigmatica-2-expert
```

Wait for the server to log `Done!` before connecting. First boot and client connection have yet to be verified.

Stop and back up the server with the repository scripts.

```bash
./scripts/stop-server.sh enigmatica-2-expert
./scripts/backup.sh enigmatica-2-expert
```

## Client and connection

Install the matching Enigmatica 2: Expert 1.93a release for Minecraft 1.12.2. Connect through mc-router at `enigmatica-2-expert.<MC_ROUTER_DOMAIN>`.

## Sources

Checked on 2026-12-03.

- [Selected pack release](https://www.curseforge.com/minecraft/modpacks/enigmatica2expert/files/9088147)
- [1.93a server pack](https://www.curseforge.com/minecraft/modpacks/enigmatica2expert/files/9088148) · [Author changelog](https://github.com/EnigmaticaModpacks/Enigmatica2Expert/blob/master/CHANGELOG.md) · [itzg configuration for this release](https://docker-minecraft-server.readthedocs.io/en/latest/types-and-platforms/server-types/forge/#apply-cleanroom)
- [itzg Java image tags](https://docker-minecraft-server.readthedocs.io/en/latest/versions/java/)
