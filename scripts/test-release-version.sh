#!/bin/sh
set -eu
repo=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' 0
cd "$tmp"
mkdir -p internal/version
write_version() { printf 'package version\nvar (\n\tVersion = "%s"\n)\n' "$1" > internal/version/version.go; }
version() { sh "$repo/scripts/release-version.sh" "$@"; }
write_version 2.0.0
test "$(version source)" = 2.0.0
test "$(version ci 69 68)" = "$(printf 'CI_VERSION=2.0.01\nCI_SNAPSHOT_VERSION=2.0.1')"
version check-tag v2.0.0
version check-tag v2.0.12
for tag in v2.0. v2.0.01 v2.0.1.2 v2.0.1-rc1 v2.1.0 v3.0.0 2.0.1; do
    if version check-tag "$tag"; then echo "Expected $tag to be rejected" >&2; exit 1; fi
done
write_version 2.1.0
version check-tag v2.1.0
test "$(version ci 70 68)" = "$(printf 'CI_VERSION=2.1.02\nCI_SNAPSHOT_VERSION=2.1.2')"
test "$(version ci 168 68)" = "$(printf 'CI_VERSION=2.1.100\nCI_SNAPSHOT_VERSION=2.1.100')"
write_version 2.01.0
if version source; then echo 'Expected invalid version rejection' >&2; exit 1; fi
write_version 2.0.0
if version ci 68 68; then echo 'Expected invalid offset rejection' >&2; exit 1; fi
printf 'Release version checks passed.\n'
