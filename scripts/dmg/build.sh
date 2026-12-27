#!/usr/bin/env bash
# Package one facman binary as a macOS disk image, then check the image.
# GoReleaser runs this after each build (builds.hooks.post in .goreleaser.yaml),
# so a bad image fails the release before anything is published.
#
# Usage: scripts/dmg/build.sh <os> <arch> <binary> <output-dir> <version>
# Targets other than darwin are ignored. Needs hdiutil and lipo, so macOS only.
set -euo pipefail

die() { echo "dmg: $*" >&2; exit 1; }

[ $# -eq 5 ] || die "usage: build.sh <os> <arch> <binary> <output-dir> <version>"
os=$1 arch=$2 binary=$3 out=$4 version=$5

[ "$os" = darwin ] || exit 0

# The file names carry no version, so releases/latest/download/<name> always works.
case $arch in
  arm64) name=facman-macos-apple-silicon.dmg macho=arm64 ;;
  amd64) name=facman-macos-intel.dmg macho=x86_64 ;;
  *) die "unsupported architecture: $arch" ;;
esac

# The volume name does carry the version. With one fixed name, macOS mounts a second
# image as "/Volumes/facman 1" while an older one is still open, and the documented
# cp then installs the old release again.
volume=facman-$version

[ -n "$version" ] || die "empty version"
[ -f "$binary" ] || die "binary not found: $binary"
command -v hdiutil >/dev/null || die "hdiutil not found: disk images can only be built on macOS"

root=$(cd "$(dirname "$0")/../.." && pwd)
tmp=$(mktemp -d)
mounted=
cleanup() {
  if [ -n "$mounted" ]; then hdiutil detach -force "$tmp/mnt" >/dev/null 2>&1 || true; fi
  rm -rf "$tmp"
}
trap cleanup EXIT

mkdir -p "$tmp/stage" "$tmp/mnt" "$out"
cp "$binary" "$tmp/stage/facman"
chmod 0755 "$tmp/stage/facman"
cp "$root/LICENSE" "$tmp/stage/LICENSE"
sed "s|@VERSION@|$version|g" "$root/scripts/dmg/INSTALL.txt" > "$tmp/stage/INSTALL.txt"

# hdiutil fails now and then with "Resource busy" on CI machines, so try three times.
image=$out/$name
for attempt in 1 2 3; do
  if hdiutil create -quiet -ov -volname "$volume" -srcfolder "$tmp/stage" -fs HFS+ -format UDZO "$image"; then
    break
  fi
  [ "$attempt" -lt 3 ] || die "hdiutil create failed for $name"
  sleep 2
done

# Check what a user will get: mount the image and inspect the binary inside.
hdiutil attach -quiet -readonly -nobrowse -mountpoint "$tmp/mnt" "$image" || die "cannot mount $name"
mounted=1
for f in facman LICENSE INSTALL.txt; do
  cmp -s "$tmp/stage/$f" "$tmp/mnt/$f" || die "$name: $f is missing or differs"
done
[ -x "$tmp/mnt/facman" ] || die "$name: facman is not executable"
got=$(lipo -archs "$tmp/mnt/facman") || die "$name: cannot read the architecture of facman"
[ "$got" = "$macho" ] || die "$name: facman is built for $got, want $macho"
if [ "$(uname -m)" = "$macho" ]; then
  reported=$("$tmp/mnt/facman" --version) || die "$name: facman does not run"
  case $reported in
    "facman $version "*) ;;
    *) die "$name: facman reports \"$reported\", want version $version" ;;
  esac
fi

echo "dmg: built $image (volume $volume)"
