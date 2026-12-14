# scripts/install

The curl installer for `facman` release binaries, and its tests.

| File | Purpose |
|---|---|
| `install.sh` | Detects macOS or Linux (WSL 2 included) and amd64 or arm64 (the native build on Apple silicon, even under Rosetta), downloads `facman_<version>_<os>_<arch>.tar.gz` and `checksums.txt` from a GitHub release, verifies the SHA-256, and installs `facman` into `~/.local/bin`. `--version`, `--dir` and `--sudo` (or `FACMAN_VERSION`, `FACMAN_INSTALL_DIR`, `FACMAN_USE_SUDO=1`) change that. It never uses `sudo` unless asked. |
| `install_test.go` | Runs `install.sh` with `bash` against an `httptest` fake release (`FACMAN_RELEASES_URL`), with fake `uname` and `sysctl` on `PATH`, so every OS and CPU mapping, the checksum failure and the option forms run on any machine. Part of `make test`. |

Users run it with:

```sh
curl -fsSL https://raw.githubusercontent.com/stainedhead/software-factory-manager/main/scripts/install/install.sh | bash
```

GoReleaser also attaches `install.sh` to every release (`release.extra_files` in [../../.goreleaser.yaml](../../.goreleaser.yaml)).

**Architecture.** Outside the layers. The script is plain bash and depends on nothing in the repository; it must keep matching the archive names and `checksums.txt` that `.goreleaser.yaml` produces. The test imports only the standard library, and nothing imports it. See the [Install section](../../README.md#install) of the root README, [Getting started](../../user-docs/getting-started.md#2-get-facman), and the [parent README](../README.md).
