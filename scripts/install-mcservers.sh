#!/bin/sh

set -eu

release_root=https://github.com/d0whc3r/minecraft-servers/releases

fail() {
  printf 'mcservers installer: %s\n' "$*" >&2
  exit 1
}

download() {
  curl --fail --silent --show-error --location --proto '=https' --proto-redir '=https' \
    --connect-timeout 10 --max-time 120 --retry 2 --output "$2" "$1"
}

cleanup() {
  command rm -f "$temporary/$asset" "$temporary/SHA256SUMS" "$temporary/mcservers-version.txt"
  rmdir "$temporary"
}

main() {
  version=
  bin_dir=
  while [ "$#" -gt 0 ]; do
    case "$1" in
      --version | --bin-dir)
        [ "$#" -ge 2 ] && [ -n "$2" ] || fail "$1 needs a value"
        case "$1" in
          --version) version=$2 ;;
          --bin-dir) bin_dir=$2 ;;
        esac
        shift 2
        ;;
      -h | --help)
        printf 'Usage: sh install-mcservers.sh [--version vX.Y.Z] [--bin-dir DIR]\n'
        return
        ;;
      *) fail "unknown option: $1" ;;
    esac
  done

  case "$(uname -s)" in
    Linux) platform=linux ;;
    Darwin) platform=darwin ;;
    MINGW* | MSYS* | CYGWIN*) fail 'download the native Windows .exe from GitHub Releases instead' ;;
    *) fail 'this installer supports macOS and Linux' ;;
  esac
  case "$(uname -m)" in
    x86_64 | amd64) arch=amd64 ;;
    arm64 | aarch64) arch=arm64 ;;
    *) fail 'this installer supports x86-64 and ARM64' ;;
  esac
  asset=mcservers-$platform-$arch

  command -v curl > /dev/null 2>&1 || fail 'curl is required'
  if command -v sha256sum > /dev/null 2>&1; then
    hash() { sha256sum; }
  elif command -v shasum > /dev/null 2>&1; then
    hash() { shasum -a 256; }
  else
    fail 'sha256sum or shasum is required'
  fi

  bin_dir=${bin_dir:-${HOME:?Set HOME or pass --bin-dir}/.local/bin}
  case "$bin_dir" in /*) ;; *) bin_dir=./$bin_dir ;; esac
  mkdir -p "$bin_dir"
  bin_dir=$(cd "$bin_dir" && pwd -P)
  [ ! -d "$bin_dir/mcservers" ] || fail "$bin_dir/mcservers is a directory"
  temporary=$(mktemp -d "$bin_dir/.mcservers.XXXXXX")
  trap cleanup 0
  trap 'exit 129' HUP
  trap 'exit 130' INT
  trap 'exit 143' TERM

  if [ -z "$version" ]; then
    download "$release_root/latest/download/mcservers-version.txt" "$temporary/mcservers-version.txt" ||
      fail 'could not resolve the latest stable release'
    version=$(cat "$temporary/mcservers-version.txt")
  fi
  case "$version" in *[!0-9A-Za-z.-]*) fail "invalid release version: $version" ;; esac
  printf '%s\n' "$version" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$' ||
    fail "invalid release version: $version"

  release=$release_root/download/$version
  download "$release/SHA256SUMS" "$temporary/SHA256SUMS" || fail "could not download checksums for $version"
  expected=$(awk -v asset="$asset" '
    $2 == asset || $2 == "*" asset { if (seen++) exit 2; print $1 }
    END { if (!seen) exit 1 }
  ' "$temporary/SHA256SUMS") || fail "expected exactly one checksum for $asset"
  case "$expected" in *[!0-9a-f]*) fail "invalid SHA-256 for $asset" ;; esac
  [ "${#expected}" -eq 64 ] || fail "invalid SHA-256 for $asset"

  download "$release/$asset" "$temporary/$asset" || fail "could not download $asset for $version"
  actual=$(hash < "$temporary/$asset") || fail "could not compute SHA-256 for $asset"
  [ "${actual%% *}" = "$expected" ] || fail "SHA-256 mismatch for $asset"

  chmod 0755 "$temporary/$asset"
  mv -f "$temporary/$asset" "$bin_dir/mcservers"
  printf 'Installed mcservers %s to %s/mcservers\n' "$version" "$bin_dir"
  case ":${PATH:-}:" in
    *":$bin_dir:"*) ;;
    *) printf 'Add %s to your PATH or run the executable using its full path.\n' "$bin_dir" ;;
  esac
}

# Keep the call last so a truncated download cannot start an installation.
main "$@"
