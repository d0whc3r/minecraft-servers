# Install and run Minecraft servers with `mcservers`

`mcservers` is the standalone Go command for running Minecraft Java servers on Linux, macOS, and Windows. Download the executable for your platform, start Docker, and choose a server profile. The executable includes the official catalog and the Docker Compose templates.

## Contents

- [Install](#install)
  - [Install with curl](#install-with-curl)
  - [Download the executable](#download-the-executable)
- [Start a server](#start-a-server)
- [Workspace files](#workspace-files)
- [Terminal UI and Web Panel](#terminal-ui-and-web-panel)
- [Use custom profiles and mods](#use-custom-profiles-and-mods)
- [Manage servers, updates, and uninstall](#manage-servers-updates-and-uninstall)
- [Build and release](#build-and-release)

## Install

You need Docker Engine 28 or newer with Docker Compose v2 on Linux, Docker Desktop / OrbStack / Colima / Rancher Desktop (Moby mode) on macOS or Windows, or Podman (rootless or rootful) with `podman compose` and `podman.socket` active. Pass `--runtime podman` (or set `MCSERVERS_RUNTIME=podman`) to force Podman when both CLIs are installed. Under rootless Podman, `mcservers start` maps the server `UID` and `GID` from `defaults.env` to your user with [`keep-id`](https://docs.podman.io/en/latest/markdown/podman-run.1.html#userns-mode), so `servers/NAME/data/` stays readable for backups and the local modpack zip, and it gives back a `data/` directory that an older start left with a subordinate owner. Engine 28 protects the default localhost bind from access by other hosts on the same local network. See [Docker port publishing](https://docs.docker.com/engine/network/port-publishing/).

Both download methods use the [latest stable GitHub Release](https://github.com/d0whc3r/minecraft-servers/releases/latest). The downloads become available when the first stable release is published.

### Install with curl

On Linux or macOS, pipe the installer from GitHub Releases into `sh`. It selects the executable for your platform, checks its SHA-256 against the release's `SHA256SUMS`, installs it to `~/.local/bin`, and automatically installs and verifies shell autocomplete (pass `--no-completion` to skip).

```sh
curl -fsSL https://github.com/d0whc3r/minecraft-servers/releases/latest/download/install-mcservers.sh | sh
```

Run `~/.local/bin/mcservers version` and `~/.local/bin/mcservers doctor` to check the installation. Add `~/.local/bin` to your `PATH` to use `mcservers` from any directory.

### Shell autocomplete

`mcservers` includes dynamic autocomplete for all commands, subcommands, flags, enum values, catalog profiles (`official:*` / `local:*`), and configured workspace servers (`start`, `stop`, `restart`, `status`, `logs`), respecting `--dir`:

```sh
mcservers completion install    # install & verify autocomplete for your current shell (zsh, bash, fish)
mcservers completion status     # verify autocomplete is active
mcservers completion uninstall  # remove only the managed autocomplete files and rc block
```

For manual or PowerShell setup, print the script directly:

```powershell
mcservers completion powershell | Out-String | Invoke-Expression
```

### Download the executable

Open the release's **Assets** and download `SHA256SUMS` and the executable for your system.

| System  | x64 (Intel or AMD)            | ARM64                                    |
| ------- | ----------------------------- | ---------------------------------------- |
| Linux   | `mcservers-linux-amd64`       | `mcservers-linux-arm64`                  |
| macOS   | `mcservers-darwin-amd64`      | `mcservers-darwin-arm64` (Apple Silicon) |
| Windows | `mcservers-windows-amd64.exe` | `mcservers-windows-arm64.exe`            |

From the download directory, compute the file's hash and compare the entire value against the row for that filename in `SHA256SUMS`. Use your downloaded filename in the command.

- **Linux:** `sha256sum mcservers-linux-amd64`
- **macOS:** `shasum -a 256 mcservers-darwin-arm64`
- **Windows PowerShell:** `Get-FileHash .\mcservers-windows-amd64.exe -Algorithm SHA256`

If the checksum matches, rename the file to `mcservers` on Linux/macOS or `mcservers.exe` on Windows. Run the appropriate commands from that directory.

```sh
chmod +x mcservers
./mcservers version
./mcservers doctor
```

```powershell
.\mcservers.exe version
.\mcservers.exe doctor
```

To use `mcservers` by name from any directory, move it to a directory on your `PATH` or add its directory to `PATH`.

## Start a server

Read the [Minecraft EULA](https://aka.ms/MinecraftEULA) before passing `--accept-eula`. Commands below use the default workspace `~/minecraft-servers`. For a different location, put `--dir PATH` before the subcommand. If the executable is in your current directory and outside `PATH`, use `./mcservers` on Linux or macOS and `.\mcservers.exe` in PowerShell.

```sh
mcservers init --accept-eula
mcservers catalog list
mcservers create vanilla official:vanilla
mcservers start vanilla
mcservers logs vanilla
```

Wait for `Done` in the logs and connect using the address printed by `start`. By default, the first server is reachable from the Docker host at `127.0.0.1:25565`. Press Ctrl+C to exit the log viewer. `mcservers status vanilla` shows the Compose state.

## Workspace files

`mcservers init` creates the workspace. You edit `defaults.env` for settings that apply to every server, and `servers/NAME/profile.env` for one server. `mcservers` manages everything in `.mcservers/`. The catalog profiles leave personal settings, such as `ONLINE_MODE`, `MAX_PLAYERS`, and `DIFFICULTY`, commented, so your values in `defaults.env` apply.

| Path                                                                                    | What it holds                                                                                                                                                                                                                                   | Who edits it                                         |
| --------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------- |
| `defaults.env`                                                                          | Environment for every server: `EULA`, `ONLINE_MODE`, the generated `RCON_PASSWORD`, API keys such as `CF_API_KEY`, and commented optional defaults (`TZ`, `MEMORY`, `JAVA_VERSION`, `DIFFICULTY`, and more). The mc-router stack also reads it. | You. `init` writes it once and never rewrites it.    |
| `servers/NAME/profile.env`                                                              | The frozen profile of one server. Any variable here overrides `defaults.env`.                                                                                                                                                                   | You, or `mcservers` when you apply a catalog update. |
| `servers/NAME/profile.json`                                                             | The profile ID, source, and revision of the server.                                                                                                                                                                                             | `mcservers`.                                         |
| `servers/NAME/data`, `mods`, `backups`                                                  | The world, server-side mods, and backups of the server.                                                                                                                                                                                         | You and the server.                                  |
| `profiles/`                                                                             | Your custom `.env` profiles, used with `local:PROFILE`.                                                                                                                                                                                         | You.                                                 |
| `.mcservers/workspace.json`                                                             | The workspace ID and the mc-router network: `routeDomain`, `bindAddress`, and `port`.                                                                                                                                                           | The TUI (Network & Routing), or you.                 |
| `.mcservers/default-server`, `serve.json`, `serve.log`, `panel-data/`, `operation.lock` | Runtime state: the fallback server of mc-router, the `mcservers serve` process, the panel data, and the operation lock.                                                                                                                         | `mcservers` only.                                    |

`defaults.env` holds secrets, so keep it private. When it is missing, `start` stops with an error. Run `mcservers init` again to create a new one with a new RCON password.

## Terminal UI and Web Panel

The `mcservers` executable includes both an interactive terminal dashboard and a management HTTP API for the web panel.

### Interactive TUI

Launch the built-in Bubble Tea dashboard for your workspace with `mcservers tui` (or `mcservers tui --dump table|json` for non-interactive snapshots):

```sh
mcservers tui
```

### Hosted Web Panel with `mcservers serve`

Start the management API on your host:

```sh
mcservers serve
```

By default it listens on `127.0.0.1:8080`, prints a generated Bearer token (or uses `--token`, then `MCSERVERS_API_TOKEN` from the environment or from `defaults.env`, so the token stays the same after each restart), and allows CORS + Private Network Access from `https://d0whc3r.github.io` (override with `--cors-origin`). You can also choose a specific interface or expose it on all interfaces:

```sh
mcservers serve start                     # run in background using saved workspace.json + defaults.env settings
mcservers serve restart                   # restart background API with saved settings
mcservers serve status                    # inspect running background API
mcservers serve stop                      # stop background API
mcservers serve --global                  # listen on 0.0.0.0:8080
mcservers serve --bind eth0 --port 8080   # listen on a specific interface or IP (or --bind global)
mcservers serve --listen 0.0.0.0:9090     # explicit HOST:PORT
```

Open the hosted panel at [d0whc3r.github.io/minecraft-servers/panel/](https://d0whc3r.github.io/minecraft-servers/panel/), configure the shared API URL from either the Overview dashboard or Admin, and enter the token to manage your workspace directly from the browser.

#### Exposing `mcservers serve` over HTTPS with Cloudflare Tunnel

Because the hosted panel runs on HTTPS, browsers block plain `http://` calls to remote hosts (Mixed Content). **Cloudflare Tunnel (`cloudflared`)** lets you expose `mcservers serve` over HTTPS without opening inbound firewall ports while keeping `mcservers serve` bound strictly to `127.0.0.1:8080`:

- **Named Tunnel (recommended for daily use):** create a tunnel in Cloudflare Zero Trust pointing a public hostname (for example `https://mc-api.example.com`) to `http://127.0.0.1:8080`, then run:

  ```sh
  mcservers serve --tunnel-token <CLOUDFLARE_TUNNEL_TOKEN>
  # or export CLOUDFLARE_TUNNEL_TOKEN=... and run:
  mcservers serve --tunnel cloudflare
  ```

  Named Tunnels give you a permanent HTTPS URL, reliable routing, and live SSE log streaming (`mcservers serve` sends periodic SSE keep-alive comments every 25s to prevent Cloudflare's ~100s idle timeout, and rate-limits `/api/auth/login` per client IP). In Cloudflare, add a Cache Rule to **Bypass cache** for `/api/*`, and do **not** put an interactive Cloudflare Access HTML login screen in front of `/api/*` (it redirects CORS preflight/`fetch` calls with `302` and breaks browser requests; rely on the Bearer token and Cloudflare WAF instead).

- **Quick Tunnel (zero-account, temporary testing only):**

  ```sh
  mcservers serve --tunnel cloudflare
  ```

  `mcservers` starts `cloudflared tunnel --url http://127.0.0.1:8080` and prints the temporary `https://*.trycloudflare.com` URL to paste into the panel. Quick Tunnels generate a new URL on each restart, enforce an in-flight request cap (~200), have no uptime SLA, and buffer `text/event-stream` responses (so live logs will not stream in real time).

- **Tailscale Serve (private HTTPS on your tailnet):**

  ```sh
  mcservers serve --tunnel tailscale
  ```

  `mcservers` starts `tailscale serve http://127.0.0.1:8080`, records the `https://<host>.ts.net` URL in `.mcservers/serve.json` (visible in `mcservers serve status` and `mcservers tui`), and tears down the serve listener automatically when `mcservers serve` stops.

- **Saved tunnel settings:** set the `tunnel` block in `.mcservers/workspace.json` once, and `mcservers serve` starts the same tunnel with no flags. `mcservers tui` writes this block each time it starts the management API.

  ```json
  "tunnel": {
    "enabled": true,
    "provider": "cloudflare-named",
    "listen": "127.0.0.1:8080",
    "cloudflareTunnelToken": "eyJ..."
  }
  ```

  - `enabled`: `true` starts the tunnel. `false` starts no tunnel and keeps the other values, so you can turn the tunnel on again later.
  - `provider`: `cloudflare` (Quick Tunnel), `cloudflare-named` (needs `cloudflareTunnelToken`), or `tailscale`. When it is empty, a token starts a Named Tunnel.
  - `listen`: the `HOST:PORT` of `mcservers serve` when you give no `--listen`, `--bind`, `--port`, or `--global`. It applies with or without a tunnel.
  - `cloudflareTunnelToken`: the Named Tunnel token. You can paste the whole command that Cloudflare shows (`cloudflared tunnel run --token eyJ...`): `mcservers` keeps only the token. A token with a missing or extra character fails with `the Cloudflare tunnel token is not valid` before `cloudflared` starts.

  A flag wins over the environment (`CLOUDFLARE_TUNNEL_TOKEN`), and the environment wins over `workspace.json`. `CLOUDFLARE_TUNNEL_TOKEN` alone starts a Named Tunnel only while the block has no `provider`. `workspace.json` has mode `0600` and no server container reads it, so the token does not reach the servers the way a value in `defaults.env` does.

  `mcservers serve --daemon` refuses to start when another process already listens on the address. When the tunnel process exits, the error quotes its last output, for example `Provided Tunnel token is not valid.` A Named Tunnel writes `Cloudflare Named Tunnel connected.` to `.mcservers/serve.log` when Cloudflare accepts it.

- **Scope and alternatives:** Cloudflare Tunnel and Tailscale Serve handle the HTTP/HTTPS management API — not raw Minecraft TCP game traffic on port `25565`. For exposing Minecraft players on a custom Cloudflare domain, see [Cloudflare custom domains in `docs/ROUTER.md`](ROUTER.md#choosing-a-route-domain). You can also pick any tunnel provider interactively inside `mcservers tui` (`w` → `1`).

### Self-Hosted Web Panel with Docker

If you prefer to host the web panel directly on your server or LAN without GitHub Pages, deploy the official GHCR Docker image (`ghcr.io/d0whc3r/minecraft-servers/panel:latest`) straight from `mcservers`:

```sh
mcservers panel start
mcservers panel logs    # shows the auto-generated admin password on first boot
mcservers panel stop
```

Pass `--port 3777`, `--bind 0.0.0.0`, `--user`, or `--password` (or `MCPANEL_PASSWORD`) to customize the container. If you are working from a repository checkout, you can also run `docker compose -f apps/web/docker-compose.yml up -d`. See [apps/web/README.md](../apps/web/README.md) for reverse-proxy and security guidance.

## Use custom profiles and mods

Create a custom `.env` profile under the workspace's `profiles/` directory in any of three ways:

- **CLI wizard or flags:** run `mcservers profile init` interactively, pass flags (`mcservers profile init my-paper --type PAPER --version 1.21.4 --memory 4G`), or clone and tweak an official profile (`mcservers profile init my-atm --from official:all-the-mods-10 --memory 12G`). Validate any `.env` file with `mcservers profile validate <file|local:id>` and inspect profiles with `mcservers profile show <profile>`.
- **Web `.env` builder:** configure, copy, or download `<name>.env` from the [`.env` Profile Builder](https://d0whc3r.github.io/minecraft-servers/builder/), then save it under `~/minecraft-servers/profiles/`.
- **Manual file:** add a `.env` file with `TYPE`, `VERSION`, and `MEMORY` under `profiles/`.

Select your custom profile with `mcservers create NAME local:PROFILE`. The name after `local:` is the filename without `.env`. Use `official:PROFILE` to select the built-in or synced version of a profile with the same name. When you run `mcservers start` for the first time with an `official` profile, `mcservers` also saves an editable copy under `profiles/<id>.env` if it does not exist yet (without overwriting an existing local profile). See the [Custom Profiles guide](CUSTOM_PROFILES.md) and the [environment reference](ENVIRONMENT_VARIABLES.md) for all options.

- **Modrinth:** Choose an official profile such as `official:cobbleverse`. The server image retrieves the pinned pack during first start.
- **CurseForge:** Add `CF_API_KEY` to `defaults.env` for profiles that use the API.
- **Local files:** Put server-side mods under `servers/NAME/mods/` before first start. For a required pack archive, match its path in the profile. For example, [RLCraft Dregora](modpacks/rlcraft-dregora.md) uses `servers/NAME/mods/`. Guides using `$MINECRAFT_ROOT` or the repository scripts refer to the cloned setup. Use the `mcservers` workspace paths for the standalone setup.

## Manage servers, updates, and uninstall

Use `mcservers stop NAME` to stop a server and `mcservers restart NAME` to restart it. Worlds live under `servers/NAME/data/`. Each instance freezes a copy of its profile in `servers/NAME/profile.env` and records its source revision in `servers/NAME/profile.json`. `mcservers catalog sync` downloads and verifies the latest official catalog without overwriting existing servers, and reports which installed official servers have `.env` updates available:

```sh
mcservers catalog sync          # update cached official catalog and report servers with .env updates
mcservers catalog diff [NAME]   # inspect key-by-key .env differences against the official catalog
mcservers catalog apply NAME    # back up profile.env + world data and apply the latest official profile
```

Before replacing `servers/NAME/profile.env`, `mcservers catalog apply` (and the `u` updates modal in `mcservers tui`) automatically saves a timestamped `backups/profile-<timestamp>.env.bak` copy and, when `servers/NAME/data/` has files, creates a full `.tar.gz` + `.sha256` world backup.

Upgrade the executable in place with `mcservers upgrade` (downloads the latest GitHub Release, verifies `SHA256SUMS`, automatically restarts the background `mcservers serve` daemon with the new binary if it was running, and verifies/refreshes shell autocomplete; pass `--version vX.Y.Z`, `--force`, or `--no-completion` if needed).

Uninstall `mcservers` and its managed shell autocomplete at any time while preserving your workspace (`~/minecraft-servers` worlds and backups):

```sh
mcservers uninstall
# or via curl:
curl -fsSL https://github.com/d0whc3r/minecraft-servers/releases/latest/download/install-mcservers.sh | sh -s -- --uninstall
```

Pass `--purge-workspace --yes` to `mcservers uninstall` if you also want to delete the workspace directory.

Additional servers share the router and are addressed as `NAME.<routeDomain>`. Set `routeDomain`, `bindAddress`, and `port` in `.mcservers/workspace.json` for the network you intend to use. Configure DNS or a hosts entry for each name. Use one auto-discovering mc-router stack per Docker daemon, including any stack started from a repository checkout. `ONLINE_MODE` is your choice on any bind address: with `ONLINE_MODE=false`, any player who reaches the port can join with any name. An explicit workspace path keeps instances and credentials separate from a repository checkout.

The [repository quick start](QUICKSTART.md) covers the Bash scripts, terminal dashboard, web panel, and advanced management. The [Kubernetes guide](KUBERNETES.md) covers Helm installs.

## Build and release

From the repository root, build with `go build -o /your/path/mcservers ./cmd/mcservers` and the Go toolchain declared in `go.mod`. The root Go module embeds the same Compose templates and `config/modpacks/*.env` files used by the repository. The [CLI release workflow](CI_CD.md#standalone-cli) uses GoReleaser to build and upload release assets to GitHub. It publishes only after verifying the checksums and running the Vanilla persistence test. To build a local preview with GoReleaser, run `goreleaser release --snapshot --clean` from the repository root. The snapshot stays local under `dist/`.
