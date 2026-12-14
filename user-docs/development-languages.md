# Development languages

`facman` installs the languages a factory builds in, together with each language's build tools, linters and formatters. They come from the built-in `dev-languages` profile, which the default `agentic-factory` profile includes, so a plain `facman` run already proposes them. The design and the reasoning are in [design §2b](../docs/design/software-factory-installer-design.md#2b-development-languages-j-2026-12-14). Back to [user-docs](README.md).

## What is on by default

| Language | Catalog ID | Also installs |
|---|---|---|
| Java (Eclipse Temurin 25 LTS) | `java` | Maven, Gradle |
| JavaScript (Node 24 with npm) | `node` | pnpm, ESLint, Prettier |
| TypeScript 7 (the native `tsc`) | `typescript` | Node |
| Go | `go` | golangci-lint |
| Rust (cargo, clippy, rustfmt) | `rust` | the native toolchain |

git, the GitHub CLI (`gh`) and SQLite come from the `base-dev` profile and are on as well.

## What you can add

These start unticked on the Plan screen. Tick them there, or name them headlessly with `--with <id>` (repeatable).

| Language or tool | Catalog ID | Also installs |
|---|---|---|
| Kotlin | `kotlin` | Java (and so Maven and Gradle) |
| C# (.NET SDK) | `dotnet-sdk` | |
| Zig | `zig` | (Zig brings its own compiler and linker) |
| Python 3.14 | `python` | uv, Ruff |
| Carbon (experimental) | `carbon` | Shown with a link only: there is no package to install |
| C++ tools (CMake) | `cmake` | Ninja, clang-format, the native toolchain |
| Elixir (with Erlang/OTP) | `elixir` | |
| Deno, Bun, Lua | `deno`, `bun`, `lua` | |
| mise | `mise` | |
| Yarn classic (1.x) | `yarn` | |
| ShellCheck, shfmt | `shellcheck`, `shfmt` | |
| PostgreSQL client (`psql`) | `psql` | |
| SQL Server client (`sqlcmd`) | `sqlcmd` | |
| MySQL client (`mysql`) | `mysql-client` | |
| Redis client (`redis-cli`) | `redis-cli` | (Homebrew's `redis` formula, which also has the server; `facman` never starts it) |
| MongoDB Shell | `mongosh` | |

```sh
facman plan --profile agentic-factory --with python --with cmake --with psql
facman apply --profile agentic-factory --with kotlin --with mise
```

## How the extra tools work

- **They come with their language.** Maven and Gradle are planned only when Java is, golangci-lint only with Go, and so on. On the Plan screen they show "needed by java". To skip them, untick the language; they cannot be unticked on their own.
- **Anything already installed is left alone.** A JDK from SDKMAN, a Rust from rustup or a Python from uv counts as present and is never replaced.
- **Python comes with Hermes Agent.** Python is off as a language, but Hermes Agent runs on it, so the default profile installs Python 3.14 (with uv and Ruff) as "needed by hermes-agent". Leave Hermes Agent out to leave Python out.
- **Goose is installed through mise.** It is not its own catalog entry. Add `mise` and pin Goose and your other per-factory tool versions in the factory's `mise.toml`.

## The native toolchain

Rust and the C++ tools need a C compiler and linker to build. `facman` checks for `cc` but cannot install it, because it comes from the operating system:

- **macOS:** the Xcode Command Line Tools. Run `xcode-select --install`. The Homebrew installer, which `facman` runs first on a new Mac, installs them too.
- **Linux and WSL:** `sudo apt-get install build-essential` (Debian, Ubuntu) or `sudo dnf group install development-tools` (Fedora). Homebrew needs these before it installs, so a machine with Homebrew usually has them.

When the toolchain is missing, the plan shows one warning with that command and still installs Rust and CMake, so you can add the toolchain afterwards.

## Platform notes

- **Java on Linux and WSL is OpenJDK, not Temurin.** Homebrew's Temurin cask is macOS-only, so Linux gets Homebrew's `openjdk@25`, the same Java 25 LTS release. It is keg-only, so add `export PATH="$(brew --prefix openjdk@25)/bin:$PATH"` to your shell profile. The Summary prints this kind of line only for `node@24` today.
- **You may see a second JDK or Node in Homebrew.** The Maven, Gradle and Kotlin formulae depend on Homebrew's `openjdk`, and ESLint, Prettier and mongosh on Homebrew's `node`. Homebrew installs those itself. `facman` manages only the `java` and `node` entries.
- **TypeScript 7 replaces TypeScript 5 and 6.** A global `tsc` older than 7.0 is not counted as TypeScript 7, so `facman` proposes the Homebrew `typescript` formula. If the older one comes first on `PATH`, `scan` reports both, and you choose which to keep.
- **`psql` and `mysql` are keg-only.** The `libpq` and `mysql-client` formulae are not linked into the Homebrew `bin`. Add `$(brew --prefix libpq)/bin` and `$(brew --prefix mysql-client)/bin` to your `PATH` yourself; the Summary does not print these lines yet.
