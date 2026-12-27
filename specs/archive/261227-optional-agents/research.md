# Research: OpenCode and OMP (checked 2026-12-27)

| Item | Facts | Source |
|---|---|---|
| Formula `opencode` 2.5.1 | homebrew-core; bottles for Apple silicon, Linux ARM64 and x86_64, none for Intel Macs; depends on `ripgrep` | formulae.brew.sh/formula/opencode |
| OpenCode vendor script | Installs `opencode` into `~/.opencode/bin` | opencode.ai/v2/install |
| OpenCode on npm | `@opencode/cli` 2.6.7; the 1.x line is `opencode-ai` | npm registry |
| Formula `can1357/tap/omp` | The vendor's tap; macOS and Linux on both CPUs; not in homebrew-core | cmux.com and zenolab.app install guides; omp.sh lists a brew method |
| `omp --version` | Prints `omp/19.8.12` | zenolab.app install guide |
| OMP on npm | `@oh-my-pi/pi-coding-agent` 19.8.14; needs Bun 1.4.4 or later | npm registry |

**Not tested on real hardware.** The plans run against the simulated Homebrew. The tap formula itself was not read or installed; a real install of both on a lab Mac is still to do.
