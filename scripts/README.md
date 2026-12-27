# scripts

Small Go programs that check the repository itself, the curl installer for release binaries, and the scripts that check release versions, build the macOS disk images and retry a release. The checks are run through the `Makefile` (never by hand), are part of `make check` and CI, and are never shipped in the `facman` binary.

| Folder | Make target | Checks |
|---|---|---|
| [archcheck/](archcheck/) | `make archcheck` | The Clean Architecture import rules in [AGENTS.md](../AGENTS.md#architecture--clean-architecture) (review FR-010c) |
| [install/](install/) | `make test` (its tests) | `install.sh`, the curl installer users run (see [Install](../README.md#install)); attached to every release by GoReleaser. Its Go tests run the script against a fake release |
| [doccheck/](doccheck/) | `make doccheck` | Every `.PHONY` target has a row in AGENTS.md's Commands table (FR-015), every later-increment user guide carries its status note (FR-018), and no install doc names a fixed `facman` release |
| [dmg/](dmg/) | `make dmg` | Not a check: `build.sh` packages the macOS disk images during a release |
| [versioncheck/](versioncheck/) | `make dmg` | Each release binary is stamped with the version of the tag; GoReleaser runs `check.sh` after every build |
| [releaseretry/](releaseretry/) | `make test` (its tests) | Not a check: `retry.sh` re-runs a release that got no macOS runner; the Retry release workflow runs it |

**Architecture.** Outside the layers: the Go programs import only the standard library, and nothing imports them. `install.sh` is plain bash and depends on nothing in the repository. Each has table-driven tests that `make test` runs. Back to the [root README](../README.md).
