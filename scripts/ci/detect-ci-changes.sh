#!/usr/bin/env bash
# Select the CI jobs that a push or pull request needs, into $GITHUB_OUTPUT as
# "go=", "helm=", "scripts=", "web=", and "panel=" lines (true or false).
#
# Every job is selected when there is no previous commit (first push or
# workflow_dispatch), when BEFORE is not in the history (force push), or when
# the CI definition itself changed.
#
# Env:
#   BEFORE         - base/previous commit sha (empty or all-zeros when unavailable)
#   SHA            - current/head commit sha
#   GITHUB_OUTPUT  - GitHub Actions step output file (stdout when unset)
#
# Runs inside .github/workflows/ci.yml.

set -euo pipefail

paths_for() {
  case "$1" in
    go) echo '*.go go.mod go.sum cmd internal apps/tui config/modpacks docker-compose.yml docker-compose.router.yml docker-compose.panel.yml .goreleaser.yaml' ;;
    helm) echo 'charts Makefile scripts/ci/detect-changed-charts.sh' ;;
    scripts) echo 'scripts .github' ;;
    web) echo 'apps/site apps/docs apps/web packages docs config/modpacks charts package.json pnpm-lock.yaml pnpm-workspace.yaml .github/actions/setup-deps' ;;
    panel) echo 'apps/web packages package.json pnpm-lock.yaml pnpm-workspace.yaml' ;;
  esac
}

out="${GITHUB_OUTPUT:-/dev/stdout}"
sha="${SHA:-HEAD}"

select_all=false
if [ -z "${BEFORE:-}" ] || [ "$BEFORE" = "0000000000000000000000000000000000000000" ] \
  || ! git cat-file -e "$BEFORE^{commit}" 2> /dev/null; then
  select_all=true
elif [ -n "$(git diff --name-only "$BEFORE...$sha" -- .github/workflows/ci.yml scripts/ci/detect-ci-changes.sh)" ]; then
  select_all=true
fi

for job in go helm scripts web panel; do
  changed=true
  if [ "$select_all" = false ]; then
    read -r -a pathspecs <<< "$(paths_for "$job")"
    if [ -z "$(git diff --name-only "$BEFORE...$sha" -- "${pathspecs[@]}")" ]; then
      changed=false
    fi
  fi
  echo "$job=$changed" >> "$out"
done
