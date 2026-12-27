# scripts/dmg

Builds the macOS disk images attached to every release, one per Mac processor.

| File | Purpose |
|---|---|
| `build.sh` | Packages one darwin binary as `facman-macos-apple-silicon.dmg` (arm64) or `facman-macos-intel.dmg` (amd64), then mounts the image and checks its contents and architecture, and checks what `facman --version` prints when the build machine has the same processor. The volume is named `facman-<version>`, so an image left open from another release never takes the path the install steps copy from. Any failure stops the release before it is published. Ignores other operating systems |
| `INSTALL.txt` | The install steps shown inside the disk image; `build.sh` fills in `@VERSION@`. Keep it in step with the [root README](../../README.md#macos-disk-image-dmg) |
| `build_test.go` | Runs `build.sh` with fake `hdiutil`, `lipo` and `uname`, so its logic is tested on Linux too (`make test`) |

GoReleaser runs `build.sh` after each build (`builds.hooks.post` in [.goreleaser.yaml](../../.goreleaser.yaml)), because GoReleaser's own `dmg` step is a Pro feature. `hdiutil` exists only on macOS, so releases are built on a macOS runner. `make dmg` runs the same path locally on a Mac without publishing and leaves the images in `dist/dmg/`; CI runs it on macOS.

**Architecture.** Outside the layers: nothing imports this folder and it is not part of the `facman` binary. Back to [scripts](../README.md).
