# Install and run Minecraft servers with `mcservers`

`mcservers` is the standalone Go command for running Minecraft Java servers on Linux, macOS, and Windows. Download the executable for your platform, start Docker, and choose a server profile. The executable includes the official catalog and the Docker Compose templates.

## Contents

- [Install](#install)
- [Start a server](#start-a-server)
- [Use custom profiles and mods](#use-custom-profiles-and-mods)
- [Manage servers and updates](#manage-servers-and-updates)
- [Build and release](#build-and-release)

## Install

You need Docker Engine 28 or newer with Docker Compose v2 on Linux. On macOS and Windows, use Docker Desktop with Engine 28 or newer in Linux container mode. The executable starts Minecraft inside Docker. Engine 28 protects the default localhost bind from access by other hosts on the same local network. See [Docker port publishing](https://docs.docker.com/engine/network/port-publishing/).

- **Linux and macOS:** Open the [download section on the project site](https://d0whc3r.github.io/minecraft-servers/#install) for the `curl` installer command for a published release. The installer verifies the executable against the release's `SHA256SUMS`, installs it in `~/.local/bin` by default, and reports the PATH setting if needed. For a manual install, download the executable for your platform, compare its SHA-256 with `SHA256SUMS`, rename it to `mcservers`, and make it executable with `chmod +x mcservers`.
- **Windows:** Download `mcservers-windows-amd64.exe` for x64 or `mcservers-windows-arm64.exe` for ARM64 from [GitHub Releases](https://github.com/d0whc3r/minecraft-servers/releases). Compare the output of `Get-FileHash .\mcservers-windows-amd64.exe -Algorithm SHA256` with `SHA256SUMS`, substituting your actual filename. Rename it to `mcservers.exe`, then run `.\mcservers.exe` from that directory in PowerShell or add its directory to PATH.

Check the installation with `mcservers version` and `mcservers doctor`.

## Start a server

Read the [Minecraft EULA](https://aka.ms/MinecraftEULA) before passing `--accept-eula`. Commands below use the default workspace `~/minecraft-servers`. For a different location, put `--dir PATH` before the command each time.

```sh
mcservers init --accept-eula
mcservers catalog list
mcservers create vanilla official:vanilla
mcservers start vanilla
mcservers logs vanilla
```

Wait for `Done` in the logs and connect using the address printed by `start`. By default, the first server is reachable from the Docker host at `127.0.0.1:25565`. Press Ctrl+C to exit the log viewer. `mcservers status vanilla` shows the Compose state.

## Use custom profiles and mods

Add a `.env` profile with `TYPE`, `VERSION`, and `MEMORY` under the workspace's `profiles/`, then select it with `mcservers create NAME local:PROFILE`. The name after `local:` is the filename without `.env`. Use `official:PROFILE` to select the built-in or synced version of a profile with the same name. The [environment reference](ENVIRONMENT_VARIABLES.md) explains the profile fields.

- **Modrinth:** Choose an official profile such as `official:cobbleverse`. The server image retrieves the pinned pack during first start.
- **CurseForge:** Add `CF_API_KEY` to `.mcservers/shared.env` for profiles that use the API. Keep that file private.
- **Local files:** Put server-side mods under `servers/NAME/mods/` before first start. For a required pack archive, match its path in the profile. For example, [RLCraft Dregora](modpacks/rlcraft-dregora.md) uses `servers/NAME/mods/`, while [SuperHeroes RPG](modpacks/superheroes-rpg.md) uses `servers/NAME/data/`. Guides using `$MINECRAFT_ROOT` or the repository scripts refer to the cloned setup. Use the `mcservers` workspace paths for the standalone setup.

## Manage servers and updates

Use `mcservers stop NAME` to stop a server and `mcservers restart NAME` to restart it. Worlds live under `servers/NAME/data/`. Back up that data and your workspace configuration before making manual instance changes. Each instance records the source revision of its copied profile. Profiles without a fixed upstream release still use the provider’s configured defaults when downloading mods. `mcservers catalog sync` downloads and verifies the latest official catalog for future instances. Update the executable by installing a newer release.

Additional servers share the router and are addressed as `NAME.<routeDomain>`. Set `routeDomain`, `bindAddress`, and `port` in `.mcservers/workspace.json` for the network you intend to use. Configure DNS or a hosts entry for each name. Use one auto-discovering mc-router stack per Docker daemon, including any stack started from a repository checkout. For LAN access, use a profile with `ONLINE_MODE=true` before changing the bind address. An explicit workspace path keeps instances and credentials separate from a repository checkout.

The [repository quick start](QUICKSTART.md) covers the Bash scripts, terminal dashboard, web panel, and advanced management. The [Kubernetes guide](KUBERNETES.md) covers Helm installs.

## Build and release

From the repository root, build with `go build -o /your/path/mcservers ./cmd/mcservers` and the Go toolchain declared in `go.mod`. The root Go module embeds the same Compose templates and `config/modpacks/*.env` files used by the repository. The CLI release workflow cross-compiles the executable, exports the official catalog with its release revision, and uploads the assets and checksums to GitHub Releases. CI also runs a Vanilla server from a clean workspace and checks that its data survives a restart.
