# Web Panel & Admin UI

Manage your Minecraft servers from any browser using the public Overview and authenticated Admin UI. Connect the hosted GitHub Pages panel to your local machine via `mcservers serve --daemon`, or deploy a self-hosted panel container with `mcservers panel start`.

- [Modes](#modes)
- [Hosted panel with mcservers serve](#hosted-panel-with-mcservers-serve)
- [Self-hosted panel in Docker](#self-hosted-panel-in-docker)
- [Overview vs Admin UI](#overview-vs-admin-ui)
- [Kubernetes deployment](#kubernetes-deployment)

## Modes

The Web Panel supports three deployment modes using the same interface:

| Mode                                 | Best for                                        | How to start                                   |
| ------------------------------------ | ----------------------------------------------- | ---------------------------------------------- |
| **Hosted panel + `mcservers serve`** | Local desktop/server with zero extra containers | `mcservers serve --daemon --tunnel cloudflare` |
| **Self-hosted Docker panel**         | LAN or homelab hosting on a fixed port          | `mcservers panel start`                        |
| **Kubernetes (Helm)**                | Cluster deployments                             | See [Kubernetes](KUBERNETES.md)                |

## Hosted Panel with `mcservers serve`

Open the hosted panel at [https://d0whc3r.github.io/minecraft-servers/panel/](https://d0whc3r.github.io/minecraft-servers/panel/) and connect it to your workspace's management API.

```bash
# Local / LAN access
mcservers serve --daemon

# HTTPS remote access via Cloudflare Quick Tunnel (no open firewall ports)
mcservers serve --daemon --tunnel cloudflare

# Check URL, tunnel address, and Bearer token
mcservers serve status

# Stop the background API and disable reboot autostart
mcservers serve stop
```

You can also start, configure tunnels (Cloudflare Quick, Cloudflare Named, Tailscale), and stop the management API directly inside the TUI (`mcservers` → `w` Workspace tools).

When started with `--daemon`, `mcservers serve` registers a per-user OS autostart service (`launchd` on macOS, `systemd --user` on Linux, or logon task on Windows) so the management API and its tunnel come back automatically after a PC reboot until you run `mcservers serve stop`.

## Self-Hosted Panel in Docker

Run the self-hosted web panel container on the same Docker network as your Minecraft servers and `mc-router`:

```bash
mcservers panel start
mcservers panel status
mcservers panel logs    # check the generated admin password on first boot
mcservers panel restart
mcservers panel stop
```

By default the panel listens on port `3777` (override with `--port`, `--bind`, `--user`, `--password`). The container uses `restart: unless-stopped`, so it survives host reboots automatically.

## Overview vs Admin UI

- **Public Overview (`/panel/`)**: Read-only status dashboard showing running servers, player counts, connect addresses, genres/tags, Minecraft versions, and RAM allocations. Public access can be toggled off when you want login-only access.
- **Admin UI (`/panel/admin/`)**: Authenticated control center for day-to-day operations:
  - **Servers**: Start, stop, restart, create servers from the 49 official profiles or custom `.env` configs, edit server settings, and delete stopped servers.
  - **Live Logs & RCON**: Stream container logs in real time and execute RCON commands from the browser.
  - **Backups**: Create world backups, download archives, restore previous snapshots, and prune old backups.
  - **Catalog & Settings**: Enable/disable official catalog presets, configure router/DNS settings, and inspect host resource usage (CPU, RAM, disk).

## Kubernetes Deployment

When running on Kubernetes, the Helm chart deploys the Web Panel alongside `mc-router` and manages servers via Helm releases and Kubernetes Jobs. See [Kubernetes](KUBERNETES.md) for installation and ingress setup.
