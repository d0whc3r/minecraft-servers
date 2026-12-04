# Minecraft Multi-Server System

Run multiple Minecraft Java servers — each with a different modpack — on a single machine with Docker. Install the standalone `mcservers` CLI with `curl` on Linux or macOS, or download the executable directly on Windows, then start any server from the built-in official catalog.

[Browse the Minecraft server catalog](https://d0whc3r.github.io/minecraft-servers/).

- [Quick start](#quick-start)
- [Managing your servers](#managing-your-servers)
- [Requirements](#requirements)
- [Features](#features)
- [Connecting players](#connecting-players)
- [Modpacks](#modpacks)
- [Where is my data?](#where-is-my-data)
- [Documentation](#documentation)
- [Contributing](#contributing)
- [Support](#support)
- [Acknowledgments](#acknowledgments)
- [License](#license)

## Quick Start

You need Docker Engine 28+ with Docker Compose v2 on Linux, or Docker Desktop with Engine 28+ in Linux container mode on macOS and Windows.

### 1. Install `mcservers`

On **Linux or macOS**, install from the [latest stable GitHub Release](https://github.com/d0whc3r/minecraft-servers/releases/latest) with `curl`. The installer selects the binary for your platform, verifies its SHA-256 checksum against `SHA256SUMS`, and installs it to `~/.local/bin`:

```sh
curl -fsSL https://github.com/d0whc3r/minecraft-servers/releases/latest/download/install-mcservers.sh | sh
```

Add `~/.local/bin` to your `PATH` to run `mcservers` from any directory (or invoke `~/.local/bin/mcservers` directly), then verify the installation and Docker setup:

```sh
mcservers version
mcservers doctor
```

On **Windows** (or for manual installation on Linux/macOS), download `mcservers-windows-amd64.exe` (or `mcservers-windows-arm64.exe`) and `SHA256SUMS` from the [latest GitHub Release](https://github.com/d0whc3r/minecraft-servers/releases/latest), verify the checksum, rename the file to `mcservers.exe`, and add its directory to your `PATH`. Full step-by-step instructions are in [Download the executable](docs/STANDALONE.md#download-the-executable).

### 2. Initialize, create, and start a server

Read the [Minecraft EULA](https://aka.ms/MinecraftEULA) before passing `--accept-eula`. Commands use the default workspace `~/minecraft-servers` (pass `--dir PATH` before the subcommand to use another directory):

```sh
mcservers init --accept-eula
mcservers catalog list
mcservers create vanilla official:vanilla
mcservers start vanilla
mcservers logs vanilla
```

### 3. Connect from Minecraft Java Edition

Wait for `Done` in the logs (press Ctrl+C to exit the log viewer), then connect using the address printed by `mcservers start`. By default, the first server is reachable from the Docker host at `127.0.0.1:25565`.

For custom profiles, CurseForge API keys, and LAN or multi-server routing, see the full [Standalone CLI guide](docs/STANDALONE.md).

## Managing Your Servers

Manage your workspace with `mcservers`:

```sh
mcservers catalog list                 # list official and local profiles
mcservers catalog sync                 # download and verify the latest official catalog
mcservers profile init                 # create a custom local .env profile (interactive or flags)
mcservers profile validate <file|id>   # validate a custom .env profile
mcservers profile show <profile>       # inspect an official or local .env profile
mcservers create <name> official:<id>  # create a server from an official profile
mcservers start <name>                 # start a server and show its connection address
mcservers stop <name>                  # stop a server
mcservers restart <name>               # restart a server
mcservers status <name>                # show Compose state
mcservers logs <name>                  # follow server logs
mcservers tui                          # open the built-in interactive terminal UI
mcservers serve                        # start the management API for the hosted web panel
mcservers panel start                  # deploy the self-hosted web panel container in Docker
mcservers completion install           # install and verify shell autocomplete (zsh, bash, fish)
mcservers upgrade                      # download, SHA-256 verify, and install the latest CLI
mcservers uninstall                    # remove the mcservers binary and shell autocomplete
```

Connect the hosted [web panel](https://d0whc3r.github.io/minecraft-servers/panel/) to `mcservers serve` (`http://127.0.0.1:8080`, SSH tunnel, Tailscale Serve, or built-in Cloudflare Tunnel via `--tunnel cloudflare` / `--tunnel-token`), toggle official servers from the **Official catalog** modal in Admin so they appear in Admin and Overview, or deploy the self-hosted panel container (`ghcr.io/d0whc3r/minecraft-servers/panel:latest`) with `mcservers panel start` ([docs/STANDALONE.md](docs/STANDALONE.md#terminal-ui-and-web-panel)). For Helm-based deployments, see [docs/KUBERNETES.md](docs/KUBERNETES.md).

## Requirements

- **Docker**: Docker Engine 28+ with Docker Compose v2 on Linux, or Docker Desktop with Engine 28+ in Linux container mode on macOS and Windows ([install guide](https://docs.docker.com/compose/install/))
- **RAM**: add up the memory of the servers you want running simultaneously ([per-modpack memory table](docs/MODPACKS.md#catalog))
- **Disk**: 50GB+ recommended (worlds + backups)
- **CurseForge API key**: only needed for CurseForge modpacks (free at [console.curseforge.com](https://console.curseforge.com/)); add `CF_API_KEY` to `.mcservers/shared.env` in your workspace

## Features

- 🚀 **Multi-server**: 49 pre-configured server profiles included in the `mcservers` catalog (add as many custom profiles as you want)
- 📦 **Single executable**: install `mcservers` with one `curl | sh` command on Linux/macOS or download the binary on Windows — includes the official catalog and Docker Compose templates
- 🌐 **One entry point**: [mc-router](docs/ROUTER.md) fronts every server and routes by hostname — a single port for all of them, no per-server ports
- 🖥️ **Unified management**: single Go CLI (`mcservers`) with built-in [terminal dashboard](docs/TUI.md) (`mcservers tui`), dynamic shell autocomplete (`bash`, `zsh`, `fish`, `powershell`), and [web panel](apps/web/README.md) with live logs, RCON console, and official catalog picker
- ☸️ **Kubernetes**: the same stack as Helm charts — the [web panel](docs/KUBERNETES.md) starts/stops servers as `mc-<server>` releases, mc-router discovers them in-cluster
- 💾 **Backups & monitoring**: atomic backups with SHA256 verification, Docker health checks, and auto-restart scripts in the repository stack
- 🎮 **CurseForge & Modrinth**: modpacks auto-download on first start (CurseForge needs an API key)

## Connecting Players

The first server started with `mcservers` is reachable from the Docker host at `127.0.0.1:25565`. Additional servers share **mc-router** on one port (default `25565`) and route by hostname (`<name>.<routeDomain>`). Configure `routeDomain`, `bindAddress`, and `port` in `.mcservers/workspace.json` (see [docs/STANDALONE.md](docs/STANDALONE.md#manage-servers-and-updates)).

No domain of your own? Use **[nip.io](https://nip.io)** (for example `192.168.1.10.nip.io`) so players can connect to `vanilla.192.168.1.10.nip.io` with zero DNS setup. Details: [docs/ROUTER.md](docs/ROUTER.md).

## Modpacks

The catalog covers everything from Vanilla, Paper, and Cobblemon to All the Mods and GregTech. Check the pack's notes, then create and start it with `mcservers create <name> official:<id>` and `mcservers start <name>`.

The full catalog with versions and memory per server is in [docs/MODPACKS.md](docs/MODPACKS.md). Per-modpack guides live in [docs/modpacks/](docs/modpacks/), and you can create your own custom `.env` profile with `mcservers profile init`, the [interactive `.env` builder](https://d0whc3r.github.io/minecraft-servers/builder/), or the [Custom Profiles guide](docs/CUSTOM_PROFILES.md) (to contribute an official profile to this repository, see [docs/ADDING_SERVER_ENV.md](docs/ADDING_SERVER_ENV.md)).

## Where Is My Data?

By default, `mcservers` stores everything in `~/minecraft-servers` (override with `--dir PATH`):

```
~/minecraft-servers/
  servers/<name>/data/    worlds, server.properties, logs
  servers/<name>/mods/    extra mods you add manually
  profiles/               custom local .env profiles (local:<id>)
  .mcservers/             workspace.json and shared.env (CF_API_KEY)
```

## Documentation

| Doc                                                    | Contents                                                                    |
| ------------------------------------------------------ | --------------------------------------------------------------------------- |
| [Standalone CLI](docs/STANDALONE.md)                   | Install, autocomplete, upgrade, uninstall, and manage Docker/Podman servers |
| [Custom Profiles](docs/CUSTOM_PROFILES.md)             | Create your own `.env` config via CLI, web, or manually                     |
| [Quick Start](docs/QUICKSTART.md)                      | Quick start guide with `mcservers`                                          |
| [Modpack Catalog](docs/MODPACKS.md)                    | Server versions and memory                                                  |
| [Web Panel](apps/web/README.md)                        | Browser dashboard + admin panel (Astro/React)                               |
| [Terminal UI](docs/TUI.md)                             | Built-in keyboard-driven dashboard (`mcservers tui`)                        |
| [Router](docs/ROUTER.md)                               | The single entry point: domains, nip.io, API                                |
| [Kubernetes](docs/KUBERNETES.md)                       | Helm charts: the panel starts servers as releases                           |
| [Architecture](docs/ARCHITECTURE.md)                   | How the template system works internally                                    |
| [Environment Variables](docs/ENVIRONMENT_VARIABLES.md) | Full configuration reference per server                                     |
| [Adding Modpacks](docs/ADDING_MODPACKS.md)             | Add custom CurseForge/Modrinth/Forge servers                                |
| [Backup & Restore](docs/BACKUP_RESTORE.md)             | Backup strategy, restore, disaster recovery                                 |
| [Monitoring](docs/MONITORING.md)                       | Health checks and the auto-restart daemon                                   |
| [Troubleshooting](docs/TROUBLESHOOTING.md)             | Common problems and fixes                                                   |
| [CI/CD](docs/CI_CD.md)                                 | GitHub Actions workflows and testing                                        |
| [Modpack Guides](docs/modpacks/)                       | One page per modpack with tuning tips                                       |

## Contributing

Contributions welcome — new modpacks, script improvements, docs, tests. See [CONTRIBUTING.md](CONTRIBUTING.md) (development setup, Makefile targets, testing). CI details in [docs/CI_CD.md](docs/CI_CD.md).

## Support

- 🐛 [Issues](https://github.com/d0whc3r/minecraft-servers/issues)
- 💬 [Discussions](https://github.com/d0whc3r/minecraft-servers/discussions)
- 🔒 [Security Policy](SECURITY.md)

## Acknowledgments

- [itzg/minecraft-server](https://github.com/itzg/docker-minecraft-server) — the Docker image that powers every server
- The Minecraft modding community, and the CurseForge & Modrinth platforms

## License

[MIT](LICENSE)
