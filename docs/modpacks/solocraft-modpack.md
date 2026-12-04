# SoloCraft Modpack Server

**Modrinth**: https://modrinth.com/modpack/solocraft-modpack  
**Type**: Survival-focused modpack for solo or small groups  
**Tags**: solo, survival, lightweight  
**Minecraft Version**: Auto-detected from modpack  
**Memory**: 3GB recommended

## Overview

SoloCraft is a carefully curated survival modpack designed specifically for solo players or small groups. It enhances the vanilla experience with quality-of-life improvements and balanced gameplay additions.

## Quick Start

```bash
# Start the server
mcservers start solocraft-modpack

# Monitor startup (first time will take 5-10 minutes)
docker logs -f mc-solocraft-modpack

# Wait for: "Done! For help, type 'help'"
```

## Server Details

| Setting         | Value                                  |
| --------------- | -------------------------------------- |
| **Route**       | `solocraft-modpack.<MC_ROUTER_DOMAIN>` |
| **Memory**      | 3GB                                    |
| **Type**        | Modrinth                               |
| **Max Players** | 10 (optimized for small groups)        |
| **Difficulty**  | Normal                                 |
| **Mode**        | Survival                               |
| **PVP**         | Disabled (friendly gameplay)           |

## Connection

- **Address**: `solocraft-modpack.<MC_ROUTER_DOMAIN>` (mc-router; e.g. `solocraft-modpack.192.168.1.10.nip.io`)
- **Version**: Check modpack page for exact version
- **Client**: Install SoloCraft modpack from Modrinth Launcher

## Features

- 🎮 **Solo-Optimized** - Balanced for single-player or small groups
- 🛠️ **Quality of Life** - UI improvements and helpful mods
- ⚡ **Performance Focus** - Lightweight and efficient
- 🏡 **Survival Enhanced** - Improved vanilla survival experience
- 🔧 **Balanced Additions** - No overpowered content

## First Startup

The first startup will take longer as the server:

1. Downloads the modpack from Modrinth
2. Installs the mod loader
3. Sets up all mods and dependencies
4. Generates the world

Expect 5-10 minutes for initial setup.

## Configuration

Configuration file: `config/modpacks/solocraft-modpack.env`

### Key Settings

```bash
# Modpack settings
TYPE=MODRINTH
MODRINTH_MODPACK=solocraft-modpack
VERSION=1.20.1

# Performance
MEMORY=3G
USE_AIKAR_FLAGS=true

# Gameplay
MAX_PLAYERS=10
DIFFICULTY=normal
PVP=false # Friendly co-op gameplay
```

### Customization

Edit `config/modpacks/solocraft-modpack.env` to customize:

- Player limit (`MAX_PLAYERS`)
- Difficulty (`DIFFICULTY`)
- View distance (`VIEW_DISTANCE`)
- Whitelist (`ENABLE_WHITELIST`, `WHITELIST`)
- Enable autopause for solo play

After changes, restart the server:

```bash
mcservers restart solocraft-modpack
```

### Autopause (Recommended for Solo Play)

Since this modpack is designed for solo/small groups, consider enabling autopause to save resources:

```bash
# Edit config/modpacks/solocraft-modpack.env
ENABLE_AUTOPAUSE=true
AUTOPAUSE_TIMEOUT_EST=300 # Pause after 5min of no players
AUTOPAUSE_TIMEOUT_INIT=300
```

This pauses the server when no one is online, saving CPU/RAM.

## Client Setup

Players need to install the SoloCraft modpack to connect:

1. **Install Modrinth App**: https://modrinth.com/app
2. **Search for "SoloCraft"** in the app
3. **Install the modpack**
4. **Launch and connect** to the server route: `solocraft-modpack.<MC_ROUTER_DOMAIN>` (e.g. `solocraft-modpack.192.168.1.10.nip.io`)

⚠️ **Important**: Client and server must use the same modpack version.

## Server Management

```bash
# Start server
mcservers start solocraft-modpack

# Stop server
mcservers stop solocraft-modpack

# Restart server
mcservers restart solocraft-modpack

# View logs
docker logs -f mc-solocraft-modpack

# Check status
mcservers tui --dump table

# Create backup
mcservers tui  # select solocraft-modpack and press b to back up (or use the web panel)
```

## Performance Tips

### Recommended Specs

- **RAM**: 3-4GB for smooth operation
- **CPU**: 2-4 cores sufficient
- **Disk**: 6-8GB free space
- **Network**: 5+ Mbps upload

### Optimization

Already enabled in configuration:

- ✅ Aikar's JVM flags for better GC
- ✅ 3GB memory allocation (lightweight)
- ✅ Optimized view distance (10 chunks)
- ✅ PVP disabled for cooperative play

For more players or better performance:

```bash
# Edit config/modpacks/solocraft-modpack.env
MEMORY=4G
INIT_MEMORY=4G
MAX_MEMORY=4G
```

## Troubleshooting

### Server won't start

```bash
# Check logs
docker logs mc-solocraft-modpack

# Common issues:
# - Router port busy: change MC_ROUTER_PORT in .env
# - Insufficient memory
# - Network issues downloading modpack
```

### Low memory warnings

```bash
# Increase memory in config
MEMORY=4G

# SoloCraft is lightweight, 3GB should be sufficient
```

### Clients can't connect

1. Ensure client has SoloCraft modpack installed
2. Verify the route `solocraft-modpack.<MC_ROUTER_DOMAIN>` resolves to this host (nip.io/DNS) and mc-router is running (`mcservers tui --dump table`)
3. Verify server is running: `docker ps | grep solocraft`
4. Check server logs for errors

### World corruption

```bash
# Restore from backup
mcservers serve  # restore solocraft-modpack from the web panel Backups tab
```

## Gameplay Tips

### Solo Play

- Modpack is balanced for solo survival
- No need for multiple players
- Autopause recommended to save resources

### Small Group Play

- Perfect for 2-5 friends
- PVP disabled by default for cooperation
- Consider enabling whitelist for private group

### Whitelist Setup

```bash
# Edit config/modpacks/solocraft-modpack.env
ENABLE_WHITELIST=true
WHITELIST=player1,player2,player3

# Restart server
mcservers restart solocraft-modpack
```

## Modpack Updates

To update the modpack to the latest version:

```bash
# Stop server
mcservers stop solocraft-modpack

# Update happens automatically on next start
# Or force update:
# Edit config/modpacks/solocraft-modpack.env
MODRINTH_FORCE_SYNCHRONIZE=true

# Start server
mcservers start solocraft-modpack

# Remove force flag after update
```

## Resources

- **Modpack Page**: https://modrinth.com/modpack/solocraft-modpack
- **Docker Image Docs**: https://docker-minecraft-server.readthedocs.io/
- **Modrinth Configuration**: https://docker-minecraft-server.readthedocs.io/en/latest/types-and-platforms/mod-platforms/modrinth-modpacks/

## Backup Strategy

```bash
# Manual backup
mcservers tui  # select solocraft-modpack and press b to back up (or use the web panel)

# Setup automated daily backups (cron)
0 2 * * * mcservers tui  # back up solocraft-modpack via TUI or web panel
```

## Support

For issues specific to:

- **Modpack content**: Check SoloCraft Modrinth page
- **Server setup**: Check main docs/TROUBLESHOOTING.md
