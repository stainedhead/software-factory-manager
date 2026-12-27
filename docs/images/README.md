# docs/images

Screenshots of the `facman` TUI, used by the [root README](../../README.md) and [Getting started](../../user-docs/getting-started.md).

| File | Shows | Used by |
|---|---|---|
| `facman-plan.png` | The Plan screen for profile `agentic-factory` (with `base-dev` and `dev-languages`) on an empty machine, 100×47 | Root README, Getting started |
| `facman-review.png` | The Review screen: the 32 ordered `brew` commands before consent, 100×64 so the consent line is visible | Root README, Getting started |

## How they were made

These are not photos of a real Mac. They come from the real `facman` code running in a pseudo-terminal through the end-to-end test fixture (`newFixture` in `cmd/facman/harness_test.go`, driven the same way as `TestTUIInstall`): a temporary `HOME`, `darwin/arm64`, the built-in catalog, and the simulated Homebrew in `testdata/fakecmd`, so nothing was installed and every package shows as absent. The terminal bytes were replayed through the `pyte` terminal emulator and drawn to PNG with Playwright at 2× scale. `pyte` does not implement HPA (``CSI n ` ``), which the TUI renderer uses, so those sequences were rewritten to the equivalent CHA (`CSI n G`) first. The fixture's temporary Homebrew prefix was replaced with `/opt/homebrew`, the Apple silicon default. The TUI draws in bold, faint and underline only, so the images have no colour beyond the window frame. The Plan image was last retaken on 2026-12-27, when the Hermes desktop app joined the catalog; the Review image on 2026-12-14, after the development languages did.

Retake them when a screen they show changes visibly: the text should match what the TUI draws today. The golden files in `internal/adapter/tui/testdata/` are the exact, tested text of each screen.

Back to [docs/](../README.md).
