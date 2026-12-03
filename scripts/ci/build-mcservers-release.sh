#!/usr/bin/env bash

set -euo pipefail

if [[ $# -ne 2 ]]; then
  printf 'Usage: %s vX.Y.Z OUTPUT_DIR\n' "$0" >&2
  exit 1
fi

tag=$1
mkdir -- "$2"
release_dir=$(cd -- "$2" && pwd -P)
repo_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd -P)
cd "$repo_dir"

go run ./cmd/catalog-export "$tag" "$release_dir/mcservers-catalog.json"

for platform in darwin linux windows; do
  for arch in amd64 arm64; do
    asset="mcservers-$platform-$arch"
    if [[ "$platform" == windows ]]; then
      asset+=.exe
    fi
    printf 'Building %s\n' "$asset"
    CGO_ENABLED=0 GOOS="$platform" GOARCH="$arch" go build -trimpath \
      -ldflags "-X main.version=$tag" -o "$release_dir/$asset" ./cmd/mcservers
  done
done

printf '%s\n' "$tag" > "$release_dir/mcservers-version.txt"
command cp -f scripts/install-mcservers.sh "$release_dir/install-mcservers.sh"

cd "$release_dir"
assets=(install-mcservers.sh mcservers-catalog.json mcservers-version.txt mcservers-*-*)
if command -v sha256sum > /dev/null 2>&1; then
  sha256sum "${assets[@]}" > SHA256SUMS
else
  shasum -a 256 "${assets[@]}" > SHA256SUMS
fi
