# Architecture Overview

This document describes how the minecraft-servers system works internally: the template-based orchestration pattern, the environment layering, and the lifecycle of a server from CLI/script call to running container.

- [Core design principles](#core-design-principles)
- [System components](#system-components)
- [Adding a server: instantiation flow](#adding-a-server-instantiation-flow)
- [Health monitoring architecture](#health-monitoring-architecture)
- [Backup & recovery](#backup--recovery)
- [Security considerations](#security-considerations)
- [Scalability](#scalability)
- [Failure modes & recovery](#failure-modes--recovery)
- [Operational patterns](#operational-patterns)

## Core Design Principles

### 1. Template-Based Orchestration

**Problem**: Traditional Docker Compose multi-server setups require editing the compose
file for each new server, leading to configuration drift, duplicated service definitions,
and manual port management.

**Solution**: a **single service template** instantiated once per server. Each server runs
as its own Compose project (`-p mc-<name>`) created from the same `docker-compose.yml`,
parameterized entirely by environment variables:

```yaml
# docker-compose.yml — the only service definition in the whole system
services:
  minecraft-server:
    image: itzg/minecraft-server:${JAVA_VERSION:-latest}
    container_name: ${CONTAINER_NAME:-mc-server}
    env_file:
      - .env # 1) shared defaults
      - ${SERVER_CONFIG_FILE} # 2) per-server overrides (config/modpacks/<name>.env)
    labels:
      - "mc-router.host=${SERVER_NAME}.${MC_ROUTER_DOMAIN}" # player route
    # no ports: mc-router routes players, rcon-cli runs inside the container
    environment:
      SERVER_PORT: 25565 # inside the container it is always 25565; mc-router routes to it
    volumes:
      - ${SERVER_DATA_DIR:-./data}:/data
      - ${SERVER_MODS_DIR:-./mods}:/mods
      - ${SERVER_BACKUP_DIR:-./backups}:/backups
    networks:
      - minecraft-network # external, shared by all servers
    stdin_open: true
    tty: true
    healthcheck:
      test: mc-health
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 5m
```

The substitution variables (`CONTAINER_NAME`, `SERVER_CONFIG_FILE`, `SERVER_NAME`, `MC_ROUTER_DOMAIN`, `JAVA_VERSION`, `SERVER_*_DIR`, `DOCKER_MEM_LIMIT`) are computed by `mcservers` (`internal/standalone`) for each server before invoking `docker compose -p <project>-<name> up -d`.

**Benefits**:

- ✅ Zero compose file changes when adding servers
- ✅ Isolated per-server configuration and data
- ✅ Unique container names (`mc-<name>`) and Compose projects (`mc-<name>`) prevent collisions
- ✅ Per-server Java version via the image tag (`itzg/minecraft-server:java8|java11|java17|java21|java25|latest`)
- ✅ Unlimited horizontal scaling (bounded only by host resources)

### 2. Environment-Driven Configuration

Configuration is layered. Later sources override earlier ones:

```
.env.example → copied to .env (shared, git-ignored)
│   EULA, NETWORK_NAME, BASE_PORT, COMPOSE_PROJECT_NAME,
│   CF_API_KEY, ENABLE_RCON, RCON_PASSWORD, USE_AIKAR_FLAGS, ...
│
config/modpacks/<name>.env (per server, committed)
    TYPE, VERSION, MEMORY, SERVER_NAME,
    modpack source (CF_PAGE_URL / MODRINTH_MODPACK), gameplay tuning, ...
│
docker compose substitution (computed by mcservers, never edited)
    CONTAINER_NAME, SERVER_CONFIG_FILE, SERVER_NAME, MC_ROUTER_DOMAIN,
    JAVA_VERSION, SERVER_DATA_DIR, SERVER_MODS_DIR, SERVER_BACKUP_DIR, DOCKER_MEM_LIMIT
```

A server publishes no port. mc-router (docker-compose.router.yml) routes every
player by hostname to the container's internal port 25565. RCON listens on
25575 inside the container; run a command with `docker exec mc-<name> rcon-cli <command>`.

Note the split: variables consumed by **docker compose itself** (ports, image tag,
container name, volume paths) are exported into the environment by the scripts, while
variables consumed by **the container** (Minecraft settings) flow through the two
`env_file` entries.

### 3. Unified Go CLI, TUI & Management API

All lifecycle operations run through the single `mcservers` executable (`cmd/mcservers` + `internal/standalone`), which embeds the official catalog, manages Docker/Podman Compose stacks under OS kernel file locks, powers the interactive TUI (`mcservers tui`), and exposes the HTTP management API (`mcservers serve`) for the [Web Panel](WEB_PANEL.md):

| Concept         | Value                                                                                                                                                                                                                        |
| --------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Server name     | `^[a-z0-9-]+$`                                                                                                                                                                                                               |
| Config file     | `config/modpacks/<name>.env`                                                                                                                                                                                                 |
| Container name  | `mc-<name>`                                                                                                                                                                                                                  |
| Compose project | `mc-<name>`                                                                                                                                                                                                                  |
| Data dir        | `servers/<name>/data`                                                                                                                                                                                                        |
| Mods dir        | `servers/<name>/mods`                                                                                                                                                                                                        |
| Backups dir     | `backups/<name>`                                                                                                                                                                                                             |
| Player route    | `<name>.<MC_ROUTER_DOMAIN>` via mc-router                                                                                                                                                                                    |
| RCON            | `docker exec mc-<name> rcon-cli <command>` (port 25575 inside the container)                                                                                                                                                 |
| Exposed ports   | **only** `MC_ROUTER_PORT` (router) reaches the network — the router API binds to `127.0.0.1` and RCON stays inside each container; servers have no game port and need no `expose:` to be reachable through the shared bridge |

**Exit code contract** (consistent across scripts):

- `0`: Success
- `1`: General error
- `2`: Invalid arguments
- `3`: Resource not found
- `4`: Validation failure (e.g. port conflict, already running)

## System Components

### Directory Structure

```
minecraft-servers/
├── cmd/mcservers/              # Unified Go CLI, TUI launcher, and management API server
├── internal/
│   ├── catalog/                # Embedded official profiles + catalog sync/verification
│   ├── standalone/             # Docker/Podman Compose orchestration, kernel locks, backups, autostart
│   ├── panelapi/               # HTTP + SSE management API for the Web Panel
│   └── tuiadapter/             # Bridge between standalone workspace and Bubble Tea TUI
├── apps/
│   ├── tui/                    # Interactive Bubble Tea terminal UI
│   ├── web/                    # Web Panel (Overview + Admin UI)
│   ├── site/                   # Presentation site, modpack catalog, and .env builder
│   └── docs/                   # Starlight documentation portal
├── charts/                     # Helm charts for Kubernetes (mc-router, web-panel, minecraft-server)
├── config/
│   ├── modpacks/               # Official pre-configured .env profiles
│   └── templates/              # Configuration templates
├── docker-compose.yml          # Server container template
├── docker-compose.router.yml   # mc-router template
├── docker-compose.panel.yml    # Self-hosted Web Panel template
└── docs/                       # Documentation (see docs/README.md)
```

### Data Flow

```
mcservers start <name>  (or TUI / Web Panel Admin UI)
        │  acquire kernel lock, validate config, ensure Docker/Podman + mc-router
        ▼
internal/standalone::Workspace.Start
        │  compute CONTAINER_NAME, SERVER_NAME, MC_ROUTER_DOMAIN, JAVA_VERSION,
        │  DOCKER_MEM_LIMIT, SERVER_*_DIR, SERVER_CONFIG_FILE
        ▼
docker compose -p <project>-<name> up -d
        │  defaults.env + profile.env  →  container environment
        ▼
itzg/minecraft-server container (restart: unless-stopped)
        │  downloads server jar + modpack (first start), applies env to server.properties
        ▼
Persistent data in servers/<name>/data  (bind-mounted /data)
```

### Component Layers

1. **User Interface Layer**: bash scripts with colored output and consistent exit codes
2. **Validation Layer**: pre-flight checks (name format, config existence, Docker daemon, port conflicts)
3. **Orchestration Layer**: per-server Docker Compose projects from one template
4. **Runtime Layer**: `itzg/minecraft-server` containers with `mc-health` checks
5. **Persistence Layer**: bind-mounted host directories with backup integration

## Adding a Server: Instantiation Flow

`add-modpack.sh` generates a ready-to-start configuration:

1. **Name validation**: `^[a-z0-9-]+$`, uniqueness check
2. **Template copy**: built-in templates (see [Adding Modpacks](ADDING_MODPACKS.md)) or minimal Paper config
3. **Variable injection**: `SERVER_NAME`, router settings (`MC_ROUTER_DOMAIN`, ...)
4. **Directory creation**: `servers/<name>/{data,mods}`, `backups/<name>`

Modpack types map to `itzg/minecraft-server` server types:

| Type                     | Source          | Extra variables needed              |
| ------------------------ | --------------- | ----------------------------------- |
| `AUTO_CURSEFORGE`        | CurseForge      | `CF_PAGE_URL`, `CF_API_KEY`         |
| `MODRINTH`               | Modrinth        | `MODRINTH_MODPACK`, exact `VERSION` |
| `PAPER`/`FORGE`/`FABRIC` | Direct download | `VERSION`                           |

## Health Monitoring Architecture

### Multi-Layer Checks

```
Layer 1: Container status        (Docker)
Layer 2: Docker health           (mc-health inside container)
Layer 3: Router entry point      (mc-router reachable)
Layer 4: Log analysis            (recent errors/crashes)
Layer 5: Disk space              (usage warnings)
```

`health-check.sh` aggregates these into `healthy` / `warning` / `unhealthy` statuses and
can emit JSON (`--json`) for external monitoring. `auto-restart.sh --daemon` polls that
output on an interval and restarts unhealthy servers. Details: [Monitoring](MONITORING.md).

## Backup & Recovery

Backups are **atomic with downtime**: the script stops the server, tars the world data,
writes a SHA256 checksum, restarts the server, and prunes old archives (rolling window of
3). Restore verifies the checksum before replacing data. Details:
[Backup & Restore](BACKUP_RESTORE.md).

## Security Considerations

- **Network**: dedicated external bridge `minecraft-network`; no per-server published ports — servers reach each other over the bridge, and the only network-facing port is the router's
- **Volumes**: per-server isolated data directories (no shared writable state)
- **Secrets**: `RCON_PASSWORD` and `CF_API_KEY` live only in `.env` (git-ignored)
- **Integrity**: SHA256 checksums on every backup
- **Online mode**: `ONLINE_MODE` is a personal setting: set it in `defaults.env` (default `true`),
  or uncomment it in one server's profile

## Scalability

- **Ports**: one public game port shared by every server (mc-router,
  `MC_ROUTER_PORT`, default 25565); servers publish no port, so the port
  count sets no server limit
- **Host resources**: the real limit — sum of `MEMORY` values, CPU, and disk I/O
- **Isolation**: one Compose project per server means any server can be
  started/stopped/rebuilt without touching the others

## Failure Modes & Recovery

| Failure             | Detection                          | Recovery                                   |
| ------------------- | ---------------------------------- | ------------------------------------------ |
| Single server crash | `health-check.sh`, `mc-health`     | `auto-restart.sh` daemon or manual restart |
| Bad config          | `validate-config.sh`               | Fix `<name>.env`, restart                  |
| Data corruption     | Server won't start / checksum fail | `restore.sh` from last good backup         |
| Docker daemon down  | All scripts fail fast (`exit 1`)   | Restart Docker; `start-all.sh`             |
| Port conflict       | Router start check                 | Free `MC_ROUTER_PORT` or change it         |

## Operational Patterns

### Deployment Workflow

```
1. Check environment       mcservers doctor
2. Initialize workspace    mcservers init --accept-eula
3. Start an official pack  mcservers start <name>
4. Follow logs & health    mcservers logs <name>  /  mcservers tui --dump table
5. Manage from browser     mcservers serve --daemon --tunnel cloudflare  (or mcservers panel start)
6. Backups & restore       Web Panel Admin UI (Backups tab) or TUI (`b`)
```

### Maintenance Workflow

- **Daily** (automated): health checks, backups, log rotation
- **Weekly**: backup integrity verification, config validation, disk usage review
- **Monthly**: restore drill (test a backup), Docker/modpack updates
