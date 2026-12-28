# Spec: Hermes desktop app in the catalog

## Request (J, 2026-12-27)

"Add hermes desktop as an option on the platforms that support it, hermes-agent on all platforms (if its available)." This replaces an earlier choice the same day to have the app replace the CLI.

## Acceptance criteria

1. `hermes-agent` stays on by default on macOS, Linux and WSL.
2. `hermes-desktop` is optional in `agentic-factory`, starts unticked, and can be selected in the TUI or with `--with` on an Apple silicon Mac.
3. On an Intel Mac and Linux the app is `unavailable-here` with the reason. On WSL a hint points to the Windows host.
4. The app brings its own `hermes`, so the CLI is left out when the app is selected and installable, or already installed (J chose this on 2026-12-27). Naming both installs both.
5. `make check` passes; design, user-docs, ADR and READMEs are updated in the same change.

## Non-goals

- Replacing the Homebrew formula as the CLI's source, although the vendor does not support it.
- Installing the Linux AppImage, which the vendor does not list for download yet.
- Setting up Hermes (`-hs`, Increment 5).
