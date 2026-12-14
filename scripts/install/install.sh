#!/usr/bin/env bash
# Install facman, the Agentic Software Factory Manager, from a GitHub release.
#
#   curl -fsSL https://raw.githubusercontent.com/stainedhead/software-factory-manager/main/scripts/install/install.sh | bash
#
# The script detects the OS (macOS or Linux, including WSL 2) and CPU (amd64 or
# arm64), downloads the matching release archive and checksums.txt, verifies the
# archive's SHA-256, and installs the facman binary. It never needs root: the
# default directory is ~/.local/bin. A directory you cannot write to is used only
# with --sudo, which runs `sudo install` for that one step.
#
# Options (each also has an environment variable):
#   --version X.Y.Z   release to install, with or without a leading v; default: latest  (FACMAN_VERSION)
#   --dir DIR         where to put the binary; default: ~/.local/bin                   (FACMAN_INSTALL_DIR)
#   --sudo            use sudo when DIR is not writable, e.g. --dir /usr/local/bin      (FACMAN_USE_SUDO=1)
#   -h, --help        show this help
#
# Pass options through a pipe with: curl -fsSL <url> | bash -s -- --version 1.2.1
set -euo pipefail

REPO="stainedhead/software-factory-manager"
# FACMAN_RELEASES_URL points the script at another release host; the tests use it.
RELEASES_URL="${FACMAN_RELEASES_URL:-https://github.com/${REPO}/releases}"
VERSION="${FACMAN_VERSION:-}"
INSTALL_DIR="${FACMAN_INSTALL_DIR:-${HOME}/.local/bin}"
USE_SUDO="${FACMAN_USE_SUDO:-0}"

say() { printf 'facman-install: %s\n' "$*" >&2; }
die() { say "error: $*"; exit 1; }

usage() {
  cat <<'USAGE'
Install facman, the Agentic Software Factory Manager, from a GitHub release.

Usage: install.sh [--version X.Y.Z] [--dir DIR] [--sudo]

  --version X.Y.Z   release to install; default: latest            (FACMAN_VERSION)
  --dir DIR         where to put the binary; default: ~/.local/bin  (FACMAN_INSTALL_DIR)
  --sudo            use sudo when DIR is not writable               (FACMAN_USE_SUDO=1)
  -h, --help        show this help

Through a pipe: curl -fsSL <url> | bash -s -- --version 1.2.1
USAGE
}

while [ $# -gt 0 ]; do
  case "$1" in
    --version) [ $# -ge 2 ] || die "--version needs a value"; VERSION="$2"; shift 2 ;;
    --version=*) VERSION="${1#*=}"; shift ;;
    --dir) [ $# -ge 2 ] || die "--dir needs a value"; INSTALL_DIR="$2"; shift 2 ;;
    --dir=*) INSTALL_DIR="${1#*=}"; shift ;;
    --sudo) USE_SUDO=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *) die "unknown option: $1 (see --help)" ;;
  esac
done

command -v curl >/dev/null 2>&1 || die "curl is required"
command -v tar >/dev/null 2>&1 || die "tar is required"

detect_os() {
  case "$(uname -s)" in
    Darwin) echo darwin ;;
    Linux) echo linux ;;
    *) die "unsupported OS $(uname -s): facman runs on macOS, Linux and WSL 2" ;;
  esac
}

detect_arch() {
  local m
  m="$(uname -m)"
  case "$m" in
    x86_64|amd64) m=amd64 ;;
    arm64|aarch64) m=arm64 ;;
    *) die "unsupported CPU $m: facman is built for amd64 and arm64" ;;
  esac
  # A shell running under Rosetta 2 reports x86_64 on Apple silicon; use the native build.
  if [ "$1" = darwin ] && [ "$m" = amd64 ] &&
     [ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" = 1 ]; then
    m=arm64
  fi
  echo "$m"
}

latest_version() {
  # /releases/latest redirects to /releases/tag/vX.Y.Z.
  local url
  url="$(curl -fsSL -o /dev/null -w '%{url_effective}' "${RELEASES_URL}/latest")" ||
    die "could not reach ${RELEASES_URL}/latest"
  case "$url" in
    */tag/v*) echo "${url##*/tag/v}" ;;
    *) die "could not find the latest release (no published release at ${RELEASES_URL})" ;;
  esac
}

sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  else
    die "need sha256sum or shasum to verify the download"
  fi
}

OS="$(detect_os)"
ARCH="$(detect_arch "$OS")"
VERSION="${VERSION#v}"
[ -n "$VERSION" ] || VERSION="$(latest_version)"
case "$VERSION" in
  *[!0-9A-Za-z.+-]*|"") die "invalid version: $VERSION" ;;
esac

ARCHIVE="facman_${VERSION}_${OS}_${ARCH}.tar.gz"
BASE="${RELEASES_URL}/download/v${VERSION}"

TMP="$(mktemp -d "${TMPDIR:-/tmp}/facman-install.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

say "installing facman ${VERSION} for ${OS}/${ARCH}"
curl -fsSL -o "${TMP}/${ARCHIVE}" "${BASE}/${ARCHIVE}" || die "download failed: ${BASE}/${ARCHIVE}"
curl -fsSL -o "${TMP}/checksums.txt" "${BASE}/checksums.txt" || die "download failed: ${BASE}/checksums.txt"

want="$(awk -v f="$ARCHIVE" '$2 == f || $2 == "*"f {print $1}' "${TMP}/checksums.txt")"
[ -n "$want" ] || die "${ARCHIVE} is not listed in checksums.txt"
got="$(sha256_of "${TMP}/${ARCHIVE}")"
[ "$want" = "$got" ] || die "checksum mismatch for ${ARCHIVE}: expected ${want}, got ${got}"
say "checksum verified"

tar -xzf "${TMP}/${ARCHIVE}" -C "$TMP" facman || die "facman is missing from ${ARCHIVE}"

if mkdir -p "$INSTALL_DIR" 2>/dev/null && [ -w "$INSTALL_DIR" ]; then
  install -m 0755 "${TMP}/facman" "${INSTALL_DIR}/facman"
elif [ "$USE_SUDO" = 1 ]; then
  say "${INSTALL_DIR} is not writable; using sudo"
  sudo mkdir -p "$INSTALL_DIR"
  sudo install -m 0755 "${TMP}/facman" "${INSTALL_DIR}/facman"
else
  die "${INSTALL_DIR} is not writable. Re-run with --sudo, or choose a directory you own with --dir"
fi

say "installed ${INSTALL_DIR}/facman"
case ":${PATH}:" in
  *":${INSTALL_DIR}:"*) ;;
  *) say "note: ${INSTALL_DIR} is not on your PATH; add it, for example: export PATH=\"${INSTALL_DIR}:\$PATH\"" ;;
esac
"${INSTALL_DIR}/facman" --version || true
