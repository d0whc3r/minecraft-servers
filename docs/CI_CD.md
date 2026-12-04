# CI/CD Pipeline Configuration

This document explains how the CI/CD pipelines for the Minecraft Multi-Server
System work and how to configure them. CI uses GoReleaser to package the standalone CLI and validates the package with a Docker smoke test. Version tags produce GitHub Releases.

- [Standalone CLI](#standalone-cli)
- [Pipeline configuration](#pipeline-configuration)
- [GitHub Actions workflows](#github-actions-workflows)
- [Environment variables in CI](#environment-variables-in-ci)

## Standalone CLI

[release.yml](../.github/workflows/release.yml) automates releases with `release-please` and [GoReleaser](../.goreleaser.yaml). Merging a `release-please` PR (or pushing a `v*` tag directly) creates a draft GitHub Release, builds and uploads the Linux, macOS, and Windows binaries, the installer, the versioned profile catalog, and `SHA256SUMS`, verifies the checksums, runs the Docker Vanilla persistence smoke test, publishes the draft release, and deploys GitHub Pages. A manual `workflow_dispatch` run can also build and smoke-test a local snapshot without publishing. The [standalone guide](STANDALONE.md) documents installation and the workspace layout.

## Pipeline Configuration

### Configuration File (`.github/workflows/config`)

The E2E workflow loads its settings from `.github/workflows/config` through `scripts/ci/load-config.sh` and uses inline defaults when the file is missing. The shared dependency setup reads the Node.js and pnpm versions from `devEngines` in `package.json` and installs the workspace from the frozen lockfile.

**Key Settings:**

```bash
# E2E test execution settings (e2e-tests.yml)
TEST_TIMEOUT_MINUTES=45 # bats timeout per matrix chunk, in minutes
PARALLEL_JOBS=1         # parallel bats jobs inside a chunk

# Docker settings (e2e-tests.yml)
DOCKER_VERSION=28.5.2
```

**How to Modify:**

1. Edit `.github/workflows/config`
2. Commit and push changes
3. The E2E workflow will use the new values

### CI Helper Scripts (`scripts/ci/`)

The workflow YAML files stay thin: the actual logic lives in versioned shell
scripts under `scripts/ci/` (validated by the BATS suite like any other
script).

| Script                     | Purpose                                                                                                                                                                                                                                 |
| -------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `load-config.sh`           | Parse `.github/workflows/config` into `$GITHUB_OUTPUT`                                                                                                                                                                                  |
| `generate-test-matrix.sh`  | Build the E2E job matrix (chunks of modpacks + Java versions)                                                                                                                                                                           |
| `pull-minecraft-images.sh` | Pre-pull the `itzg/minecraft-server` tags a chunk needs                                                                                                                                                                                 |
| `generate-summary.sh`      | Write the run summary to `$GITHUB_STEP_SUMMARY`                                                                                                                                                                                         |
| `create-test-env.sh`       | Create the `.env` docker compose consumes during tests                                                                                                                                                                                  |
| `filter-modpacks.sh`       | Select the modpacks one E2E runner will test (`TEST_MODPACKS`)                                                                                                                                                                          |
| `run-e2e.sh`               | Wrap `bats` with guaranteed cleanup: sweeps test containers, the test router and `.tmp/e2e-data` on INT/TERM/exit and before each run; `--cleanup` only sweeps. CI (`run-bats-tests` action) and `pnpm run test:e2e` both go through it |
| `detect-ci-changes.sh`     | Select the CI jobs a push or pull request needs (`go`, `helm`, `scripts`, `web`, `panel`); selects all jobs without a previous commit                                                                                                   |

## GitHub Actions Workflows

### 1. CI (`ci.yml`)

**Purpose:** Fast validation on every push and pull request without starting Minecraft servers.

**Triggers:** push to `master`, pull requests to `master`, manual dispatch.

**What it does:** The `changes` job runs `scripts/ci/detect-ci-changes.sh` and the other jobs run only when their files change. For example, a commit that only changes Markdown in `docs/` runs `validate` and the documentation build, but not Go, Helm, shellcheck, or the panel tests. A change to `ci.yml` or to the detection script runs every job.

- `validate`: always runs `pnpm run lint` (Oxfmt + Oxlint), web panel type-check and unit tests, and the fast BATS suites (`tests/bats/config-validation.bats` and `tests/bats/mcservers-installer.bats`)
- `go`: checks formatting, `go vet`, and `go test -race` for both the standalone Go CLI (`cmd/mcservers`) and the Go TUI (`apps/tui`)
- `shellcheck`: validates all shell scripts with `shellcheck` and all GitHub Actions workflows with `actionlint`
- `helm`: lints and renders Helm charts and checks Chart.yaml version bumps on pull requests
- `web-builds`: builds the presentation site and the documentation; when the panel changes, it also builds the panel and runs its Playwright tests on the Google Chrome of the runner image

### 2. Release (`release.yml`)

**Purpose:** Automated versioning with `release-please` plus GoReleaser packaging, Docker smoke testing, GitHub Release publishing, and Pages redeployment.

**Triggers:** push to `master`, `v*` tags, manual dispatch (optional snapshot build).

### 3. Publish GHCR (`publish-ghcr.yml`)

**Purpose:** Publishes changed Helm charts (`oci://ghcr.io/d0whc3r/minecraft-servers/charts/*`) to GHCR on `master` pushes that touch `charts/`. `release.yml` calls it through `workflow_call` after each release to publish the web panel Docker image (`ghcr.io/d0whc3r/minecraft-servers/panel`) as the release tag and as `latest` (not for pre-releases). A manual dispatch publishes the image and every chart.

### 4. Deploy GitHub Pages (`pages.yml`)

**Purpose:** Builds and deploys the Astro catalog site to GitHub Pages on site/catalog changes, on published releases, via `workflow_call` from `release.yml`, or manually.

### 5. E2E BATS Tests (`e2e-tests.yml`)

**Purpose:** Full end-to-end validation: every modpack is started for real and
must reach `Done!` in its logs.

**Triggers:** manual dispatch only (`workflow_dispatch`) — each runner downloads
modpacks and boots containers, which consumes hours of CI time across the
matrix.

**What it does:**

- `prepare-matrix`: chunks the modpacks (2 per runner) and computes the Java
  versions each chunk needs (`scripts/ci/generate-test-matrix.sh`)
- `test`: per chunk — setup deps/docker, create `.env`, filter modpacks,
  pre-pull the required images, run `tests/bats/server-startup.bats`
  (one `US1-TC007` test per modpack, so results report each server
  individually), upload logs as artifacts
- `summarize`: collects artifacts and publishes a run summary
  (`scripts/ci/generate-summary.sh`)

## Environment Variables in CI

The E2E workflow defines its test environment in the job's `env` block
(`.github/workflows/e2e-tests.yml`); `scripts/ci/create-test-env.sh` turns it
into the `.env` docker compose reads:

```bash
EULA=TRUE
MC_ROUTER_DOMAIN=mc.local
CF_API_KEY=${{ secrets.CF_API_KEY }} # from GitHub secrets
ENABLE_RCON=true
RCON_PASSWORD=minecraft
RCON_PORT=25575
BROADCAST_RCON_TO_OPS=false
TZ=UTC
ENABLE_ROLLING_LOGS=true
USE_AIKAR_FLAGS=true
ONLINE_MODE=false
ALLOW_FLIGHT=true
```

If you add a variable to `.env.example` that tests depend on, mirror it in the
workflow's `env` block **and** in `scripts/ci/create-test-env.sh`.

## Required GitHub Secrets

### CF_API_KEY

**Required for:** E2E test suite (CurseForge modpack downloads)

**How to set it:**

1. Go to your GitHub repository
2. Navigate to **Settings** → **Secrets and variables** → **Actions**
3. Click **New repository secret**
4. **Name:** `CF_API_KEY`
5. **Value:** Your CurseForge API key
6. Click **Add secret**

**How to get a CurseForge API key:**

1. Visit [console.curseforge.com](https://console.curseforge.com/)
2. Sign in with your CurseForge account
3. Navigate to **API Keys**
4. Generate a new API key
5. Copy the key value

## Test Execution Details

### Test Categories

1. **US1-TC001:** Script syntax validation (fast, no Docker)
2. **US1-TC002:** Configuration file validation (fast, no Docker)
3. **US1-TC003:** Error handling for invalid inputs (fast, no Docker)
4. **US1-TC004:** Script accessibility checks (fast, no Docker)
5. **US1-TC005:** Dynamic modpack detection (fast, no Docker)
6. **US1-TC006:** Modpack name extraction (fast, no Docker)
7. **US1-TC007:** Full server startup and readiness (slow, Docker, manual E2E) —
   one dynamically generated test per modpack (template in
   `server-startup.bats`); run a single server with
   `bats tests/bats/server-startup.bats --filter <server>` or several at once
   with `pnpm run test:e2e -- --jobs N --no-parallelize-across-files
   tests/bats/server-startup.bats` (the flag skips bats' across-files mode,
   which needs GNU parallel; within-file jobs only need `flock`). Prefer the
   `run-e2e.sh` wrapper over raw `bats` for interactive runs: raw bats
   ignores Ctrl+C in parallel mode and a hard kill leaves test containers
   and data behind, while the wrapper stops the tree and sweeps on INT/TERM
   (`run-e2e.sh --cleanup` reclaims leftovers of an already-killed run)
8. **US1-TC008:** Compose files render router-only wiring (fast)
9. **US1-TC009:** `router.sh` argument validation (fast, no Docker)
10. **US1-TC010:** `common.sh` cross-script API completeness (fast, no Docker)

### Test Output Visibility

- **Real-time progress:** server logs shown every 5 seconds during E2E startup
- **Detailed error reporting:** full container logs on failures
- **Test artifacts:** E2E logs uploaded per chunk and linked in the run summary

## Local Development vs CI

| Aspect           | Local Development     | CI Pipeline              |
| ---------------- | --------------------- | ------------------------ |
| **Code quality** | `pnpm run lint`       | `ci.yml`                 |
| **Quick Tests**  | `pnpm run test:quick` | `ci.yml` + pre-push hook |
| **Full Tests**   | `pnpm run test:full`  | `e2e-tests.yml` (manual) |
| **Environment**  | Local `.env` file     | Workflow `env` block     |
| **CF_API_KEY**   | Manual `.env` setup   | GitHub secret            |

## Troubleshooting

### Common Issues

#### "CF_API_KEY secret not found"

- Ensure the secret is named exactly `CF_API_KEY`
- Check that it's in the correct repository
- Verify the secret value is correct

#### "Container creation timeout" (E2E)

- Check Docker resource limits in GitHub Actions
- Verify modpack configurations are valid
- Look at test artifacts for detailed logs

#### "Modpack download failures" (E2E)

- Verify CF_API_KEY is valid and has proper permissions
- Check if CurseForge API is accessible
- Ensure modpack URLs in config files are correct

### Test Artifacts

Failed E2E runs upload artifacts containing:

- Container logs for each tested server
- Test execution logs
- Configuration files used

Download these from the GitHub Actions run page under "Artifacts".

## Cost Notes

The heavy part of testing is starting real servers (modpack downloads + boot
time). To keep CI minutes low:

- The fast suite (`ci.yml`) gates every push/PR in ~1–2 minutes
- The E2E suite is manual-only and chunks modpacks 2 per runner with
  `max-parallel: 2`
- No cross-run caching of Docker images or server data: pulls are explicit
  (`scripts/ci/pull-minecraft-images.sh`) and every E2E run starts from a
  clean data directory, which avoids stale-world false positives
