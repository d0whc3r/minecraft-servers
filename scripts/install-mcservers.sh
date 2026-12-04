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
  if [ -n "${temporary:-}" ]; then
    command rm -f "$temporary/$asset" "$temporary/SHA256SUMS" "$temporary/mcservers-version.txt"
    rmdir "$temporary" 2> /dev/null || true
  fi
}

strip_managed_completion_block() {
  rc_file=$1
  [ -f "$rc_file" ] || return 0
  grep -Fq '# >>> mcservers completion >>>' "$rc_file" || return 0
  rc_tmp="${rc_file}.mcservers-tmp.$$"
  awk '
    $0 == "# >>> mcservers completion >>>" { skip = 1; next }
    $0 == "# <<< mcservers completion <<<" { skip = 0; next }
    !skip { print }
  ' "$rc_file" > "$rc_tmp" && mv -f "$rc_tmp" "$rc_file"
  command rm -f "$rc_tmp"
}

uninstall_mcservers() {
  target_bin_dir=$1
  target_bin="$target_bin_dir/mcservers"

  if [ -x "$target_bin" ]; then
    if "$target_bin" uninstall 2> /dev/null; then
      return 0
    fi
  fi

  if [ -e "$target_bin" ] || [ -L "$target_bin" ]; then
    [ ! -d "$target_bin" ] || fail "$target_bin is a directory"
    command rm -f "$target_bin"
    printf 'Removed binary: %s\n' "$target_bin"
  fi

  if [ -n "${HOME:-}" ]; then
    command rm -f \
      "$HOME/.local/share/mcservers/completions/mcservers.zsh" \
      "$HOME/.local/share/mcservers/completions/mcservers.bash" \
      "$HOME/.config/fish/completions/mcservers.fish"
    rmdir "$HOME/.local/share/mcservers/completions" 2> /dev/null || true
    rmdir "$HOME/.local/share/mcservers" 2> /dev/null || true
    strip_managed_completion_block "$HOME/.zshrc"
    strip_managed_completion_block "$HOME/.bashrc"
    strip_managed_completion_block "$HOME/.bash_profile"
    if [ -n "${ZDOTDIR:-}" ] && [ "$ZDOTDIR" != "$HOME" ]; then
      strip_managed_completion_block "$ZDOTDIR/.zshrc"
    fi
  fi

  printf 'mcservers uninstalled.\n'
}

main() {
  version=
  bin_dir=
  no_completion=0
  do_uninstall=0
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
      --no-completion)
        no_completion=1
        shift
        ;;
      --uninstall)
        do_uninstall=1
        shift
        ;;
      -h | --help)
        printf 'Usage: sh install-mcservers.sh [--version vX.Y.Z] [--bin-dir DIR] [--no-completion] [--uninstall]\n'
        return
        ;;
      *) fail "unknown option: $1" ;;
    esac
  done

  bin_dir=${bin_dir:-${HOME:?Set HOME or pass --bin-dir}/.local/bin}
  case "$bin_dir" in /*) ;; *) bin_dir=./$bin_dir ;; esac

  if [ "$do_uninstall" -eq 1 ]; then
    if [ -d "$bin_dir" ]; then
      bin_dir=$(cd "$bin_dir" && pwd -P)
    fi
    uninstall_mcservers "$bin_dir"
    return
  fi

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
  if [ "$no_completion" -eq 0 ]; then
    if "$bin_dir/mcservers" completion install; then
      :
    else
      printf 'Note: automatic shell autocomplete setup was skipped. Run "%s/mcservers completion install --shell <zsh|bash|fish>" to enable it.\n' "$bin_dir" >&2
    fi
  fi
  case ":${PATH:-}:" in
    *":$bin_dir:"*) ;;
    *) printf 'Add %s to your PATH or run the executable using its full path.\n' "$bin_dir" ;;
  esac
}

# Keep the call last so a truncated download cannot start an installation.
main "$@"
