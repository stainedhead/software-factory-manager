# scripts

Small Go programs that check the repository itself, and the script that builds the macOS disk images. They are run through the `Makefile` (never by hand), the checks are part of `make check` and CI, and none are shipped in the `facman` binary.

| Folder | Make target | Checks |
|---|---|---|
| [archcheck/](archcheck/) | `make archcheck` | The Clean Architecture import rules in [AGENTS.md](../AGENTS.md#architecture--clean-architecture) (review FR-010c) |
| [doccheck/](doccheck/) | `make doccheck` | Every `.PHONY` target has a row in AGENTS.md's Commands table (FR-015), and every later-increment user guide carries its status note (FR-018) |
| [dmg/](dmg/) | `make dmg` | Not a check: `build.sh` packages the macOS disk images during a release |

**Architecture.** Outside the layers: the Go programs import only the standard library, and nothing imports them. Each has table-driven tests that `make test` runs. Back to the [root README](../README.md).
