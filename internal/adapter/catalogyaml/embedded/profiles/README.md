# internal/adapter/catalogyaml/embedded/profiles

The built-in profiles, one file per profile. A file must be named for its `profile:` value.

| File | Profile |
|---|---|
| `agentic-factory.yaml` | The default: includes `base-dev` and `dev-languages`, adds the agent tools; optional items are off until picked with `--with` or on the Plan screen |
| `base-dev.yaml` | Developer basics: git, gh, tmux, Visual Studio Code, iTerm2 (macOS), sqlite, node, awscli |
| `dev-languages.yaml` | Development languages (design §2b): Java, JavaScript (node), TypeScript 7, Go and Rust on; Kotlin, C#, Zig, Python, Carbon, C++ tools, Elixir, Deno, Bun, Lua, mise, Yarn, ShellCheck, shfmt and the database clients optional. Build tools and linters come through each language's `requires` |

Only `*.yaml` files are embedded and loaded. Back to [embedded](../README.md).
