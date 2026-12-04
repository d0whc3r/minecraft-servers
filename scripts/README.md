# Scripts Directory

> **Deprecated:** Standalone Bash management scripts (`tui.sh`, `add-modpack.sh`, `list-servers.sh`, `health-check.sh`, `start-all.sh`, `stop-all.sh`, `validate-config.sh`, `auto-restart.sh`, `diagnose-failed-servers.sh`, `analyze-java-versions.sh`) have been deprecated and removed in favor of the unified `mcservers` Go CLI ([docs/STANDALONE.md](../docs/STANDALONE.md)).

## Remaining scripts

- **`install-mcservers.sh`**: Cross-platform `curl | sh` installer and uninstaller (`--uninstall`, `--no-completion`, `--version`, `--bin-dir`) for the `mcservers` Go CLI.
- **`ci/`**: Internal GitHub Actions and release verification helpers.
- **`k8s-*.sh` and `k8s-jobs/`**: Kubernetes Helm installation, ConfigMap sync, and backup/restore job helpers ([docs/KUBERNETES.md](../docs/KUBERNETES.md)).
- **`common.sh`, `router.sh`, `start-server.sh`, `stop-server.sh`, `restart-server.sh`, `backup.sh`, `restore.sh`**: Internal runtime helpers retained exclusively for the containerized Docker web panel backend (`apps/web/src/lib/actions.ts`) and Bats validation tests. End users should use `mcservers` instead.
