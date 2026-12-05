# Terminal UI (`mcservers tui`)

`mcservers tui` is the built-in full-screen terminal dashboard inside the unified `mcservers` Go CLI. Use it to start, stop, restart, back up, follow live logs, and open an RCON console for every server in your workspace without memorizing commands.

- [Launch](#launch)
- [Keys](#keys)
- [Editing servers, tunnels, and network](#editing-servers-tunnels-and-network)
- [Behavior](#behavior)
- [Headless use](#headless-use)
- [Development](#development)

## Launch

```sh
mcservers tui
```

Pass `--dir PATH` before `tui` to target a workspace other than `~/minecraft-servers`.

A live table shows every configured server with its state, health, mc-router route, memory, MC version, players, and uptime, refreshing every 5 seconds. The selection's detail pane adds the RCON state (on or off), latest backup, and online players.

## Keys

| Key                     | Action                                                                                                     |
| ----------------------- | ---------------------------------------------------------------------------------------------------------- |
| `↑`/`↓`, `k`/`j`, click | select server                                                                                              |
| `enter`                 | start a stopped server · follow logs of a running one                                                      |
| `s`                     | start selected server                                                                                      |
| `x` / `r`               | stop / restart selected server (confirms; warns if players online)                                         |
| `b`                     | back up selected server                                                                                    |
| `l`                     | follow container logs (`esc` to go back)                                                                   |
| `c`                     | open an RCON console (`enter` sends, `↑↓` history)                                                         |
| `p`                     | refresh online player count (auto-polled every 30s)                                                        |
| `e`                     | edit selected server config (`profile.env`, official or custom)                                            |
| `u`                     | review official profile updates, inspect `.env` diff, and apply                                            |
| `d`                     | delete stopped server (auto-cleans container-owned permissions)                                            |
| `n`                     | create a new server from the official or local catalog                                                     |
| `w`                     | open Workspace & Tools (API tunnels, network/DNS, panel, profiles)                                         |
| `S` / `X`               | start all stopped / stop all running (confirm, ~RAM)                                                       |
| `/`                     | filter servers by name (shows a `n/total` counter)                                                         |
| `o`                     | inspect the output of the last action, or the API and tunnel URLs and token of a running `mcservers serve` |
| `?`                     | full keyboard reference                                                                                    |
| `q`                     | quit (asks first while actions are running)                                                                |

## Editing Servers, Tunnels, and Network

- **Edit any configured server (`e`)**: press `e` on any official or custom server in the table to edit `MEMORY`, `VERSION`, `MAX_PLAYERS`, `DIFFICULTY`, `MOTD`, `ONLINE_MODE`, or extra `KEY=VALUE` lines in `servers/<name>/profile.env`. All modpack-specific settings (`CF_SLUG`, `MODRINTH_MODPACK`, JVM flags, etc.) are preserved and validated before saving.
- **Official profile updates (`u` or `w` → `6`)**: when you create or start an official server, its `servers/<name>/profile.env` is frozen so catalog syncs never overwrite your running config silently. Whenever the official catalog has `.env` changes for any of your official servers, the TUI shows an `↑ N update(s)` badge in the header and detail pane. Press `u` to inspect the exact key-by-key diff (`+`, `-`, `~`) and either **backup & apply** (`enter`/`u`, which saves `backups/profile-<timestamp>.env.bak` plus a full world `.tar.gz` backup if `data/` is non-empty) or **keep your current config** (`k`/`esc`).
- **Start Management API (`w` → `1`) with tunnel picker**: choose between **Local / LAN only (`none`)**, **Cloudflare Quick Tunnel** (`https://*.trycloudflare.com`), **Cloudflare Named Tunnel** (custom domain with a tunnel token), and **Tailscale Serve** (`https://*.ts.net`). The TUI saves the tunnel, the listen address, and the token in the `tunnel` block of `.mcservers/workspace.json` (`enabled`, `provider`, `listen`, `cloudflareTunnelToken`), and fills the form from it the next time. **Local / LAN only** sets `enabled` to `false` and keeps the provider and the token. `CLOUDFLARE_TUNNEL_TOKEN` wins over the saved token. Discovered tunnel URLs are saved in `.mcservers/serve.json` and displayed directly in the tools modal.
- **Network & Routing (`w` → `2`)**: configure `bindAddress`, `port`, and `routeDomain` in `.mcservers/workspace.json` with one-key presets:
  - `F1` / `Alt+L`: **Localhost** (`127.0.0.1` + `localhost`)
  - `F2` / `Alt+N`: **LAN auto (`nip.io`)** — cycles detected local IPv4 interfaces and sets `0.0.0.0` + `<lan-ip>.nip.io`
  - `F3` / `Alt+D`: **Custom domain** — sets `0.0.0.0` and focuses your domain (for example `mc.example.com`)
  - **Cloudflare DNS auto-sync**: provide a Cloudflare API token with `Zone:DNS:Edit` to automatically upsert DNS-only (grey-cloud) `A` records for `<domain>` and `*.<domain>`, plus an `_minecraft._tcp` `SRV` record when the port is not `25565`. Press `F4` / `Alt+C` to turn the sync on or off. Each save writes the switch, the token, and the target IP in the `cloudflareDns` block of `.mcservers/workspace.json` (`enabled`, `apiToken`, `targetIp`), and the TUI fills the form from it the next time. With the switch off, the save syncs nothing and keeps the token and the IP. `CLOUDFLARE_DNS_API_TOKEN` wins over the saved token.

## Behavior

- The table adapts to the terminal width (columns hide progressively).
- Running actions show a live spinner with elapsed time in the status line; the detail pane's left border echoes the server state color.
- Destructive actions ask for confirmation, and start-all (`S`) warns with the approximate total RAM of the servers it would start.
- Built around **mc-router**: there are no per-server game ports. The `ADDR` column shows each server's route (`<server>.<routeDomain>`) — that is the address players connect to. RCON stays on loopback; the built-in console reaches it via `docker exec`.

## Headless use

For scripts or CI:

```sh
mcservers tui --dump table # plain-text table of every server
mcservers tui --dump json  # same data as JSON
```

## Development

The Bubble Tea UI library lives in `apps/tui` and is embedded directly in `cmd/mcservers`. Architecture and layering rules: [apps/tui/README.md](../apps/tui/README.md).

```sh
go test ./...
go build ./cmd/mcservers
```
