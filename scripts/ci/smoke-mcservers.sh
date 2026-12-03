#!/usr/bin/env bash

set -euo pipefail

if [[ $# -ne 1 || ! -x "$1" ]]; then
  printf 'Usage: %s PATH_TO_MCSERVERS_EXECUTABLE\n' "$0" >&2
  exit 1
fi

binary=$(cd -- "$(dirname -- "$1")" && pwd -P)/$(basename -- "$1")
test_dir=$(mktemp -d "${TMPDIR:-/tmp}/mcservers-smoke.XXXXXX")
workspace="$test_dir/Server workspace"
project=

cleanup() {
  local result=$?
  if [[ -n "$project" ]]; then
    if ((result != 0)); then
      docker logs --tail 120 "$project-server-vanilla" >&2 || true
      docker logs --tail 120 "$project-router" >&2 || true
    fi
    docker rm -f "$project-server-vanilla" "$project-router" > /dev/null 2>&1 || true
    docker network rm "$project" > /dev/null 2>&1 || true
  fi
  command rm -f -r -- "$test_dir" || printf 'Could not remove %s\n' "$test_dir" >&2
  exit "$result"
}
trap cleanup EXIT

mcservers() {
  "$binary" --dir "$workspace" "$@"
}

wait_for_health() {
  local deadline=$((SECONDS + 360)) state
  while ((SECONDS < deadline)); do
    state=$(docker inspect --format '{{.State.Status}} {{.State.Health.Status}}' "$project-server-vanilla")
    case "$state" in
      'running healthy') return 0 ;;
      'exited '* | 'dead '*) break ;;
    esac
    sleep 3
  done
  printf 'Vanilla did not become healthy. Last observed state: %s\n' "$state" >&2
  return 1
}

wait_for_route() {
  local deadline=$((SECONDS + 30)) api_port routes
  api_port=$(docker port "$project-router" 8080/tcp)
  while ((SECONDS < deadline)); do
    routes=$(curl --fail --silent --max-time 3 "http://$api_port/routes") || routes=
    if [[ "$routes" == *vanilla.localhost* ]]; then
      return 0
    fi
    sleep 2
  done
  printf 'Router did not discover the vanilla.localhost backend.\n' >&2
  return 1
}

cd "$test_dir"
mcservers doctor
mcservers init --accept-eula
project=$(jq -er '.project | select(test("^mcservers-[0-9a-f]{12}$"))' "$workspace/.mcservers/workspace.json")
mcservers create vanilla official:vanilla
mcservers start vanilla
wait_for_health
wait_for_route
mcservers status vanilla
docker exec "$project-server-vanilla" sh -ec 'test -s /data/world/level.dat; printf persisted > /data/world/.mcservers-smoke'

mcservers restart vanilla
wait_for_health
[[ $(docker exec "$project-server-vanilla" cat /data/world/.mcservers-smoke) == persisted ]]

mcservers stop vanilla
[[ $(docker inspect --format '{{.State.Status}}' "$project-server-vanilla") == exited ]]
mcservers start vanilla
wait_for_health
[[ $(docker exec "$project-server-vanilla" cat /data/world/.mcservers-smoke) == persisted ]]
mcservers stop vanilla

printf 'Standalone Docker smoke test passed, including hostname routing and world persistence.\n'
