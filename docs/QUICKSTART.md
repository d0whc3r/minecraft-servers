# Quick Start Guide

> **Note:** The legacy standalone Bash scripts and package-manager TUI wrappers are deprecated and have been replaced by the unified `mcservers` Go CLI.

Get your first Minecraft server running in minutes on Linux, macOS, or Windows with `mcservers`.

## 1. Install `mcservers`

On **Linux or macOS** (downloads, verifies SHA-256, installs to `~/.local/bin`, and enables shell autocomplete automatically):

```sh
curl -fsSL https://github.com/d0whc3r/minecraft-servers/releases/latest/download/install-mcservers.sh | sh
```

On **Windows**, download `mcservers-windows-amd64.exe` (or `arm64.exe`) from the [latest GitHub Release](https://github.com/d0whc3r/minecraft-servers/releases/latest), rename it to `mcservers.exe`, and add it to your `PATH` ([step-by-step guide](STANDALONE.md#download-the-executable)).

Verify Docker/Podman and the CLI:

```sh
mcservers version
mcservers doctor
```

## 2. Initialize, create, and start your first server

Read the [Minecraft EULA](https://aka.ms/MinecraftEULA) before passing `--accept-eula`:

```sh
mcservers init --accept-eula
mcservers catalog list
mcservers create vanilla official:vanilla
mcservers start vanilla
mcservers logs vanilla
```

Connect from Minecraft Java Edition using the address printed by `mcservers start` (by default `127.0.0.1:25565`).

## 3. Daily commands

```sh
mcservers start <name>                 # start a server
mcservers stop <name>                  # stop a server
mcservers restart <name>               # restart a server
mcservers status <name>                # show Compose status
mcservers logs <name>                  # follow server logs
mcservers tui                          # interactive terminal UI
mcservers tui --dump table             # status table for scripts/CI
mcservers serve                        # management API for the hosted web panel
mcservers panel start                  # self-hosted web panel container
mcservers profile init                 # create a custom local .env profile
mcservers catalog sync                 # sync latest official catalog
mcservers upgrade                      # self-upgrade with SHA-256 verification
mcservers uninstall                    # remove binary and autocomplete (keeps worlds)
```

For full documentation — including Cloudflare Tunnel, custom profiles, CurseForge API keys, multi-server routing, and Kubernetes — see [docs/STANDALONE.md](STANDALONE.md) and [docs/KUBERNETES.md](KUBERNETES.md).
