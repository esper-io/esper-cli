#!/bin/sh
# Read the release line from the CLI source; CI's last component is a build counter.
set -eu
file=internal/version/version.go
read_version() {
    sed -nE 's/^[[:space:]]*Version = "([0-9]+\.[0-9]+\.[0-9]+)"$/\1/p' |
        awk '/^[1-9][0-9]*\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$/ { print; ok=1 } END { exit !ok }'
}
version=$(read_version < "$file")
line=${version%.*}
case "${1:-source}" in
    source) printf '%s\n' "$version" ;;
    ci)
        build=$((${2:?workflow run number required} - ${3:?run offset required}))
        [ "$build" -gt 0 ] || { echo 'Run offset must be less than the workflow run number.' >&2; exit 1; }
        printf 'CI_VERSION=%s.%02d\nCI_SNAPSHOT_VERSION=%s.%d\n' "$line" "$build" "$line" "$build"
        ;;
    check-tag)
        tag=${2:?version tag required}
        case "$tag" in
            "v$line".*) patch=${tag#"v$line".} ;;
            *) echo "Expected a stable tag on the v$line release line." >&2; exit 1 ;;
        esac
        case "$patch" in
            0) ;;
            ''|0*|*[!0-9]*) echo 'Expected a numeric patch without leading zeros.' >&2; exit 1 ;;
        esac
        ;;
    *) echo 'Use source, ci <run> <offset>, or check-tag <tag>.' >&2; exit 1 ;;
esac
