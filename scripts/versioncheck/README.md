# scripts/versioncheck

Stops a release whose binaries do not carry the version of its tag.

| File | Purpose |
|---|---|
| `check.sh` | Reads the version stamped into one built `facman` binary from its Go build info (`go version -m`), so all four release binaries are checked on one machine, and fails unless it is the version being released. In a GitHub Actions run for a tag, that version must also be the pushed tag |
| `check_test.go` | Runs `check.sh` on small binaries built with and without a stamp (`make test`) |

GoReleaser runs `check.sh` after each build, before [scripts/dmg](../dmg/) packages the binary (`builds.hooks.post` in [.goreleaser.yaml](../../.goreleaser.yaml)), so a failure stops the release before anything is published. `make dmg` runs the same path.

**Architecture.** Outside the layers: nothing imports this folder and it is not part of the `facman` binary. Back to [scripts](../README.md).
