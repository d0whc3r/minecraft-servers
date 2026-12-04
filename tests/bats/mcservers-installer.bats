#!/usr/bin/env bats

setup() {
  installer="$BATS_TEST_DIRNAME/../../scripts/install-mcservers.sh"
  mkdir "$BATS_TEST_TMPDIR/bin" "$BATS_TEST_TMPDIR/downloads"
  export PATH="$BATS_TEST_TMPDIR/bin:$PATH"
  export FIXTURES="$BATS_TEST_TMPDIR/downloads"
  export REQUESTS="$BATS_TEST_TMPDIR/requests"
  export INSTALL_OS=Linux INSTALL_ARCH=x86_64
  bin_dir="$BATS_TEST_TMPDIR/install dir"

  cat > "$BATS_TEST_TMPDIR/bin/uname" <<'EOF'
#!/bin/sh
case "$1" in
  -s) printf '%s\n' "$INSTALL_OS" ;;
  -m) printf '%s\n' "$INSTALL_ARCH" ;;
  *) exit 2 ;;
esac
EOF
  cat > "$BATS_TEST_TMPDIR/bin/curl" <<'EOF'
#!/bin/sh
set -eu
output=
while [ "$#" -gt 0 ]; do
  case "$1" in
    --output) output=$2; shift 2 ;;
    https://github.com/d0whc3r/minecraft-servers/releases/*) url=$1; shift ;;
    *) shift ;;
  esac
done
printf '%s\n' "$url" >> "$REQUESTS"
if [ -n "$output" ]; then
  command cp -f "$FIXTURES/${url##*/}" "$output"
else
  cat "$FIXTURES/${url##*/}"
fi
EOF
  chmod 0755 "$BATS_TEST_TMPDIR/bin/uname" "$BATS_TEST_TMPDIR/bin/curl"
  printf 'v1.2.3\n' > "$FIXTURES/mcservers-version.txt"
}

write_asset() {
  local asset=$1 hash
  printf '#!/bin/sh\nprintf "test binary ready\\n"\n' > "$FIXTURES/$asset"
  if command -v sha256sum > /dev/null 2>&1; then
    hash=$(sha256sum < "$FIXTURES/$asset")
  else
    hash=$(shasum -a 256 < "$FIXTURES/$asset")
  fi
  printf '%s  %s\n' "${hash%% *}" "$asset" > "$FIXTURES/SHA256SUMS"
}

@test "curl streams the installer to sh and pins the assets to the resolved tag" {
  write_asset mcservers-linux-amd64
  command cp -f "$installer" "$FIXTURES/install-mcservers.sh"
  run bash -o pipefail -c '
    curl -fsSL https://github.com/d0whc3r/minecraft-servers/releases/latest/download/install-mcservers.sh |
      sh -s -- --bin-dir "$1"
  ' bash "$bin_dir"
  [ "$status" -eq 0 ]
  [ -x "$bin_dir/mcservers" ]
  grep -q '/latest/download/install-mcservers.sh$' "$REQUESTS"
  grep -q '/latest/download/mcservers-version.txt$' "$REQUESTS"
  grep -q '/download/v1.2.3/SHA256SUMS$' "$REQUESTS"
  grep -q '/download/v1.2.3/mcservers-linux-amd64$' "$REQUESTS"
  [ "$(wc -l < "$REQUESTS")" -eq 4 ]
  run "$bin_dir/mcservers"
  [ "$output" = 'test binary ready' ]
}

@test "a pinned prerelease on Apple Silicon uses the macOS ARM64 asset" {
  export INSTALL_OS=Darwin INSTALL_ARCH=arm64
  write_asset mcservers-darwin-arm64
  run sh "$installer" --version v1.2.3-rc.1 --bin-dir "$bin_dir"
  [ "$status" -eq 0 ]
  grep -q '/download/v1.2.3-rc.1/mcservers-darwin-arm64$' "$REQUESTS"
  [ "$(wc -l < "$REQUESTS")" -eq 2 ]
}

@test "checksum mismatch keeps the installed executable and removes temporary files" {
  write_asset mcservers-linux-amd64
  printf 'tampered\n' >> "$FIXTURES/mcservers-linux-amd64"
  mkdir "$bin_dir"
  printf 'previous install\n' > "$bin_dir/mcservers"
  run sh "$installer" --version v1.2.3 --bin-dir "$bin_dir"
  [ "$status" -ne 0 ]
  [[ "$output" == *'SHA-256 mismatch'* ]]
  [ "$(cat "$bin_dir/mcservers")" = 'previous install' ]
  [ "$(find "$bin_dir" -type d | wc -l)" -eq 1 ]
}

@test "a repeated asset in the checksum list is rejected before the executable download" {
  write_asset mcservers-linux-amd64
  checksum=$(cat "$FIXTURES/SHA256SUMS")
  printf '%s\n' "$checksum" >> "$FIXTURES/SHA256SUMS"
  run sh "$installer" --version v1.2.3 --bin-dir "$bin_dir"
  [ "$status" -ne 0 ]
  [[ "$output" == *'expected exactly one checksum'* ]]
  [ "$(wc -l < "$REQUESTS")" -eq 1 ]
}

@test "Windows shell users receive native binary guidance before downloads" {
  export INSTALL_OS=MINGW64_NT INSTALL_ARCH=x86_64
  run sh "$installer" --bin-dir "$bin_dir"
  [ "$status" -ne 0 ]
  [[ "$output" == *'native Windows .exe'* ]]
  [ ! -e "$REQUESTS" ]
}

@test "installer invokes completion install automatically unless --no-completion is passed" {
  local asset="mcservers-linux-amd64" hash
  cat > "$FIXTURES/$asset" <<'EOF'
#!/bin/sh
if [ "${1:-}" = "completion" ] && [ "${2:-}" = "install" ]; then
  printf 'Installed and verified zsh autocomplete\n'
  exit 0
fi
printf 'test binary ready\n'
EOF
  if command -v sha256sum > /dev/null 2>&1; then
    hash=$(sha256sum < "$FIXTURES/$asset")
  else
    hash=$(shasum -a 256 < "$FIXTURES/$asset")
  fi
  printf '%s  %s\n' "${hash%% *}" "$asset" > "$FIXTURES/SHA256SUMS"

  run sh "$installer" --version v1.2.3 --bin-dir "$bin_dir"
  [ "$status" -eq 0 ]
  [[ "$output" == *'Installed and verified zsh autocomplete'* ]]

  run sh "$installer" --version v1.2.3 --bin-dir "$bin_dir" --no-completion
  [ "$status" -eq 0 ]
  [[ "$output" != *'Installed and verified zsh autocomplete'* ]]
}

@test "installer --uninstall removes binary, completion files, and managed rc block" {
  local fake_home="$BATS_TEST_TMPDIR/home"
  mkdir -p "$fake_home/.local/share/mcservers/completions" "$bin_dir"
  printf '#!/bin/sh\nexit 1\n' > "$bin_dir/mcservers"
  chmod 0755 "$bin_dir/mcservers"
  printf '# comp\n' > "$fake_home/.local/share/mcservers/completions/mcservers.zsh"
  cat > "$fake_home/.zshrc" <<'EOF'
export FOO=bar
# >>> mcservers completion >>>
[ -f "$HOME/.local/share/mcservers/completions/mcservers.zsh" ] && source "$HOME/.local/share/mcservers/completions/mcservers.zsh"
# <<< mcservers completion <<<
export BAZ=qux
EOF

  HOME="$fake_home" run sh "$installer" --uninstall --bin-dir "$bin_dir"
  [ "$status" -eq 0 ]
  [[ "$output" == *'mcservers uninstalled.'* ]]
  [ ! -e "$bin_dir/mcservers" ]
  [ ! -e "$fake_home/.local/share/mcservers/completions/mcservers.zsh" ]
  grep -Fq 'export FOO=bar' "$fake_home/.zshrc"
  grep -Fq 'export BAZ=qux' "$fake_home/.zshrc"
  ! grep -Fq '# >>> mcservers completion >>>' "$fake_home/.zshrc"
}
