# Research: Hermes desktop app (checked 2026-12-27)

| Item | Facts | Source |
|---|---|---|
| Cask `hermes-desktop` 1.1.1 | homebrew-cask; Apple silicon only, macOS 13+; installs `Hermes Agent.app`, bundle `com.nousresearch.hermes-bundled`; updates itself | Homebrew/homebrew-cask, `Casks/h/hermes-desktop.rb` |
| Formula `hermes-agent` 0.22.4 | homebrew-core; bottles for Apple silicon and Linux, none for Intel Macs | Homebrew/homebrew-core, `Formula/h/hermes-agent.rb` |
| Platforms | No Intel Mac app. Windows 11 22H2+ through the Microsoft Store or `.appinstaller`. Linux AppImages are built but no download page lists them. Homebrew installs of the CLI are listed as unsupported | NousResearch/hermes-agent, `platform-support.md` |
| Shared state | The app uses the same config, keys, sessions and skills as the CLI, and bundles its own agent and Python | NousResearch/hermes-agent, `user-guide/desktop.md` and `installation.md` |
| The app's own CLI | On macOS and Linux the app links `hermes` into `~/.local/bin` when it starts its local agent. It leaves an existing file or foreign link alone, and skips the step when run from a disk image. The cask itself has no `binary` step | NousResearch/hermes-agent `v1.1.1`, `apps/desktop/electron/cli-provision.ts` |

**Not tested on real hardware.** The plans run against the simulated Homebrew. To check on a lab Mac: the bundle ID, and the app and CLI side by side.
