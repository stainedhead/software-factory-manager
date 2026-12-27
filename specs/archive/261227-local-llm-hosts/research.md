# Research: Ollama and oMLX (checked 2026-12-27)

Read from the Homebrew/homebrew-cask and Homebrew/homebrew-core sources and the two projects' repositories.

| Item | Facts |
|---|---|
| Cask `ollama-app` 0.40.26 | `Ollama.app` plus the `ollama` CLI; macOS 14+; updates itself; bundle `com.electron.ollama` |
| Cask `ollama-binary` 0.40.26 | CLI only; macOS and Linux (x86_64, ARM64); conflicts with `ollama-app` on macOS |
| Formula `ollama` 0.40.25 | Bottles for Apple silicon and Linux, none for Intel Macs; CPU-only on Linux, where its caveat points to `ollama-binary` |
| Cask `omlx` 0.8.9 | `oMLX.app` plus `omlx` and `omlx-cluster-python`; `depends_on arch: :arm64`, macOS 15+; updates itself; bundle `app.omlx` |
| Default addresses | Ollama `127.0.0.1:11434`; oMLX `127.0.0.1:8000` |
| `ollama --version` | `ollama version is X` with a server running; `Warning: client version is X` without one |
