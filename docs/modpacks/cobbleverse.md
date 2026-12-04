# Cobbleverse Modpack Server

**Modrinth**: https://modrinth.com/modpack/cobbleverse  
**Type**: Fabric-based Pokemon adventure modpack with Cobblemon  
**Tags**: pokemon, adventure, progression  
**Minecraft Version**: 1.21.1  
**Modpack Version**: COBBLEVERSE 1.8.1, which bundles Cobblemon 1.8.4  
**Memory**: 8GB

## Overview

Cobbleverse is a comprehensive Pokemon-themed modpack featuring Cobblemon, the popular Pokemon mod for Minecraft. It includes adventure, exploration, and quality-of-life improvements for an immersive Pokemon experience.

## Quick Start

```bash
# Start the server
mcservers start cobbleverse

# Monitor startup (first time will take 5-10 minutes)
docker logs -f mc-cobbleverse

# Wait for: "Done! For help, type 'help'"
```

## Server Details

| Setting         | Value                            |
| --------------- | -------------------------------- |
| **Route**       | `cobbleverse.<MC_ROUTER_DOMAIN>` |
| **Modpack**     | COBBLEVERSE 1.8.1                |
| **Memory**      | 8GB                              |
| **Type**        | Modrinth (Fabric)                |
| **Max Players** | 20                               |
| **Difficulty**  | Normal                           |
| **Mode**        | Survival                         |

## Connection

- **Address**: `cobbleverse.<MC_ROUTER_DOMAIN>` (mc-router; e.g. `cobbleverse.192.168.1.10.nip.io`)
- **Version**: 1.21.1 (check modpack page for exact version)
- **Client**: Install Cobbleverse modpack from Modrinth Launcher

## Features

- 🎮 **Cobblemon** - Catch, train, and battle Pokemon in Minecraft
- 🌍 **Adventure Content** - Explore custom structures and biomes
- ⚡ **Performance Optimized** - Runs smoothly with Aikar's flags
- 🛠️ **Quality of Life** - Various improvements for better gameplay

## First Startup

The first startup will take longer as the server:

1. Downloads the modpack from Modrinth
2. Installs Fabric mod loader
3. Sets up all mods and dependencies
4. Generates the world

Expect 5-10 minutes for initial setup.

## Configuration

Configuration file: `config/modpacks/cobbleverse.env`

### Key Settings

```bash
# Modpack settings
TYPE=MODRINTH
MODRINTH_MODPACK=cobbleverse
MODRINTH_VERSION=3H4vNHWe # COBBLEVERSE 1.8.1
VERSION=1.21.1

# Server-side file filters (see "Modpack Quirks" below)
MODRINTH_FORCE_INCLUDE_FILES=athena,fusion
MODRINTH_EXCLUDE_FILES=c2me-fabric

# Performance
MEMORY=8G
USE_AIKAR_FLAGS=true

# Gameplay
MAX_PLAYERS=20
DIFFICULTY=normal
ALLOW_FLIGHT=true # For flying Pokemon
```

### Modpack Quirks

COBBLEVERSE 1.8.1 needs two server-side adjustments. They were verified again against the 1.8.1 manifest and stay until the pack fixes the metadata.

- `athena` and `fusion` are marked client-only, but CobbleFurnies and Rechiseled need them on the server. `MODRINTH_FORCE_INCLUDE_FILES` keeps them.
- `c2me` 0.4.0-alpha.0.30 declares Java 25 for its `natives-math` module. The pack targets Java 21, so `MODRINTH_EXCLUDE_FILES` drops it. The server runs without it.

### Customization

Edit `config/modpacks/cobbleverse.env` to customize:

- Player limit (`MAX_PLAYERS`)
- Difficulty (`DIFFICULTY`)
- PVP settings (`PVP`)
- View distance (`VIEW_DISTANCE`)
- Whitelist (`ENABLE_WHITELIST`, `WHITELIST`)

After changes, restart the server:

```bash
mcservers restart cobbleverse
```

## Client Setup

Players need to install the Cobbleverse modpack to connect:

1. **Install Modrinth App**: https://modrinth.com/app
2. **Search for "Cobbleverse"** in the app
3. **Install the modpack**
4. **Launch and connect** to the server route: `cobbleverse.<MC_ROUTER_DOMAIN>` (e.g. `cobbleverse.192.168.1.10.nip.io`)

⚠️ **Important**: Client and server must use the same modpack version.

## Server Management

```bash
# Start server
mcservers start cobbleverse

# Stop server
mcservers stop cobbleverse

# Restart server
mcservers restart cobbleverse

# View logs
docker logs -f mc-cobbleverse

# Check status
mcservers tui --dump table

# Create backup
mcservers tui  # select cobbleverse and press b to back up (or use the web panel)
```

## Performance Tips

### Recommended Specs

- **RAM**: 6-8GB for smooth operation
- **CPU**: 4+ cores recommended
- **Disk**: 10-15GB free space
- **Network**: 10+ Mbps upload

### Optimization

Already enabled in configuration:

- ✅ Aikar's JVM flags for better GC
- ✅ 8GB memory allocation
- ✅ Optimized view distance (10 chunks)
- ✅ Simulation distance (8 chunks)

For more players or better performance, increase memory:

```bash
# Edit config/modpacks/cobbleverse.env
MEMORY=8G
INIT_MEMORY=8G
MAX_MEMORY=8G
```

## Troubleshooting

### Server won't start

```bash
# Check logs
docker logs mc-cobbleverse

# Common issues:
# - Router port busy: change MC_ROUTER_PORT in .env
# - Insufficient memory
# - Network issues downloading modpack
```

### Modpack update fails to install Fabric

When the logs end with `SSLHandshakeException` for `meta.fabricmc.net` or `maven.fabricmc.net`, the
network intercepts the Fabric metadata hosts. Switch to a network without the filter, or point both
hosts at a current Cloudflare address, then start the server again. The update installs the pinned
release once the installer download works.

### High memory usage

```bash
# Increase memory in config
MEMORY=8G

# Or reduce players/view distance
MAX_PLAYERS=10
VIEW_DISTANCE=8
```

### Clients can't connect

1. Ensure client has Cobbleverse modpack installed
2. Verify the route `cobbleverse.<MC_ROUTER_DOMAIN>` resolves to this host (nip.io/DNS) and mc-router is running (`mcservers tui --dump table`)
3. Verify server is running: `docker ps | grep cobbleverse`
4. Check server logs for errors

### World corruption

```bash
# Restore from backup
mcservers serve  # restore cobbleverse from the web panel Backups tab
```

## Gameplay Notes

### Pokemon Mechanics

- Pokemon spawn naturally in the world
- Use Pokeballs to catch them
- Build PC storage for your collection
- Battle wild Pokemon and other players (if PVP enabled)

### Server Commands

Useful commands for server operators:

```
/pokegive <player> <pokemon> - Give a Pokemon to a player
/pokeheal <player> - Heal a player's Pokemon
/pokegiveegg <player> <pokemon> - Give Pokemon egg
```

## Modpack Updates

The server pins `MODRINTH_VERSION` in `config/modpacks/cobbleverse.env`. The Modrinth installer replaces only the files it lists in its manifest. It keeps `world/`, `server.properties`, `ops.json`, `whitelist.json`, and `usercache.json`.

1. Announce the maintenance window. All players must update their client to the same version.
2. Confirm the server is empty and stop it. Use `stop-server.sh`, not `restart-server.sh`: a Compose restart keeps the old environment.
3. Take a cold backup of `servers/cobbleverse/data`. Keep it until players confirm their Pokemon and items are intact.
4. Set the new `MODRINTH_VERSION` and set `MODRINTH_FORCE_SYNCHRONIZE=true`.
5. Start the server with `mcservers start cobbleverse`. The first start downloads the pack.
6. Wait for `Done (…)! For help, type "help"`.
7. Check `.install-modrinth.env`, the mod list, and the datapack list. Join the server and load a chunk with player builds.
8. Set `MODRINTH_FORCE_SYNCHRONIZE=false`.

```bash
mcservers stop cobbleverse
# take the backup here
mcservers start cobbleverse
docker logs -f mc-cobbleverse
```

### Rollback

Restore the full `servers/cobbleverse/data` directory from the backup, then set `MODRINTH_VERSION` back to the old version ID. A partial restore is not enough: the installer reads the manifest and upgrades again.

### Version 1.8.1

- 1.8.1 is a bug-fix release from 2026-11-27. It keeps Cobblemon 1.8.4, Fabric Loader 0.19.5, and Minecraft 1.21.1.
- Installed on 2026-12-02: `.install-modrinth.env` reports `MODPACK_VERSION="1.8.1"`, 93 mods load, athena and fusion stay on the server, and the server reaches `Done (0.899s)!`.
- The update reworks mount stats and fixes missing models, cries, scales, and hitboxes for many Pokemon.
- Species files now integrate Cobblemon's herd system, and raid lighting received a fix.
- Client and server must both move to 1.8.1. A 1.8.0 client cannot join a 1.8.1 server.

### Version 1.8.0

- 1.8.0 bundles Cobblemon 1.8.4 and Fabric Loader 0.19.5 on Minecraft 1.21.1.
- The pack removes Better Pokedex Scanner and Fight or Flight, plus several model resource packs. Pokemon or items from those addons may be missing.
- Cobblemon advancements reset once. This is expected.
- Datapacks move to v32, Loot v12, and RCT v21. The installer removes the old zips.
- Old TMCraft TMs convert when you place them in a crafting table.
- After the client update, open Resource Packs, hold `T` for three seconds, and click Done.

## Resources

- **Modpack Page**: https://modrinth.com/modpack/cobbleverse
- **Cobblemon Wiki**: https://wiki.cobblemon.com/
- **Docker Image Docs**: https://docker-minecraft-server.readthedocs.io/
- **Modrinth Configuration**: https://docker-minecraft-server.readthedocs.io/en/latest/types-and-platforms/mod-platforms/modrinth-modpacks/

## Backup Strategy

Automatic backups recommended for this modpack due to:

- Pokemon data is valuable to players
- World generation is unique
- Mod updates can cause issues

```bash
# Manual backup
mcservers tui  # select cobbleverse and press b to back up (or use the web panel)

# Setup automated daily backups (cron)
0 2 * * * mcservers tui  # back up cobbleverse via TUI or web panel
```

## Support

For issues specific to:

- **Modpack content**: Check Cobbleverse Modrinth page
- **Cobblemon mod**: Check Cobblemon Discord/Wiki
- **Server setup**: Check main docs/TROUBLESHOOTING.md
