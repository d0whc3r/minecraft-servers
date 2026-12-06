#!/usr/bin/env bash
#
# common.sh - Common functions and utilities for Minecraft server management scripts
#
# Usage: source "$(dirname "$0")/common.sh"
#

# Ensure script exits on error (but allow arithmetic that evaluates to 0)
set -uo pipefail

# Location of this library and the repo it belongs to. Derived from BASH_SOURCE
# (not $(pwd)) so every script works from any working directory.
COMMON_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEFAULT_REPO_ROOT="$(cd "${COMMON_DIR}/.." && pwd)"

# ============================================================================
# COLOR CODES
# ============================================================================

export RED='\033[0;31m'
export GREEN='\033[0;32m'
export YELLOW='\033[1;33m'
export BLUE='\033[0;34m'
export CYAN='\033[0;36m'
export NC='\033[0m' # No Color

# ============================================================================
# OUTPUT FUNCTIONS
# ============================================================================

# Print error message to stderr
error() {
  echo -e "${RED}ERROR: $1${NC}" >&2
}

# Print success message
success() {
  echo -e "${GREEN}✓ $1${NC}"
}

# Print info message
info() {
  echo -e "$1"
}

# Print warning message
warning() {
  echo -e "${YELLOW}WARNING: $1${NC}" >&2
}

# Print debug message (only if DEBUG=true)
debug() {
  if [ "${DEBUG:-false}" = true ]; then
    echo -e "${CYAN}DEBUG: $1${NC}" >&2
  fi
}

# Aliases kept for the scripts that call the log_* naming (add-modpack.sh,
# health-check.sh, validate-config.sh)
log_error() { error "$1"; }
log_info() { info "$1"; }
log_success() { success "$1"; }

# ============================================================================
# VALIDATION FUNCTIONS
# ============================================================================

# Validate server name format
# Args: $1 - server name
# Returns: 0 if valid, 1 if invalid
validate_server_name() {
  local server_name="$1"

  if [[ ! "$server_name" =~ ^[a-z0-9-]+$ ]]; then
    error "Invalid server name format: $server_name"
    info "Server names must contain only lowercase letters, numbers, and hyphens" >&2
    return 1
  fi

  return 0
}

# Check if server configuration exists
# Args: $1 - server name
# Returns: 0 if exists, 1 if not
check_config_exists() {
  local server_name="$1"
  local config_file
  config_file="$(repo_root)/config/modpacks/${server_name}.env"

  if [ ! -f "$config_file" ]; then
    error "Configuration not found: $config_file"
    echo "" >&2
    echo "Available servers:" >&2
    list_available_servers | sed 's/^/  - /' >&2
    return 1
  fi

  return 0
}

# Check if Docker daemon is running
# Returns: 0 if running, 1 if not
check_docker_running() {
  if ! docker info > /dev/null 2>&1; then
    error "Docker daemon is not running"
    info "Please start Docker and try again" >&2
    return 1
  fi

  return 0
}

# Check if container exists
# Args: $1 - container name
# Returns: 0 if exists, 1 if not
container_exists() {
  local container_name="$1"
  grep -q "^${container_name}$" < <(docker ps -a --format '{{.Names}}')
}

# Check if container is running
# Args: $1 - container name
# Returns: 0 if running, 1 if not
container_running() {
  local container_name="$1"
  grep -q "^${container_name}$" < <(docker ps --format '{{.Names}}')
}

# ============================================================================
# CONFIRMATION FUNCTIONS
# ============================================================================

# Ask user for confirmation
# Args: $1 - prompt message
# Returns: 0 if confirmed, 1 if not
confirm() {
  local prompt="$1"
  local response

  read -p "$prompt (yes/no): " response
  [[ "$response" =~ ^[Yy][Ee]?[Ss]?$ ]]
}

# ============================================================================
# SERVER INFORMATION FUNCTIONS
# ============================================================================

# Root directory that holds the servers/ and backups/ data trees. Defaults to
# this repo's root (from the script location, so CWD does not matter); override
# (e.g. the e2e bats suite) to keep test worlds and downloads away from the
# directories used for real play.
servers_base_dir() {
  echo "${SERVERS_BASE_DIR:-$(repo_root)}"
}

# Directory holding the per-server .env configs
config_modpacks_dir() {
  echo "$(repo_root)/config/modpacks"
}

# List available servers (from config files)
list_available_servers() {
  local config_dir
  config_dir=$(config_modpacks_dir)
  if [ -d "$config_dir" ]; then
    local configs=("$config_dir"/*.env)
    if [ -e "${configs[0]}" ]; then
      for config in "${configs[@]}"; do
        basename "$config" .env
      done
    fi
  fi
}

# List running servers
list_running_servers() {
  local prefix="${CONTAINER_NAME_PREFIX:-mc-}"
  docker ps --filter "name=${prefix}" --format "{{.Names}}" 2> /dev/null | sed "s/^${prefix}//" || true
}

# Get container name from server name (CONTAINER_NAME_PREFIX keeps test
# containers separate from the real ones)
# Args: $1 - server name
# Returns: container name (stdout)
get_container_name() {
  local server_name="$1"
  echo "${CONTAINER_NAME_PREFIX:-mc-}${server_name}"
}

# Get human-readable uptime for a container (e.g. "3d 4h", "2h 15m", "8m")
# Args: $1 - container name
# Returns: uptime string (stdout)
get_container_uptime() {
  local container_name="$1"
  local started
  started=$(docker inspect --format='{{.State.StartedAt}}' "$container_name" 2> /dev/null || echo "")
  if [ -z "$started" ]; then
    echo "N/A"
    return 0
  fi

  local started_epoch now_epoch secs days hours mins
  started_epoch=$(date -d "$started" +%s 2> /dev/null || echo 0)
  now_epoch=$(date +%s)
  secs=$((now_epoch - started_epoch))
  [ "$secs" -lt 0 ] && secs=0
  days=$((secs / 86400))
  hours=$(((secs % 86400) / 3600))
  mins=$(((secs % 3600) / 60))

  if [ "$days" -gt 0 ]; then
    echo "${days}d ${hours}h"
  elif [ "$hours" -gt 0 ]; then
    echo "${hours}h ${mins}m"
  else
    echo "${mins}m"
  fi
}

# Get config file path from server name
# Args: $1 - server name
# Returns: config file path (stdout)
get_config_file() {
  local server_name="$1"
  echo "$(repo_root)/config/modpacks/${server_name}.env"
}

# Get data directory from server name
# Args: $1 - server name
# Returns: data directory path (stdout)
get_data_dir() {
  local server_name="$1"
  echo "$(servers_base_dir)/servers/${server_name}/data"
}

# Get mods directory from server name
# Args: $1 - server name
# Returns: mods directory path (stdout)
get_mods_dir() {
  local server_name="$1"
  echo "$(servers_base_dir)/servers/${server_name}/mods"
}

# Get backup directory from server name
# Args: $1 - server name
# Returns: backup directory path (stdout)
get_backup_dir() {
  local server_name="$1"
  echo "$(servers_base_dir)/backups/${server_name}"
}

# ============================================================================
# DOCKER COMPOSE HELPERS
# ============================================================================

# Repo root as the Docker daemon resolves it. On the host this is the checkout
# the scripts live in (independent of the current working directory); inside
# the panel container the checkout is mounted at /repo - a path that does not
# exist on the host - so the bind-mount sources handed to `docker compose` must
# come from MCPANEL_HOST_ROOT (set by the panel deployment) or the daemon
# rejects them with "mounts denied".
repo_root() {
  echo "${MCPANEL_HOST_ROOT:-$DEFAULT_REPO_ROOT}"
}

# Read a variable from an env file. Trims surrounding whitespace and strips
# one matching pair of surrounding quotes; values containing spaces or inner
# quotes pass through untouched. Empty when unset.
# Args: $1 - env file path, $2 - variable name
# Returns: value (stdout)
get_env_value() {
  local file="$1" key="$2" value
  value=$(grep -m1 "^${key}=" "$file" 2> /dev/null | cut -d= -f2- | tr -d '\r' || true)
  # Trim leading/trailing whitespace
  value="${value#"${value%%[![:space:]]*}"}"
  value="${value%"${value##*[![:space:]]}"}"
  # Strip one matching pair of surrounding quotes
  if [[ "$value" == \"*\" && ${#value} -ge 2 ]] || [[ "$value" == \'*\' && ${#value} -ge 2 ]]; then
    value="${value:1:${#value}-2}"
  fi
  echo "$value"
}

# Load the MC_ROUTER_* settings from the root .env with code defaults
load_router_settings() {
  local env_file
  env_file="$(repo_root)/.env"
  MC_ROUTER_DOMAIN="${MC_ROUTER_DOMAIN:-$(get_env_value "$env_file" MC_ROUTER_DOMAIN)}"
  MC_ROUTER_DOMAIN="${MC_ROUTER_DOMAIN:-mc.local}"
  MC_ROUTER_PORT="${MC_ROUTER_PORT:-$(get_env_value "$env_file" MC_ROUTER_PORT)}"
  MC_ROUTER_PORT="${MC_ROUTER_PORT:-25565}"
  MC_ROUTER_API_PORT="${MC_ROUTER_API_PORT:-$(get_env_value "$env_file" MC_ROUTER_API_PORT)}"
  MC_ROUTER_API_PORT="${MC_ROUTER_API_PORT:-8080}"
  MC_ROUTER_DOCKER_GID="${MC_ROUTER_DOCKER_GID:-$(get_env_value "$env_file" MC_ROUTER_DOCKER_GID)}"
  MC_ROUTER_DOCKER_GID="${MC_ROUTER_DOCKER_GID:-999}"
  export MC_ROUTER_DOMAIN MC_ROUTER_PORT MC_ROUTER_API_PORT MC_ROUTER_DOCKER_GID
}

# Hostname players use to reach a server through mc-router
# Args: $1 - server name (load_router_settings must have run)
# Returns: route hostname (stdout)
get_route_host() {
  echo "${1}.${MC_ROUTER_DOMAIN}"
}

# Check if the mc-router container is running
# Returns: 0 if running, 1 if not
router_running() {
  container_running "${ROUTER_CONTAINER_NAME:-minecraft-router}"
}

# Start mc-router (mandatory infrastructure: without it no server is
# reachable). Safe to call repeatedly.
# Returns: 0 on success or when already running, 1 on failure
ensure_router() {
  load_router_settings

  if router_running; then
    debug "mc-router already running"
    return 0
  fi

  ensure_network
  info "Starting mc-router (players connect via <server>.${MC_ROUTER_DOMAIN})..."
  docker compose -p "${ROUTER_PROJECT_NAME:-minecraft-router}" \
    -f "$(repo_root)/docker-compose.router.yml" up -d
}

# Container memory limit derived from the JVM heap in MEMORY (e.g. "8G"):
# heap + 35% for metaspace/off-heap/native + a small constant, so the cgroup
# kills long after the heap is exhausted instead of OOM-killing mid-save.
# Args: $1 - heap value like 4G / 2048M
# Returns: limit like "11264M" (stdout); empty when the input is not parseable
compute_container_memory() {
  local memory="$1"
  [[ "$memory" =~ ^([0-9]+)([GgMm])$ ]] || {
    echo ""
    return 0
  }
  local value=${BASH_REMATCH[1]} unit=${BASH_REMATCH[2]} mb
  case "$unit" in
    [Gg]) mb=$((value * 1024)) ;;
    [Mm]) mb=$value ;;
  esac
  echo "$((mb + mb * 35 / 100 + 256))M"
}

# Export every variable docker-compose.yml interpolates for one server.
# Args: $1 - server name
load_server_compose_env() {
  local server_name="$1"
  local config_file
  config_file=$(get_config_file "$server_name")

  # Load per-server values needed for docker compose substitution
  JAVA_VERSION=$(get_env_value "$config_file" JAVA_VERSION)
  MC_ROUTER_DEFAULT=$(get_env_value "$config_file" MC_ROUTER_DEFAULT)
  SERVER_NAME="$server_name"
  export JAVA_VERSION MC_ROUTER_DEFAULT SERVER_NAME

  # Router settings feed the mc-router.* labels in docker-compose.yml
  load_router_settings

  # Set dynamic environment variables for docker compose substitution
  CONTAINER_NAME="$(get_container_name "$server_name")"
  SERVER_DATA_DIR="$(get_data_dir "$server_name")"
  SERVER_MODS_DIR="$(get_mods_dir "$server_name")"
  SERVER_BACKUP_DIR="$(get_backup_dir "$server_name")"
  SERVER_CONFIG_FILE="$config_file"
  export CONTAINER_NAME SERVER_DATA_DIR SERVER_MODS_DIR SERVER_BACKUP_DIR SERVER_CONFIG_FILE
  # Memory guard: heap from the server config + overhead. DOCKER_MEM_LIMIT set
  # in the environment wins, so an operator can pin an exact value.
  export DOCKER_MEM_LIMIT="${DOCKER_MEM_LIMIT:-$(compute_container_memory "$(get_env_value "$config_file" MEMORY)")}"
}

# Start server using docker compose
# Args: $1 - server name
# Returns: 0 on success, 1 on failure
docker_compose_up() {
  local server_name="$1"

  load_server_compose_env "$server_name"

  debug "Starting server with docker compose -p ${CONTAINER_NAME}"
  # 9>&- keeps the server lock (FD 9) out of conmon: an inherited descriptor
  # would hold the lock while the server runs and block the next operation.
  docker compose -p "${CONTAINER_NAME}" -f "$(repo_root)/docker-compose.yml" up -d 2>&1 9>&-
}

# Stop server using docker compose
# Args: $1 - server name
# Returns: 0 on success, 1 on failure
docker_compose_down() {
  local server_name="$1"
  local project

  load_server_compose_env "$server_name"
  project="$CONTAINER_NAME"

  debug "Stopping server with docker compose -p ${project} down"
  docker compose -p "${project}" -f "$(repo_root)/docker-compose.yml" down -v 2>&1
}

# Container image a server uses. Prefer the image of the existing container so
# a config edit cannot make a backup or restore pull a different tag.
# Args: $1 - server name
get_server_image() {
  local server_name="$1" image config_file java_version
  image=$(docker inspect --format '{{.Config.Image}}' "$(get_container_name "$server_name")" 2> /dev/null || true)
  if [[ -n "$image" ]]; then
    echo "$image"
    return 0
  fi
  config_file=$(get_config_file "$server_name")
  java_version=$(get_env_value "$config_file" JAVA_VERSION)
  echo "itzg/minecraft-server:${java_version:-latest}"
}

# Archive a server data directory to a gzipped tar file. tar runs inside a
# throwaway container as root: the server files belong to the container user
# and some are mode 600, so the host user cannot read them. The stream goes to
# the host shell, which keeps the archive owned by whoever runs the script.
# Entries keep the "data/..." layout that restore expects.
# Args: $1 - server name, $2 - output archive path
archive_server_data() {
  local server_name="$1" output="$2"
  local data_dir image
  data_dir=$(get_data_dir "$server_name")
  image=$(get_server_image "$server_name")
  docker run --rm --user 0 --entrypoint tar \
    -v "$(dirname "$data_dir"):/work:ro" \
    "$image" czf - -C /work data > "$output" 9>&-
}

# Replace a server data directory with the contents of a backup archive. tar
# and chown run inside a throwaway container as root, so container-owned files
# are replaced and the restored files go back to UID 1000. The archive is
# unpacked beside the live directory first: the swap only happens after a
# clean extraction.
# Args: $1 - server name, $2 - backup archive path
extract_server_data() {
  local server_name="$1" archive="$2"
  local work_dir image
  work_dir=$(dirname "$(get_data_dir "$server_name")")
  image=$(get_server_image "$server_name")
  docker run --rm -i --user 0 --entrypoint sh \
    -v "$work_dir:/work" \
    "$image" -c '
      set -eu
      tmp="/work/.restore-$$"
      old="/work/.data-old-$$"
      rm -rf "$tmp" "$old"
      mkdir -p "$tmp"
      if ! tar xzf - -C "$tmp"; then
        rm -rf "$tmp"
        echo "failed to extract archive" >&2
        exit 1
      fi
      if [ ! -d "$tmp/data" ]; then
        rm -rf "$tmp"
        echo "archive has no data/ directory" >&2
        exit 1
      fi
      if [ -e /work/data ]; then
        mv /work/data "$old"
      fi
      if ! mv "$tmp/data" /work/data; then
        if [ -e "$old" ]; then
          mv "$old" /work/data
        fi
        rm -rf "$tmp"
        echo "failed to move restored data into place" >&2
        exit 1
      fi
      rmdir "$tmp"
      rm -rf "$old"
      chown -R 1000:1000 /work/data
    ' < "$archive" 9>&-
}

# Restart server using docker compose
# Args: $1 - server name
# Returns: 0 on success, 1 on failure
docker_compose_restart() {
  local server_name="$1"

  load_server_compose_env "$server_name"

  debug "Restarting server with docker compose -p ${CONTAINER_NAME} restart"
  docker compose -p "${CONTAINER_NAME}" -f "$(repo_root)/docker-compose.yml" restart 2>&1 9>&-
}

# Serialize per-server operations (start/stop/backup/restore) so two racing
# invocations cannot interleave a stop/tar/start and archive a mid-write
# world. Takes a whole-script advisory lock on FD 9; non-blocking: a second
# concurrent operation on the same server fails fast instead of queueing
# behind an unknown-length wait.
# Args: $1 - server name, $2 - operation name for the error message
# Returns: 0 when the lock was acquired, 1 when busy
_SERVER_LOCK_DIRS=()

_release_server_locks() {
  local d
  for d in "${_SERVER_LOCK_DIRS[@]+"${_SERVER_LOCK_DIRS[@]}"}"; do
    rm -rf "$d"
  done
}

_process_start_time() {
  local pid="$1"
  LC_ALL=C ps -o lstart= -p "$pid" 2> /dev/null | sed 's/^[[:space:]]*//;s/[[:space:]]*$//'
}

_lock_dir_is_stale() {
  local lock_path="$1"
  local holder_pid="" holder_lstart="" current_lstart=""
  if [ -f "${lock_path}/pid" ]; then
    holder_pid="$(cat "${lock_path}/pid" 2> /dev/null || true)"
  fi
  if [ -z "$holder_pid" ]; then
    # Brief grace window in case the holder is between mkdir and writing pid.
    sleep 0.2
    if [ -f "${lock_path}/pid" ]; then
      holder_pid="$(cat "${lock_path}/pid" 2> /dev/null || true)"
    fi
  fi
  if [ -z "$holder_pid" ]; then
    return 0
  fi
  if ! kill -0 "$holder_pid" 2> /dev/null; then
    return 0
  fi
  if [ -f "${lock_path}/lstart" ]; then
    holder_lstart="$(cat "${lock_path}/lstart" 2> /dev/null || true)"
    current_lstart="$(_process_start_time "$holder_pid")"
    if [ -n "$holder_lstart" ] && [ -n "$current_lstart" ] && [ "$holder_lstart" != "$current_lstart" ]; then
      return 0
    fi
  fi
  return 1
}

acquire_server_lock() {
  local server_name="$1" operation="${2:-operation}"
  local lock_dir="${TMPDIR:-/tmp}/minecraft-servers-locks"
  local lock_file="${lock_dir}/${server_name}.lock"

  mkdir -p "$lock_dir" 2> /dev/null || true

  if command -v flock > /dev/null 2>&1; then
    if ! exec 9> "$lock_file"; then
      error "Cannot open lock file: $lock_file"
      return 1
    fi
    if ! flock -n 9; then
      error "Another $operation for '$server_name' is already running (lock: $lock_file)"
      return 1
    fi
    return 0
  fi

  # Fallback when flock is unavailable (e.g. macOS without util-linux):
  # mkdir is atomic on POSIX filesystems; record PID + process start time so
  # stale locks from crashes or PID reuse after a reboot recover automatically.
  local lock_path="${lock_file}.d"
  if ! mkdir "$lock_path" 2> /dev/null; then
    if _lock_dir_is_stale "$lock_path"; then
      rm -rf "$lock_path"
      if ! mkdir "$lock_path" 2> /dev/null; then
        error "Another $operation for '$server_name' is already running (lock: $lock_path)"
        return 1
      fi
    else
      error "Another $operation for '$server_name' is already running (lock: $lock_path)"
      return 1
    fi
  fi

  local start_time=""
  start_time="$(_process_start_time "$$")"
  [ -n "$start_time" ] && printf '%s\n' "$start_time" > "${lock_path}/lstart"
  printf '%s\n' "$$" > "${lock_path}/pid"
  _SERVER_LOCK_DIRS+=("$lock_path")
  trap '_release_server_locks' EXIT
  return 0
}

# ============================================================================
# PRUNE OPERATIONS
# ============================================================================

# Prune server runtime data (data only, preserves config and backups)
# Args: $1 - server name
# Returns: 0 on success, 1 on failure
prune_server_data() {
  local server_name="$1"
  local data_dir

  data_dir=$(get_data_dir "$server_name")

  debug "Pruning server data for: $server_name"

  # Remove data directory only (preserve backups)
  if remove_directory "$data_dir"; then
    debug "Removed data directory: $data_dir"
  fi

  # Always return success - not an error if directory didn't exist
  return 0
}

# Ensure directory exists
# Args: $1 - directory path
ensure_directory() {
  local dir="$1"
  if [ ! -d "$dir" ]; then
    debug "Creating directory: $dir"
    mkdir -p "$dir"
  fi
}

# Remove directory safely (with confirmation if not empty)
# Args: $1 - directory path
# Returns: 0 on success, 1 on failure
remove_directory() {
  local dir="$1"

  if [ ! -d "$dir" ]; then
    warning "Directory does not exist: $dir"
    return 1
  fi

  debug "Removing directory: $dir"
  rm -rf "$dir"
  return 0
}

# Remove file safely
# Args: $1 - file path
# Returns: 0 on success, 1 on failure
remove_file() {
  local file="$1"

  if [ ! -f "$file" ]; then
    warning "File does not exist: $file"
    return 1
  fi

  debug "Removing file: $file"
  rm -f "$file"
  return 0
}

# ============================================================================
# NETWORK HELPERS
# ============================================================================

# Ensure the shared Docker network exists (the one fixed name both compose
# files reference)
ensure_network() {
  local network_name="minecraft-network"

  if ! docker network inspect "$network_name" &> /dev/null; then
    debug "Creating Docker network: $network_name"
    docker network create "$network_name" &> /dev/null
  fi
}

# Check if a port is open/listening
# Args: $1 - port number
# Returns: 0 if port is open, 1 if closed
check_port_open() {
  local port="$1"

  # Use timeout to avoid hanging
  if timeout 5 bash -c "</dev/tcp/localhost/$port" 2> /dev/null; then
    return 0
  else
    return 1
  fi
}

# ============================================================================
# INITIALIZATION
# ============================================================================

# This section runs when the script is sourced
debug "common.sh loaded"
