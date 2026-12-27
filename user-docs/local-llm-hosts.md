# Local LLM hosts

A local LLM host runs language models on the machine itself and serves them to other tools over HTTP. `facman` offers two, both **off by default**: Ollama and oMLX. The design is in [design §2c](../docs/design/software-factory-installer-design.md#2c-local-llm-hosts-j-2026-12-27). Back to [user-docs](README.md).

| Host | Catalog ID | macOS, Apple silicon | macOS, Intel | Linux and WSL |
|---|---|---|---|---|
| [Ollama](https://ollama.com/) | `ollama` | Cask `ollama-app` (macOS 14+) | Cask `ollama-app` (macOS 14+) | Cask `ollama-binary` |
| [oMLX](https://github.com/jundot/omlx) | `omlx` | Cask `omlx` (macOS 15+) | Not available | Not available |

oMLX is built on Apple's MLX, so it needs Apple silicon. On an Intel Mac, Linux or WSL, `facman` shows it greyed as `unavailable-here` with the reason.

`facman` does not check the macOS version. On a macOS that is too old, Homebrew refuses the cask, and the Summary shows that install as failed.

## Pick one, both or neither

On the Plan screen they are in their own group, **local LLM hosts**, directly below the container runtime. Tick either or both with `space`. Headless:

```sh
facman plan  --profile agentic-factory --with ollama
facman apply --profile agentic-factory --with ollama --with omlx
```

If you already installed one yourself, it is shown as `foreign` and never touched.

## After the install

`facman` installs the program only. It does not start a server, set up a login item or download a model. Models are large, often several gigabytes each, so check the free disk space first.

| Host | Start it | Default address |
|---|---|---|
| Ollama on macOS | Open Ollama.app | `http://localhost:11434` |
| Ollama on Linux or WSL | `ollama serve` | `http://localhost:11434` |
| oMLX | Open oMLX.app and follow its welcome screen, or `omlx serve --model-dir ~/models` | `http://localhost:8000/v1` |

Then `ollama run <model>` downloads and runs a model. oMLX downloads its first model from the welcome screen.

Both listen on this machine only by default. Changing that (`OLLAMA_HOST`, or `omlx serve --host`) lets other machines on the network use the server, so decide on access control first.

## Notes

- **Ollama on Linux** uses the `ollama-binary` cask because Homebrew's `ollama` formula supports only the CPU there.
- **Updates.** Ollama.app and oMLX.app update themselves.
