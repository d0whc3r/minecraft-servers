#!/usr/bin/env bats
# Test Suite: Fast script and configuration validation
#
# Every case here runs in seconds and needs no running Docker daemon (the
# only Docker usage, US1-TC008, renders the compose files with the CLI and
# starts nothing). This is the suite CI runs on every push/PR; the slow
# end-to-end startup test lives in server-startup.bats.

setup() {
    # Scripts and configs are referenced relative to the project root
    cd "$(dirname "$BATS_TEST_DIRNAME")/.."
}

# Read VAR from a modpack .env file (empty if unset; quotes stripped)
config_value() {
    grep -m1 "^$2=" "$1" | cut -d= -f2- | tr -d '"' || true
}

# Test Case: US1-TC001 - every management and CI script parses without
# syntax errors (syntax check only: no script is executed)
@test "US1-TC001: Script syntax validation" {
    local failed=""
    local error_output

    for script in scripts/*.sh scripts/ci/*.sh scripts/k8s-jobs/*.sh; do
        if error_output=$(bash -n "$script" 2>&1); then
            echo "✓ $script"
        else
            echo "✗ $script"
            echo "$error_output" | sed 's/^/    /' >&2
            failed+="$script "
        fi
    done

    [ -z "$failed" ] || fail "Syntax errors in: $failed"
}

# Test Case: US1-TC002 - configs satisfy the invariants the runtime depends on:
# supported TYPE, parseable MEMORY/VERSION, and a SERVER_NAME that agrees with
# the file name the container will be named after. There are no published
# ports: players connect via mc-router routes, and RCON stays in the container.
@test "US1-TC002: All modpack configurations are valid" {
    local invalid=""
    local names=""

    for config in config/modpacks/*.env; do
        if [ ! -f "$config" ]; then
            skip "No modpack configs found"
        fi

        local name type version memory server_name
        name=$(basename "$config" .env)
        type=$(config_value "$config" TYPE)
        version=$(config_value "$config" VERSION)
        memory=$(config_value "$config" MEMORY)
        server_name=$(config_value "$config" SERVER_NAME)

        echo "Validating config: $name"

        # TYPE must be one the itzg/minecraft-server image setup supports
        case "$type" in
            VANILLA | PAPER | FORGE | FABRIC | AUTO_CURSEFORGE | MODRINTH | GTNH) ;;
            *)
                invalid+="$name: unsupported TYPE '$type'"
            ;;
        esac

        # MEMORY drives the container memory limit; must be like 4G or 4096M
        if ! [[ "$memory" =~ ^[0-9]+[GgMm]$ ]]; then
            invalid+="$name: invalid MEMORY '$memory'"
        fi

        # VERSION is optional for AUTO_CURSEFORGE (the modpack pins its own
        # version, e.g. menagerie.env), required otherwise; if present it must
        # be a real version number
        if [ "$type" != "AUTO_CURSEFORGE" ] && [ -z "$version" ]; then
            invalid+="$name: missing VERSION"
        fi
        if [ -n "$version" ] && [ "$version" != "LATEST" ] && ! [[ "$version" =~ ^[0-9]+(\.[0-9]+)+$ ]]; then
            invalid+="$name: invalid VERSION '$version'"
        fi

        # Container name comes from the file name, so SERVER_NAME must agree;
        # it also builds the player route <SERVER_NAME>.<MC_ROUTER_DOMAIN>
        if [ "$server_name" != "$name" ]; then
            invalid+="$name: SERVER_NAME '$server_name' does not match file name"
        fi
        names+="$server_name"$'\n'

        # No server may still carry the removed port variables
        if grep -q "^SERVER_PORT=" "$config"; then
            invalid+="$name: SERVER_PORT is removed (traffic routes via mc-router)"
        fi
        if grep -q "^RCON_PORT=" "$config"; then
            invalid+="$name: RCON_PORT is removed (RCON stays on 25575 in the container)"
        fi

        # Type-specific required variables
        if [ "$type" = "AUTO_CURSEFORGE" ] && ! grep -q "^CF_PAGE_URL=" "$config"; then
            invalid+="$name: CF_PAGE_URL required for AUTO_CURSEFORGE"
        fi
        if [ "$type" = "MODRINTH" ] && ! grep -q "^MODRINTH_MODPACK=" "$config"; then
            invalid+="$name: MODRINTH_MODPACK required for MODRINTH"
        fi
        if [ "$type" = "GTNH" ] && [ -z "$(config_value "$config" GTNH_PACK_VERSION)" ]; then
            invalid+="$name: GTNH_PACK_VERSION required for GTNH"
        fi
    done

    local duplicate_names
    duplicate_names=$(printf '%s' "$names" | sort | uniq -d | tr '\n' ' ')
    [ -z "$duplicate_names" ] || invalid+="$'\n'duplicate SERVER_NAME values: $duplicate_names"

    [ -z "$invalid" ] || fail "Invalid configurations:$'\n'$invalid"
}

# Test Case: US1-TC003 - invalid inputs fail fast with the exit codes documented
# in the header of scripts/start-server.sh
@test "US1-TC003: Invalid inputs are rejected with documented exit codes" {
    # Malformed server name -> exit 2 (invalid arguments)
    run ./scripts/start-server.sh 'Invalid_Name'
    [ "$status" -eq 2 ]
    [[ "$output" == *"Invalid server name format"* ]]

    # Well-formed name with no config file -> exit 3 (configuration not found)
    run ./scripts/start-server.sh 'nonexistent-modpack'
    [ "$status" -eq 3 ]
    [[ "$output" == *"Configuration not found"* ]]

    # The failure must tell the operator which servers do exist
    [[ "$output" == *"Available servers"* ]]
}

# Test Case: US1-TC004 - scripts are executable, and running the entry point
# without arguments prints usage guidance instead of failing silently
@test "US1-TC004: Scripts are executable and usage is accessible" {
    for script in scripts/*.sh scripts/ci/*.sh scripts/k8s-jobs/*.sh; do
        [ -x "$script" ] || fail "Script is not executable: $script"
    done

    run ./scripts/start-server.sh
    [ "$status" -eq 2 ]
    [[ "$output" == *"Missing server name argument"* ]]
    [[ "$output" == *"Usage:"* ]]
    [[ "$output" == *"Available servers"* ]]
}

# Test Case: US1-TC005 - the project's own server detection (list_available_servers
# in common.sh) lists exactly the modpacks present on disk
@test "US1-TC005: Dynamic modpack detection lists every configured modpack" {
    local detected expected
    detected=$(bash -c 'source scripts/common.sh && list_available_servers' | sort)
    expected=$(find config/modpacks -name '*.env' -type f -exec basename {} .env \; | sort)

    [ -n "$detected" ] || fail "list_available_servers returned no servers"
    [ "$detected" = "$expected" ] || fail "Detection mismatch. Detected: $(echo "$detected" | tr '\n' ' ') Expected: $(echo "$expected" | tr '\n' ' ')"

    echo "Detected $(wc -l <<<"$detected") modpacks"
}

# Test Case: US1-TC006 - extracted names pass the same validation the scripts
# apply (validate_server_name) and resolve to an existing config through the
# same lookup (check_config_exists)
@test "US1-TC006: Extracted modpack names are valid and resolvable" {
    run bash -c '
        source scripts/common.sh
        failed=0
        for name in $(list_available_servers); do
            if validate_server_name "$name" >/dev/null 2>&1 && check_config_exists "$name" >/dev/null 2>&1; then
                echo "OK $name"
            else
                echo "FAILED $name"
                failed=1
            fi
        done
        exit "$failed"
    '
    [ "$status" -eq 0 ]
    [[ "$output" == *"OK "* ]] || fail "No modpack names were extracted"
}

# Test Case: US1-TC008 - the compose files render the router-only wiring: the
# router stack parses on its own, servers announce their mc-router route label
# and publish nothing but their loopback RCON port
@test "US1-TC008: compose files announce routes and keep ports internal" {
    command -v docker > /dev/null 2>&1 || skip "docker CLI not available"
    if [ ! -f .env ]; then
        skip ".env not present (CI prepare step creates it)"
    fi

    # Router stack must be a valid compose file on its own
    run docker compose -p router-test -f docker-compose.router.yml config --quiet
    [ "$status" -eq 0 ] || fail "docker-compose.router.yml is invalid: $output"

    # The legacy published-ports override must be gone
    [ ! -f docker-compose.published-ports.yml ] || fail "legacy docker-compose.published-ports.yml still present"

    # Server stack: route label built from SERVER_NAME + MC_ROUTER_DOMAIN and
    # no published port at all (RCON is reached with docker exec rcon-cli)
    local out
    out=$(SERVER_NAME=vanilla MC_ROUTER_DOMAIN=test.local \
        SERVER_CONFIG_FILE=config/modpacks/vanilla.env \
        docker compose -p server-test -f docker-compose.yml config 2>/dev/null)
    [[ "$out" == *"mc-router.host: vanilla.test.local"* ]] || fail "route label missing"
    local published_count
    published_count=$(grep -c 'published:' <<< "$out" || true)
    [ "$published_count" -eq 0 ] || fail "expected no published ports, found $published_count"
}

# Test Case: US1-TC009 - router.sh rejects bad subcommands before touching
# Docker and documents its interface through usage output
@test "US1-TC009: router.sh validates arguments without Docker" {
    run ./scripts/router.sh
    [ "$status" -eq 2 ]
    [[ "$output" == *"Usage:"* ]]

    run ./scripts/router.sh bogus-command
    [ "$status" -eq 2 ]
    [[ "$output" == *"Unknown command"* ]]

    run ./scripts/router.sh --help
    [ "$status" -eq 0 ]
    [[ "$output" == *"start|stop|restart|status|routes|logs"* ]]
}

# Test Case: US1-TC010 - common.sh exposes every function the management
# scripts call. Several scripts (add-modpack.sh, health-check.sh,
# validate-config.sh, list-servers.sh) previously called log_* and
# get_container_uptime without them existing anywhere, crashing at runtime
@test "US1-TC010: common.sh provides all cross-script helper functions" {
    local missing=""
    local fn
    for fn in error info success warning debug log_error log_info log_success \
        validate_server_name check_config_exists check_docker_running \
        container_exists container_running list_available_servers \
        get_container_name get_config_file get_container_uptime \
        get_env_value load_router_settings get_route_host router_running \
        ensure_router check_port_open \
        ensure_network; do
        if ! bash -c "source scripts/common.sh && declare -F '$fn' > /dev/null"; then
            missing+="$fn "
        fi
    done
    [ -z "$missing" ] || fail "Missing functions in common.sh: $missing"
}

# Test Case: US1-TC011 - acquire_server_lock mkdir fallback recovers stale locks
# (dead PID, reused PID with mismatched start time, or missing pid file) while
# still rejecting an active holder.
@test "US1-TC011: acquire_server_lock mkdir fallback recovers stale locks and blocks active holder" {
    local tmpdir
    tmpdir="$(mktemp -d)"
    local lock_path="${tmpdir}/minecraft-servers-locks/demo.lock.d"

    # 1. Missing pid file (process died right after mkdir) -> recovered
    mkdir -p "$lock_path"
    run bash -c '
        export TMPDIR="$1"
        command() { if [ "$1" = "-v" ] && [ "$2" = "flock" ]; then return 1; fi; builtin command "$@"; }
        source scripts/common.sh
        acquire_server_lock demo start
    ' _ "$tmpdir"
    [ "$status" -eq 0 ] || { echo "expected empty lock dir to recover: $output" >&2; return 1; }

    # 2. Dead PID -> recovered
    mkdir -p "$lock_path"
    printf '9999999\n' > "${lock_path}/pid"
    run bash -c '
        export TMPDIR="$1"
        command() { if [ "$1" = "-v" ] && [ "$2" = "flock" ]; then return 1; fi; builtin command "$@"; }
        source scripts/common.sh
        acquire_server_lock demo start
    ' _ "$tmpdir"
    [ "$status" -eq 0 ] || { echo "expected dead pid lock to recover: $output" >&2; return 1; }

    # 3. Reused PID (live PID but different lstart, e.g. after reboot) -> recovered
    sleep 30 &
    local live_pid=$!
    mkdir -p "$lock_path"
    printf 'Mon Jan  1 00:00:00 1970\n' > "${lock_path}/lstart"
    printf '%s\n' "$live_pid" > "${lock_path}/pid"
    run bash -c '
        export TMPDIR="$1"
        command() { if [ "$1" = "-v" ] && [ "$2" = "flock" ]; then return 1; fi; builtin command "$@"; }
        source scripts/common.sh
        acquire_server_lock demo start
    ' _ "$tmpdir"
    [ "$status" -eq 0 ] || { kill "$live_pid" 2>/dev/null || true; echo "expected reused pid lock to recover: $output" >&2; return 1; }

    # 4. Active holder (live PID with matching lstart) -> rejected
    mkdir -p "$lock_path"
    LC_ALL=C ps -o lstart= -p "$live_pid" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//' > "${lock_path}/lstart"
    printf '%s\n' "$live_pid" > "${lock_path}/pid"
    run bash -c '
        export TMPDIR="$1"
        command() { if [ "$1" = "-v" ] && [ "$2" = "flock" ]; then return 1; fi; builtin command "$@"; }
        source scripts/common.sh
        acquire_server_lock demo start
    ' _ "$tmpdir"
    kill "$live_pid" 2>/dev/null || true
    wait "$live_pid" 2>/dev/null || true
    rm -rf "$tmpdir"
    [ "$status" -ne 0 ] || { echo "expected active holder to block second acquire" >&2; return 1; }
    [[ "$output" == *"already running"* ]] || { echo "unexpected error output: $output" >&2; return 1; }
}
