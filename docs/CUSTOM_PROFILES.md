# Creating Custom Server Profiles (`.env`)

Every Minecraft server in this project is defined by a single `.env` profile file. You can create your own custom profile in seconds using the `mcservers profile` CLI, the visual web `.env` builder, the web admin panel, or by writing a `.env` file by hand—without cloning the repository or editing Compose files.

## Contents

- [Option 1: Create a profile with the `mcservers` CLI](#option-1-create-a-profile-with-the-mcservers-cli)
- [Option 2: Use the visual web `.env` builder](#option-2-use-the-visual-web-env-builder)
- [Option 3: Create and export from the Web Panel](#option-3-create-and-export-from-the-web-panel)
- [Option 4: Write a `.env` file manually](#option-4-write-a-env-file-manually)
- [Validate and inspect profiles](#validate-and-inspect-profiles)
- [Where custom profiles live](#where-custom-profiles-live)
- [Required and common variables](#required-and-common-variables)

## Option 1: Create a profile with the `mcservers` CLI

The `mcservers profile` command creates, clones, validates, and inspects `.env` profiles directly inside your workspace (`~/minecraft-servers/profiles/` by default, or `--dir PATH`).

### Interactive wizard

Run `mcservers profile init` with no arguments to answer step-by-step prompts for name, server type, version, memory, Java tag, difficulty, max players, and MOTD:

```sh
mcservers profile init
```

### One-line creation with flags

Pass flags to generate a validated profile non-interactively:

```sh
# Paper server
mcservers profile init my-paper --type PAPER --version 1.21.4 --memory 4G --difficulty hard

# Modrinth modpack
mcservers profile init my-modrinth --type MODRINTH --modpack cobbleverse --version 1.21.1 --memory 6G --java java21

# CurseForge modpack (requires CF_API_KEY in defaults.env)
mcservers profile init my-cf --type AUTO_CURSEFORGE --modpack https://www.curseforge.com/minecraft/modpacks/all-the-mods-10 --version 1.21.1 --memory 12G --java java21

# Pass extra itzg/minecraft-server variables with repeatable --extra
mcservers profile init friends --type FABRIC --version 1.21.4 --memory 6G --extra VIEW_DISTANCE=12 --extra PVP=false
```

### Clone and tweak an official profile

Start from any of the built-in official profiles with `--from official:<id>` and override only the fields you want to change:

```sh
mcservers profile init my-atm --from official:all-the-mods-10 --memory 12G --motd "Friends ATM10"
```

Once saved, create and start a server from your local profile:

```sh
mcservers create my-atm local:my-atm
mcservers start my-atm
```

Pass `--force` to overwrite an existing local profile, or `--output PATH` (or `--output -` for stdout) to write the `.env` outside the workspace.

## Option 2: Use the visual web `.env` builder

Open the interactive [`.env` Profile Builder](https://d0whc3r.github.io/minecraft-servers/builder/) in your browser—no login or backend required.

1. Choose **Start from scratch** or pick any official profile from the preset dropdown (every modpack page in the catalog also has a **Customize this profile in the .env builder** link).
2. Adjust the name, server type, Minecraft version, RAM, Java tag, difficulty, max players, MOTD, and any extra `KEY=VALUE` settings.
3. Click **Download `.env`** (or **Copy `.env`**) and place the file in `~/minecraft-servers/profiles/<name>.env`—or copy the generated `mcservers profile init ...` command directly.

## Option 3: Create and export from the Web Panel

In the Web Panel (`mcservers serve` + hosted panel, or `mcservers panel start`), open **New server**:

- Optionally pick an existing `official:` or `local:` profile from **Start from a profile** to pre-fill the form.
- Customize any field and click **Create server** to register it immediately, or use **Preview `.env`**, **Copy `.env`**, and **Download `.env`** to save or share the configuration.

## Option 4: Write a `.env` file manually

Create a plain UTF-8 file named `<name>.env` using lowercase letters, digits, and hyphens for `<name>`.

```dotenv
# my-paper - Custom Minecraft server profile
SERVER_NAME=my-paper
TYPE=PAPER
VERSION=1.21.4
MEMORY=4G
JAVA_VERSION=java21
ENABLE_RCON=true
MAX_PLAYERS=20
DIFFICULTY=normal
MOTD="Welcome to my server"
```

Place it in `~/minecraft-servers/profiles/<name>.env` for standalone `mcservers`, or in `config/modpacks/<name>.env` if you are working from a repository checkout.

## Validate and inspect profiles

Before starting a server, check that a `.env` file has valid syntax and all required settings:

```sh
mcservers profile validate ~/minecraft-servers/profiles/my-paper.env
mcservers profile validate local:my-paper
```

Print the raw `.env` of any official or local profile to inspect its settings:

```sh
mcservers profile show official:vanilla
mcservers profile show local:my-paper
```

For repository-based checkouts, you can also run `./scripts/validate-config.sh <name>`.

## Where custom profiles live

| Setup                                       | Profile location                                                      | How to use it                                        |
| ------------------------------------------- | --------------------------------------------------------------------- | ---------------------------------------------------- |
| Standalone CLI (`mcservers`)                | `~/minecraft-servers/profiles/<name>.env`                             | `mcservers create <name> local:<name>`               |
| Repository checkout (Bash / Docker Compose) | `config/modpacks/<name>.env`                                          | `./scripts/start-server.sh <name>`                   |
| Kubernetes (Helm + Web Panel)               | Panel PVC (`data/servers/<name>.env`) or `config/modpacks/<name>.env` | Created via Web Panel or synced with `make k8s-sync` |

If a local profile shares the same name as an official profile, qualify it explicitly with `local:<name>` or `official:<name>`.

## Required and common variables

Every profile must set at least these three variables:

| Variable  | Description                                                                                                          | Example  |
| --------- | -------------------------------------------------------------------------------------------------------------------- | -------- |
| `TYPE`    | Server loader or modpack provider (`VANILLA`, `PAPER`, `FABRIC`, `FORGE`, `NEOFORGE`, `AUTO_CURSEFORGE`, `MODRINTH`) | `PAPER`  |
| `VERSION` | Exact Minecraft version or `LATEST`                                                                                  | `1.21.4` |
| `MEMORY`  | JVM heap size (`M` or `G` suffix)                                                                                    | `4G`     |

Common optional variables:

- `JAVA_VERSION` — Docker image tag (`java25`, `java21`, `java17`, `java8`). Pin this for modded servers.
- `MODRINTH_MODPACK` — Modrinth project slug (required when `TYPE=MODRINTH`).
- `CF_PAGE_URL` or `CF_SLUG` — CurseForge modpack URL or slug (required when `TYPE=AUTO_CURSEFORGE`; also add `CF_API_KEY` to `defaults.env`).
- `ENABLE_RCON=false` — Turns RCON off. RCON is on by default, listens on 25575 inside the container, and takes its password from `defaults.env`.
- `MAX_PLAYERS`, `DIFFICULTY`, `MOTD`, `VIEW_DISTANCE`, `PVP` — Standard gameplay settings. Set your usual values in `defaults.env`, and set them here only to change one server.

For the complete list of supported variables, see [Environment Variables](ENVIRONMENT_VARIABLES.md). If you want to contribute a new official profile to this repository, see [Adding a Server Environment](ADDING_SERVER_ENV.md).
