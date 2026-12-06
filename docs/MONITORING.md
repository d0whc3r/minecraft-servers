# Server Health Monitoring & Auto-Recovery

Monitor Minecraft server health, player counts, and resource usage through `mcservers`, the interactive TUI, the [Web Panel](WEB_PANEL.md), and Docker's built-in health checks. Servers and the management API recover automatically across host reboots without external cron or monitoring scripts.

- [Overview](#overview)
- [Checking health with mcservers](#checking-health-with-mcservers)
- [Monitoring in the Web Panel](#monitoring-in-the-web-panel)
- [Docker health checks and reboot recovery](#docker-health-checks-and-reboot-recovery)
- [Automation and JSON snapshots](#automation-and-json-snapshots)
- [Troubleshooting](#troubleshooting)

## Overview

Every server managed by `mcservers` includes built-in health and resilience layers:

- **Container health checks**: `itzg/minecraft-server` runs `mc-health` every 30 seconds (with a 5-minute startup grace period for heavy modpacks).
- **Automatic restart policy**: Minecraft servers, `mc-router`, and the self-hosted Web Panel all run with `restart: unless-stopped`, so containers recover automatically after crashes or host reboots.
- **Management API reboot persistence**: `mcservers serve --daemon` registers a per-user OS autostart service (`launchd` on macOS, `systemd --user` on Linux, logon task on Windows) so remote access and tunnels come back automatically after a reboot until you run `mcservers serve stop`.
- **Live dashboards**: Real-time health, CPU/RAM metrics, disk usage, and logs are available in both `mcservers` (TUI) and the Web Panel.

## Checking Health with `mcservers`

```bash
# Launch the interactive TUI dashboard (live status, health, routes, logs, RCON)
mcservers

# Print a one-shot status table for all servers in the workspace
mcservers tui --dump table

# Inspect Compose container state for one server
mcservers status <server-name>

# Stream live server logs
mcservers logs <server-name>

# Check the background management API and tunnel status
mcservers serve status
```

## Monitoring in the Web Panel

Both the hosted panel (connected via `mcservers serve --daemon`) and the self-hosted panel (`mcservers panel start`) display live status:

- **Overview (`/panel/`)**: Shows online/starting/stopped/unhealthy state, active player counts, connect addresses, Minecraft versions, and RAM allocations.
- **Admin UI (`/panel/admin/`)**: Adds live host CPU/RAM/disk usage, per-server log streaming, RCON console access, and one-click restart/backup actions.

## Docker Health Checks and Reboot Recovery

Each server container is created with the following health and restart settings:

```yaml
restart: unless-stopped
healthcheck:
  test: mc-health
  interval: 30s
  timeout: 10s
  retries: 3
  start_period: 5m
```

- A server stopped explicitly (`mcservers stop <name>` or **Stop** in the Web Panel) stays stopped across reboots.
- A server that was running before a host reboot starts automatically when Docker starts.
- Workspace operation locks use OS kernel file locks (`flock` on Unix, `LockFileEx` on Windows), so an abrupt reboot never leaves a stale lock blocking the CLI or Web Panel.

## Automation and JSON Snapshots

For scripts, CI, or external alerting (such as Uptime Kuma, Prometheus blackbox probes, or cron webhooks), use the headless JSON output of `mcservers`:

```bash
# Machine-readable snapshot of every server (name, state, health, route, memory, version)
mcservers tui --dump json

# List any running server whose Docker health check is unhealthy
mcservers tui --dump json | jq -r '.[] | select(.health == "unhealthy") | .name'
```

## Troubleshooting

### Server stuck in `starting`

Modpacks with 200+ mods commonly take 3–10 minutes on first boot while downloading mods and generating spawn chunks. Follow progress with `mcservers logs <name>` or open the **Logs** tab in the Web Panel Admin UI and wait for `Done! For help, type "help"`.

### Server marked `unhealthy`

1. Inspect recent errors with `mcservers logs <name>` (or in the Web Panel Admin UI).
2. Check free disk space and host RAM in the Web Panel Admin dashboard.
3. Verify `MEMORY` in `profile.env` is sufficient for the modpack and restart with `mcservers restart <name>`.

### Players cannot connect even though server is `healthy`

- Verify `mc-router` is running (`docker ps --filter name=router`).
- Confirm the route hostname shown by `mcservers tui --dump table` matches what players enter in Minecraft.
- Check firewall rules for port `25565/tcp`.
