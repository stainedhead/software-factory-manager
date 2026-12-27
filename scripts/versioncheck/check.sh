#!/usr/bin/env bash
# Check that a built facman binary carries the version being released.
# GoReleaser runs this after each build (builds.hooks.post in .goreleaser.yaml),
# so a wrong version fails the release before anything is published.
#
# The stamp is read from the Go build info, so binaries for every OS and
# processor can be checked on one machine. In a GitHub Actions run for a tag, the
# version must also match that tag: GoReleaser picks the tag itself from git, and
# could pick another one on the same commit.
#
# Usage: scripts/versioncheck/check.sh <binary> <version>
set -euo pipefail

die() { echo "versioncheck: $*" >&2; exit 1; }

[ $# -eq 2 ] || die "usage: check.sh <binary> <version>"
binary=$1 version=${2#v}

[ -f "$binary" ] || die "binary not found: $binary"
[ -n "$version" ] || die "empty version"

if [ "${GITHUB_REF_TYPE:-}" = tag ] && [ "${GITHUB_REF_NAME:-}" != "v$version" ]; then
  die "building version $version, but the pushed tag is ${GITHUB_REF_NAME:-unset}"
fi

info=$(go version -m "$binary") || die "cannot read the build info of $binary"
got=$(printf '%s\n' "$info" | sed -n 's/.*-X main\.version=\([^" ]*\).*/\1/p')
[ "$got" = "$version" ] || die "$binary is stamped ${got:-with no version}, want $version"

echo "versioncheck: $binary is $version"
