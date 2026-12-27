# Spec: OpenCode and OMP in the catalog

## Request (J, 2026-12-27)

Confirm that OpenCode and OMP (oh-my-pi) are both options for agents to install. Neither was in the catalog, so they are added, off by default.

## Acceptance criteria

1. `opencode` and `omp` are optional in `agentic-factory`, start unticked, and can be selected in the TUI or with `--with`.
2. Both can be planned on macOS, Linux (headless too) and WSL.
3. OMP's plan shows the tap, the trust of that one formula, and the install as separate steps. A default plan never touches the `can1357/tap` tap.
4. A copy installed another way is detected as `foreign` and not touched.
5. `make check` passes; design, user-docs, ADR and READMEs are updated in the same change.

## Non-goals

- The OpenCode desktop app.
- Setting up either agent: providers, sign-in, MCP servers or skills.
