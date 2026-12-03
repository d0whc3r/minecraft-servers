#!/usr/bin/env bash

set -euo pipefail

if [[ $# -ne 2 ]]; then
  printf 'Usage: %s VERSION OUTPUT_DIR\n' "$0" >&2
  exit 1
fi

expected_version=$1
output=$2
mkdir -- "$output"

binaries=$(jq -er '.[] | select(.type == "Binary" and (.name | startswith("mcservers-"))) | [.name, .path] | @tsv' dist/mcservers/artifacts.json)
count=0
while IFS=$'\t' read -r name path; do
  if [[ ! "$name" =~ ^mcservers-(linux|darwin|windows)-(amd64|arm64)(\.exe)?$ || -e "$output/$name" ]]; then
    printf 'Unexpected or duplicate GoReleaser asset: %s\n' "$name" >&2
    exit 1
  fi
  command cp -f -- "$path" "$output/$name"
  count=$((count + 1))
done <<< "$binaries"
test "$count" -eq 6

command cp -f -- dist/mcservers/SHA256SUMS dist/mcservers-assets/mcservers-catalog.json \
  dist/mcservers-assets/mcservers-version.txt scripts/install-mcservers.sh "$output/"
pushd "$output" > /dev/null
if command -v sha256sum > /dev/null 2>&1; then
  sha256sum --check SHA256SUMS
else
  shasum -a 256 -c SHA256SUMS
fi
test "$(cat mcservers-version.txt)" = "$expected_version"
jq -e --arg version "$expected_version" '.revision == $version' mcservers-catalog.json > /dev/null
popd > /dev/null
