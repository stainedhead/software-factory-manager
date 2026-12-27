# scripts/doccheck

`make doccheck` runs this program from the repository root. It exits 1 naming each problem:

- a `.PHONY` target of the `Makefile` with no `` | `make <target>` `` row in the Commands table of [AGENTS.md](../../AGENTS.md#commands) (review FR-015);
- a guide in `FutureGuides` (the user guides of features after Increment 1) without `**Status: planned for Increment N.** … exit(s) 64 until then` in its first three lines (FR-018). Remove a guide from the list when its feature ships;
- a fixed `facman` release number where a reader would copy it (`VERSION=`, `--version`, an archive name, a download link or a tag) in the root README, `user-docs/`, `scripts/install/` or `scripts/dmg/`. The number would go stale with the next tag: write `X.Y.Z`, or look up the latest release as the root README does. Saying when a feature arrived ("from v1.4.0 on") is fine.

| File | Contents |
|---|---|
| `main.go` | `check(fs.FS)`, `commandsTable`, `commandProblems`, `statusProblem`, `releaseProblems`, `report` |
| `main_test.go` | Table-driven cases over an in-memory file system (`testing/fstest`) |

Standard library only. Back to [scripts](../README.md).
