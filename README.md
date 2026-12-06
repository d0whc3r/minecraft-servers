# Minecraft Multi-Server System

Run multiple Minecraft Java servers — each with its own modpack — on a single machine with Docker, Podman, or Kubernetes. Install the standalone `mcservers` CLI, pick from 49 pre-configured official profiles (or create your own), and manage everything from the CLI, terminal dashboard, or web panel.

- **[Documentation Portal](https://d0whc3r.github.io/minecraft-servers/docs/)** — searchable guides, CLI reference, and per-modpack docs
- **[Server Catalog](https://d0whc3r.github.io/minecraft-servers/)** — browse all 49 official modpacks and requirements
- **[Web Panel](https://d0whc3r.github.io/minecraft-servers/panel/)** — manage servers, live logs, and RCON from the browser
- **[`.env` Builder](https://d0whc3r.github.io/minecraft-servers/builder/)** — generate custom server profiles visually

- [Quick start](#quick-start)
- [Requirements](#requirements)
- [Key features](#key-features)
- [Documentation](#documentation)
- [Contributing & license](#contributing--license)

## Quick Start

### 1. Install `mcservers`

On **Linux or macOS**, install the latest verified binary to `~/.local/bin` (with shell autocomplete):

```sh
curl -fsSL https://github.com/d0whc3r/minecraft-servers/releases/latest/download/install-mcservers.sh | sh
```

On **Windows** (or for manual installation), download the executable and `SHA256SUMS` from the [latest GitHub Release](https://github.com/d0whc3r/minecraft-servers/releases/latest) and follow [Download the executable](https://d0whc3r.github.io/minecraft-servers/docs/standalone/#download-the-executable).

Verify the CLI and your container runtime:

```sh
mcservers version
mcservers doctor
```

### 2. Initialize and start a server

Read the [Minecraft EULA](https://aka.ms/MinecraftEULA) before passing `--accept-eula`. Everything is stored in `~/minecraft-servers` by default (override with `--dir PATH`):

```sh
mcservers init --accept-eula
mcservers create vanilla official:vanilla
mcservers start vanilla
mcservers logs vanilla
```

### 3. Connect and manage

Wait for `Done` in the logs, then connect from Minecraft Java Edition using the address printed by `mcservers start` (default `127.0.0.1:25565`).

- Open the interactive terminal dashboard: `mcservers tui`
- Connect the hosted web panel: `mcservers serve` (or self-host with `mcservers panel start`)
- Browse or sync official profiles: `mcservers catalog list` / `mcservers catalog sync`
- Create a custom profile: `mcservers profile init`

## Requirements

- **Container runtime**: Docker Engine 28+ with Compose v2 (Linux), Docker Desktop / OrbStack / Colima (macOS/Windows), or Podman with `podman compose`
- **Resources**: RAM matching the servers you run simultaneously ([memory table](https://d0whc3r.github.io/minecraft-servers/docs/modpacks/#catalog)) and 50GB+ disk recommended for worlds and backups
- **CurseForge API key**: only required for CurseForge modpacks (free at [console.curseforge.com](https://console.curseforge.com/)); set `CF_API_KEY` in `~/minecraft-servers/defaults.env`

## Key Features

- **49 ready-to-run profiles**: Vanilla, Paper, Cobblemon, All the Mods, GregTech, RLCraft, and more — plus custom `.env` profiles
- **Single-port routing**: [mc-router](https://d0whc3r.github.io/minecraft-servers/docs/router/) routes multiple servers by hostname on one port (works with [nip.io](https://nip.io) without DNS setup)
- **CLI, TUI, and Web Panel**: unified Go binary (`mcservers`), built-in [TUI](https://d0whc3r.github.io/minecraft-servers/docs/tui/), and browser [Web Panel](https://d0whc3r.github.io/minecraft-servers/docs/web-panel/) with live logs and RCON
- **Docker, Podman, and Kubernetes**: run locally or deploy on Kubernetes with [Helm charts](https://d0whc3r.github.io/minecraft-servers/docs/kubernetes/)

## Documentation

Read the full searchable documentation on the **[Documentation Portal](https://d0whc3r.github.io/minecraft-servers/docs/)**:

- **Getting started**: [Standalone CLI](https://d0whc3r.github.io/minecraft-servers/docs/standalone/), [Quick Start](https://d0whc3r.github.io/minecraft-servers/docs/quickstart/), [Modpack Catalog](https://d0whc3r.github.io/minecraft-servers/docs/modpacks/), [Custom Profiles](https://d0whc3r.github.io/minecraft-servers/docs/custom-profiles/)
- **Interfaces & routing**: [Terminal UI](https://d0whc3r.github.io/minecraft-servers/docs/tui/), [Web Panel](https://d0whc3r.github.io/minecraft-servers/docs/web-panel/), [mc-router](https://d0whc3r.github.io/minecraft-servers/docs/router/), [Kubernetes](https://d0whc3r.github.io/minecraft-servers/docs/kubernetes/)
- **Operations & reference**: [Environment Variables](https://d0whc3r.github.io/minecraft-servers/docs/environment-variables/), [Backup & Restore](https://d0whc3r.github.io/minecraft-servers/docs/backup-restore/), [Monitoring](https://d0whc3r.github.io/minecraft-servers/docs/monitoring/), [Troubleshooting](https://d0whc3r.github.io/minecraft-servers/docs/troubleshooting/)

## Contributing & License

Contributions are welcome — see [CONTRIBUTING.md](CONTRIBUTING.md) and [Adding a Server Environment](https://d0whc3r.github.io/minecraft-servers/docs/adding-server-env/). Report bugs in [Issues](https://github.com/d0whc3r/minecraft-servers/issues), ask questions in [Discussions](https://github.com/d0whc3r/minecraft-servers/discussions), and review [SECURITY.md](SECURITY.md) for security disclosures.

Powered by [itzg/minecraft-server](https://github.com/itzg/docker-minecraft-server). Licensed under [MIT](LICENSE).
