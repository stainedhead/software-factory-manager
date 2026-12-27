# .github

Repository automation and agent instructions.

| Path | Purpose |
|---|---|
| `workflows/ci.yml` | On every PR and push to `main`, on Linux and macOS: `go mod tidy` check, lint (`golangci-lint`, which also lints the `integration`-tagged files), `make cover`, `make integration`, `make archcheck`, `make build` and a `bin/facman --version` smoke test; on Linux also `make fuzz` (10 s per parser) and `make build-all` with a check that the four release binaries exist; on macOS also `make dmg`, a release dry run that builds both disk images, with a check that they are listed in `checksums.txt` |
| `workflows/release.yml` | On a `v*` tag, on a macOS runner (the disk images need `hdiutil`): installs `golangci-lint` (same version as CI), runs `make check`, then GoReleaser builds the binaries, stops if any is not stamped with the tag's version ([scripts/versioncheck](../scripts/versioncheck/)), and publishes the archives, the two macOS disk images ([scripts/dmg](../scripts/dmg/)), checksums and `install.sh` to GitHub Releases and, when the `HOMEBREW_TAP_GITHUB_TOKEN` secret is set, the `facman` cask to `stainedhead/homebrew-tap` |
| `workflows/release-retry.yml` | When a release fails without ever getting a macOS runner: re-runs it with growing waits ([scripts/releaseretry](../scripts/releaseretry/)). Uses the workflow's own token with `actions: write` |
| `copilot-instructions.md` | Points Copilot at [../AGENTS.md](../AGENTS.md) |

### Integration tests

`make integration` runs `go test -race -tags integration -v -run '^TestIntegration' ./...`, verbose so the log shows `--- PASS` or `--- SKIP` for each `TestIntegration*` (unit tests run in `make cover`). The real-Homebrew tests in `cmd/facman/integration_test.go` and the `brew info` contract test in `internal/adapter/brew/contract_integration_test.go` (spec I1-14) skip when Homebrew is missing or when running as root, but **fail** in those cases when `FACMAN_INTEGRATION_MUTATE=1`, so the macOS job cannot pass by skipping; otherwise they run `scan`, `plan` and `doctor` read-only with a temporary state directory. The one test that changes the machine installs GNU `hello` through `--catalog testdata/catalogs/integration` and uninstalls it afterwards. It runs only when `FACMAN_INTEGRATION_MUTATE=1`, which `ci.yml` sets on macOS runners only, and it skips when `hello` is already installed or the Homebrew prefix belongs to another user. Never set the variable on a machine you care about.

GoReleaser config is [../.goreleaser.yaml](../.goreleaser.yaml). Release process and CI rules are in [../AGENTS.md](../AGENTS.md).

### When a release gets no runner

GitHub cancels a job that waits 15 minutes for a hosted runner, and macOS arm64 runners are sometimes short. **Retry release** then re-runs the release after 5, 10, 20, 40 and 60 minutes, and ends red if none of those tries got a runner. A release that failed on a runner is never retried: read its log.

To start it by hand, open **Actions > Retry release > Run workflow** and enter the release's run id, the number after `/actions/runs/` in its address. The first try is then immediate. GitHub uses the copy of the workflow on `main`, so it also works for tags made before a change to it.

### Homebrew tap

`.goreleaser.yaml` has a `homebrew_casks` entry (casks replaced formulae for prebuilt binaries in GoReleaser v2.10). On each release it writes `Casks/facman.rb` to `stainedhead/homebrew-tap`, so users run `brew install --cask stainedhead/tap/facman`. The push uses the `HOMEBREW_TAP_GITHUB_TOKEN` repository secret, a fine-grained token with **Contents: read and write** on `stainedhead/homebrew-tap` only, because the workflow's `GITHUB_TOKEN` cannot write to another repository. While the secret is unset the cask upload is skipped and the release still succeeds; prerelease tags (`v1.3.0-rc1`) skip it too. The cask's post-install step clears `com.apple.quarantine` on macOS, because the binary is not signed. Check the config locally with `goreleaser check` and, on a Mac, `make dmg`, which also writes the cask to `dist/homebrew/Casks/facman.rb` without publishing.

Signing and notarization are not set up yet (see the [design](../docs/design/software-factory-installer-design.md)). Back to the [root README](../README.md).
