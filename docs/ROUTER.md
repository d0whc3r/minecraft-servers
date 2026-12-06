# mc-router: Single-Port Hostname Routing

Every Minecraft server in this workspace sits behind `itzg/mc-router` on a single host port (`25565` by default). Players connect to `<server-name>.<route-domain>` and `mc-router` forwards each connection to the matching container over the internal Docker network.

- [How it works](#how-it-works)
- [Lifecycle managed by mcservers](#lifecycle-managed-by-mcservers)
- [Choosing a route domain](#choosing-a-route-domain)
- [Default fallback server](#default-fallback-server)
- [Inspecting routes and logs](#inspecting-routes-and-logs)
- [Troubleshooting](#troubleshooting)

## How It Works

```text
Minecraft client ──▶ <host>:25565 (mc-router)
                        │ inspects Minecraft handshake hostname
                        ├── vanilla.<domain>    ──▶ mc-vanilla:25565
                        ├── cobblemon.<domain>  ──▶ mc-cobblemon:25565
                        └── dawncraft.<domain>  ──▶ mc-dawncraft:25565
```

- **No per-server game ports**: Individual server containers never publish host ports. Only `mc-router` binds port `25565`.
- **Automatic service discovery**: `mc-router` watches Docker container labels (`mc-router.host` and `mc-router.default`) so routes register and unregister automatically as servers start and stop.
- **RCON stays internal**: RCON does not carry a hostname in its protocol, so it listens on `25575` inside each container and is accessed by `mcservers` and the Web Panel via `docker exec`.

## Lifecycle Managed by `mcservers`

You do not need to start or stop `mc-router` manually:

- `mcservers start <name>` (or **Start** in the Web Panel / TUI) automatically ensures the Docker network and `mc-router` container are running before starting the server.
- `mcservers stop <name>` stops `mc-router` automatically when the last running server in the workspace stops.
- `mc-router` runs with `restart: unless-stopped`, so it restarts automatically after host reboots alongside any running servers.

## Choosing a Route Domain

Configure the workspace route domain and bind address from the TUI (`mcservers` → `w` Workspace tools → Network / DNS) or in `.mcservers/workspace.json`:

| Setup                              | Recommended domain                             | Notes                                                                                                       |
| ---------------------------------- | ---------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| **Local machine only**             | `localhost` (default)                          | First server connects directly on `127.0.0.1:25565`                                                         |
| **Home LAN (zero DNS config)**     | `<lan-ip>.nip.io` (e.g. `192.168.1.10.nip.io`) | Resolves any `<server>.192.168.1.10.nip.io` automatically                                                   |
| **Custom domain / Cloudflare DNS** | `mc.yourdomain.com`                            | Configure wildcard `*.mc.yourdomain.com` A record (or enable Cloudflare DNS sync in `workspace.json` / TUI) |

After changing the route domain or bind address, recreate affected servers with `mcservers restart <name>` (or **Restart** in the Web Panel) so their `mc-router.host` labels update.

## Default Fallback Server

When a player connects using a bare IP (`127.0.0.1:25565` or `192.168.1.10:25565`) without a server subdomain, `mc-router` forwards the connection to the server marked `mc-router.default=true`. By default, `mcservers` tracks the last started server as the fallback in `.mcservers/default-server`.

## Inspecting Routes and Logs

```bash
# View every server's live connect address and status
mcservers tui --dump table

# Inspect mc-router container logs
docker logs -f $(docker ps -q --filter name=router)
```

You can also see every server's copyable connect address directly on the [Web Panel](WEB_PANEL.md) Overview and Admin pages.

## Troubleshooting

### `Unknown server` or connection refused

1. Confirm the server is running and `healthy` in `mcservers tui --dump table` or the Web Panel.
2. Verify the hostname typed in Minecraft exactly matches `<server-name>.<route-domain>`.
3. If you changed `routeDomain` in `.mcservers/workspace.json`, run `mcservers restart <name>` so the container picks up the new label.

### Port `25565` already in use

Another Minecraft server or `mc-router` instance is already bound to port `25565`. Stop the conflicting container or set a different `port` in `.mcservers/workspace.json`.
