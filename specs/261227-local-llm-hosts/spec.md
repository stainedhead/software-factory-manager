# Spec: local LLM hosts in the catalog

## Request (J, 2026-12-27)

Add Ollama and oMLX as local LLM hosts. Both default off. Present them just below the container hosting options.

## Acceptance criteria

1. `ollama` and `omlx` are optional in `agentic-factory`, start unticked, and can be selected together, in the TUI or with `--with`.
2. The Plan screen shows them in their own group directly below the container runtime, also when one is present or unavailable.
3. Ollama can be planned on macOS, Linux and WSL.
4. oMLX can be planned only on Apple silicon. An Intel Mac, Linux and WSL give the reason.
5. A host the developer installed is detected as `foreign` and not touched.
6. `make check` passes; design, user-docs, ADR and READMEs are updated in the same change.

## Non-goals

- Starting or managing a server, and downloading models.
- Checking the macOS version before the install (Homebrew does).
- Pointing Hermes, Codex or other agents at a local host.
