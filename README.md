# Agentic Software Factory Manager (`facman`)

[![CI](https://github.com/stainedhead/software-factory-manager/actions/workflows/ci.yml/badge.svg)](https://github.com/stainedhead/software-factory-manager/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/stainedhead/software-factory-manager?display_name=tag&sort=semver)](https://github.com/stainedhead/software-factory-manager/releases/latest)

`facman` provisions and manages the developer toolset on lab machines and build runners that take part in agentic software factories. It detects what each machine already has, proposes only what is missing, shows every command before it runs, and records what it installed so that it manages only its own installations.

It runs as an interactive terminal UI for developers and as a headless CLI for scripts and CI. It installs through Homebrew on macOS (the primary platform), Linux and Windows through WSL 2.

![The facman Review screen: the Homebrew path and the 33 numbered install commands it will run, in order, with dependency, tap, trust and sudo notes, followed by the consent line](docs/images/facman-review.png)

*The Review screen on an empty Mac: every command `facman` will run, in order. Nothing changes until you press `Enter`.*

## Contents

- [Why facman](#why-facman)
- [Project status](#project-status)
- [Install](#install)
- [Usage](#usage)
- [Tools facman installs](#tools-facman-installs)
- [Documentation](#documentation)
- [Contributing](#contributing)
- [License](#license)

## Why facman

A software factory depends on every machine having the same agents, languages and supporting tools. Installing them by hand drifts between machines, and a generic installer risks overwriting what a developer already set up. `facman` follows four rules:

| Rule | What it means in practice |
|---|---|
| **Detect first** | Every tool in the catalog is detected, with how it was installed: Homebrew, a vendor installer, npm, the OS or a version manager. |
| **Install only what is missing** | Existing installations are respected and never overwritten. A tool that is already present, from any source, satisfies the plan. |
| **Ask before changing anything** | The full, ordered list of commands is shown before anything runs. Pressing `Enter` on Review, or answering `y` to `apply`, is the consent, and it is recorded with the user and time. |
| **Manage only what it installed** | Each package has an ownership state (absent, managed, adopted, foreign, drifted, duplicate). Tools `facman` did not install are reported, not changed. |

The safest option is always the default. Riskier choices, such as exposing the Paperclip server beyond `localhost`, require an explicit opt-in. Third-party taps are trusted per item, never for the whole tap. `facman` refuses to run as root, as Homebrew does, and asks for `sudo` only for the individual steps that need it.

For the full purpose, audience and key decisions, read [INTENT.md](INTENT.md) and the [product summary](docs/product-summary.md).

## Project status

Increment 1 (MVP) is complete: the TUI and the headless commands `scan`, `plan`, `apply`, `status` and `doctor`, each with `--json`, on macOS, Linux and WSL 2 through Homebrew, and through npm for Paperclip. Later increments are designed and documented but not built yet. Their flags are recognized and exit with code 64, naming the increment that delivers them.

| Increment | Adds | State |
|---|---|---|
| 1 | TUI, `scan`, `plan`, `apply`, `status`, `doctor`, custom catalogs, Homebrew bootstrap | **Available** |
| 2 | Upgrade, uninstall, adopt, managed services, `-nop` | Planned |
| 3 | Configuration lists for unattended runs (`-cl`), `--set`, `--check` | Planned |
| 4 | Templates, schemas and `facman validate` | Planned |
| 5 | Per-tool setup flags (`-hs`, `-ps`, `-os`, `-ts`) and `export` | Planned |

The phased plan is in the [design](docs/design/software-factory-installer-design.md). The Increment 1 spec is archived in [specs/archive/261114-software-factory-manager/](specs/archive/261114-software-factory-manager/).

## Install

Requirements: macOS, Linux or WSL 2 on amd64 or arm64, and a normal (non-root) user account. Homebrew is not required in advance: if it is missing, `facman` offers to install it with the official installer.

### macOS disk image (DMG)

| Your Mac | Direct download (latest release) |
|---|---|
| Apple silicon (M1 or later) | [facman-macos-apple-silicon.dmg](https://github.com/stainedhead/software-factory-manager/releases/latest/download/facman-macos-apple-silicon.dmg) |
| Intel | [facman-macos-intel.dmg](https://github.com/stainedhead/software-factory-manager/releases/latest/download/facman-macos-intel.dmg) |

Disk images ship from v1.4.0 on; earlier releases have only the archives below. Not sure which Mac you have? Choose **About This Mac** in the Apple menu: it shows a **Chip** (Apple silicon) or a **Processor** (Intel).

`facman` is a command-line tool, so there is no app to drag to Applications. Open the disk image, then install from Terminal. Each image opens as its own volume, `/Volumes/facman-X.Y.Z` (v1.4.0 and v1.4.1 images open as `/Volumes/facman`, so eject one before opening the other, and use that path).

```sh
sudo mkdir -p /usr/local/bin
sudo cp /Volumes/facman-*/facman /usr/local/bin/facman     # or any directory on your PATH
sudo xattr -d com.apple.quarantine /usr/local/bin/facman   # see below
facman --version                                           # should be the release you downloaded
hdiutil detach /Volumes/facman-*                           # eject the disk image
```

If `cp` says that the target is not a directory, images of two releases are open: eject the older one and run it again. If `facman --version` prints an older release, `which -a facman` lists every copy on your `PATH`; the first one runs. A copy from the install script is in `~/.local/bin`.

The binary is not yet signed or notarized by Apple, so macOS blocks a copy downloaded with a browser until the `xattr` line removes its quarantine flag. "No such xattr" means the flag was not set, and is fine. To verify the download first, get `checksums.txt` from the same [release](https://github.com/stainedhead/software-factory-manager/releases/latest) and run `shasum -a 256 --ignore-missing -c checksums.txt` in the download folder.

### Install script (curl)

The quickest way onto a lab machine. The [install script](scripts/install/install.sh) detects macOS or Linux (WSL 2 included) and amd64 or arm64 (on Apple silicon it picks the native build, even under Rosetta), downloads the matching archive from the [latest release](https://github.com/stainedhead/software-factory-manager/releases/latest), verifies its SHA-256 against `checksums.txt`, and installs `facman` into `~/.local/bin`. It needs only `curl`, `tar` and `sha256sum` or `shasum`, and never needs root.

```sh
curl -fsSL https://raw.githubusercontent.com/stainedhead/software-factory-manager/main/scripts/install/install.sh | bash
```

To read the script before running it, download it first:

```sh
curl -fsSLO https://raw.githubusercontent.com/stainedhead/software-factory-manager/main/scripts/install/install.sh
less install.sh
bash install.sh --version X.Y.Z                   # pin a release; default: latest
bash install.sh --dir /usr/local/bin --sudo       # system-wide; sudo runs only for the copy
```

| Option | Environment variable | Default |
|---|---|---|
| `--version X.Y.Z` | `FACMAN_VERSION` | the latest release |
| `--dir DIR` | `FACMAN_INSTALL_DIR` | `~/.local/bin` |
| `--sudo` | `FACMAN_USE_SUDO=1` | off: a directory you cannot write to is an error, never a silent `sudo` |

Through a pipe, pass options after `bash -s --`, for example `curl -fsSL <url> | bash -s -- --version X.Y.Z`. If `~/.local/bin` is not on your `PATH`, the script prints the line to add. Release numbers are on the [releases page](https://github.com/stainedhead/software-factory-manager/releases). From v1.3.0 on, each release also carries its own copy of `install.sh`.

### Homebrew

> **Pending:** the `stainedhead/homebrew-tap` repository and its release token are not set up yet, so this does not work until the first release after that. Use the install script until then.

```sh
brew install --cask stainedhead/tap/facman
brew upgrade --cask facman                     # later releases
```

GoReleaser publishes a cask (`Casks/facman.rb`) to the tap on every release. Naming the cask in full also trusts that one item under Homebrew 6 tap trust, so no `brew trust` step is needed. The cask clears the macOS quarantine attribute after install, because the binary is not signed or notarized. On Linux it needs a Homebrew with cask support for Linux; if `brew install --cask` fails there, use the install script.

### Download a release archive

Release binaries are built by [GoReleaser](.goreleaser.yaml) when a `v*` tag is pushed, and published with a `checksums.txt` file on [GitHub Releases](https://github.com/stainedhead/software-factory-manager/releases) ([latest release](https://github.com/stainedhead/software-factory-manager/releases/latest)).

For Linux, WSL 2 and scripted installs, each release has one `.tar.gz` archive per platform. `<version>` is the tag without its leading `v` (tag `vX.Y.Z` gives `X.Y.Z`).

| Platform | Archive |
|---|---|
| macOS, Apple silicon | `facman_<version>_darwin_arm64.tar.gz` |
| macOS, Intel | `facman_<version>_darwin_amd64.tar.gz` |
| Linux and WSL 2, x86-64 | `facman_<version>_linux_amd64.tar.gz` |
| Linux and WSL 2, ARM64 | `facman_<version>_linux_arm64.tar.gz` |

```sh
# The latest release. To pin one, set VERSION=X.Y.Z instead.
VERSION=$(curl -fsSL -o /dev/null -w '%{url_effective}' https://github.com/stainedhead/software-factory-manager/releases/latest)
VERSION=${VERSION##*/v}
OS=darwin ARCH=arm64              # darwin or linux; amd64 or arm64
curl -LO "https://github.com/stainedhead/software-factory-manager/releases/download/v${VERSION}/facman_${VERSION}_${OS}_${ARCH}.tar.gz"
curl -LO "https://github.com/stainedhead/software-factory-manager/releases/download/v${VERSION}/checksums.txt"
shasum -a 256 --ignore-missing -c checksums.txt     # on Linux: sha256sum --ignore-missing -c checksums.txt
tar -xzf "facman_${VERSION}_${OS}_${ARCH}.tar.gz" facman
sudo install -m 0755 facman /usr/local/bin/facman  # or any directory on your PATH
facman --version
```

The binaries are static (`CGO_ENABLED=0`) and carry the release version in `facman --version`.

**macOS and unsigned binaries.** The binaries are not yet signed or notarized by Apple. Downloads made with `curl`, `wget`, the install script or Homebrew are not blocked. A file downloaded with a **web browser** gets the `com.apple.quarantine` attribute, and Gatekeeper then refuses to run it ("cannot be opened because the developer cannot be verified"). Clear the attribute on that one file, after checking it against `checksums.txt`:

```sh
xattr -d com.apple.quarantine facman     # the extracted binary; "No such xattr" means it was not quarantined
```

### Install from source

Requires Go 1.27 or later.

```sh
# Install the latest release into $(go env GOPATH)/bin (use @main for the newest code)
go install github.com/stainedhead/software-factory-manager/cmd/facman@latest

# Or run it from a checkout without installing
git clone https://github.com/stainedhead/software-factory-manager.git
cd software-factory-manager
go run ./cmd/facman scan
make build && bin/facman --version   # static binary at bin/facman
```

Binaries built with `go install`, `go run` or `make build` report the version `dev`. The [getting started guide](user-docs/getting-started.md) covers installation in detail.

## Usage

### Interactive: the TUI

Run `facman` with no arguments in a terminal. It walks through five screens:

| Screen | What happens |
|---|---|
| **Scan** | Detects every catalog tool, its version, path and how it was installed. Read-only. |
| **Plan** | Lists packages by state. Missing required packages start ticked and optional ones unticked. `space` toggles, `i` shows details, `/` filters. A language's build tools, linters and formatters are added automatically and shown as "needed by" it. |
| **Review** | Shows the exact commands in run order, with tap, trust and `sudo` notes. **`Enter` here is the consent, and the only key that gives it.** |
| **Run** | Runs the commands and shows progress. A step that needs `sudo` is handed the terminal so you type the password into it directly. |
| **Summary** | Lists what was installed, which tools need a sign-in, and where the logs are. |

![The facman Plan screen: a choose-one container runtime group, the local LLM hosts, then absent packages ticked as required or needed by a language, or unticked as optional](docs/images/facman-plan.png)

*The Plan screen: required packages start ticked, optional ones do not, and companions such as Maven and pnpm follow their language.*

### Headless: scripts and CI

| Command | Purpose | Changes the machine |
|---|---|---|
| `facman scan [--json]` | Report every catalog tool, its ownership state, version, path and provenance | No |
| `facman plan --profile P [--with ID] [--json]` | Print the exact, ordered commands that would install what profile `P` is missing | No |
| `facman apply --profile P [--with ID] [--dry-run] [--json]` | Show the plan, ask `Proceed? [y/N]`, run it and record every step | Yes, after `y` |
| `facman status [--json]` | List managed, adopted, foreign, drifted and duplicate packages | No |
| `facman doctor [--json]` | Check for link conflicts and untrusted taps; exits 2 when something needs fixing | No |

`--with <id>` adds an optional package (for example `--with python` or `--with colima`), and `--catalog <dir>` replaces the built-in catalog with your own. `plan` and `apply` require `--profile`; the TUI defaults to `agentic-factory`. Exit codes, state paths and environment variables are in [Configuration](user-docs/configuration.md), and worked examples are in [Usage examples](user-docs/usage-examples.md).

```sh
facman scan                                              # what is on this machine (read-only)
facman plan --profile agentic-factory --with python      # what would run (read-only)
facman apply --profile agentic-factory --with python     # run it after you confirm
facman status --json | jq -r '.packages[] | select(.state == "drifted") | .id'
```

### Unattended: configuration lists (Increment 3, planned)

Build machines get the same tools with no prompts. In the TUI, `s` saves the current selection as a configuration list, a YAML file you check into git. `facman apply --configuration-list <file>` (short form `-cl <file>`) then installs exactly that list without asking. The file is the consent, so any risky option must be stated in it explicitly. Unattended runs need passwordless `sudo` for steps that require it and fail early (exit 4) without it. See [Configuration lists](user-docs/configuration-list.md).

### Per-tool setup (Increment 5, planned)

After installation, setup flags seed each agent tool from files checked into your factory repo:

| Flag | Tool | Guide |
|---|---|---|
| `-hs`, `--hermes-setup` | Hermes Agent: model, tools, MCP servers, identity and skills | [Hermes setup](user-docs/hermes-setup.md) |
| `-ps`, `--paperclip-setup` | Paperclip: company, agents, projects and skills | [Paperclip setup](user-docs/paperclip-setup.md) |
| `-os`, `--orca-setup` | Orca: repositories, automations and skills | [Orca setup](user-docs/orca-setup.md) |
| `-ts`, `--t3-setup` | T3 Code: agent binaries and models | [T3 Code setup](user-docs/t3-setup.md) |

## Tools facman installs

This list is generated from the built-in catalog ([`catalog.yaml`](internal/adapter/catalogyaml/embedded/catalog.yaml)) and the `agentic-factory` profile, which includes the `base-dev` and `dev-languages` profiles. **On** tools start ticked; **Off** tools start unticked and are added in the TUI or with `--with <id>`. A tool already present on the machine is detected and left alone. A tool that cannot be installed on the current platform is shown as `unavailable-here` with a hint, and never blocks a run.

Install sources are Homebrew formulae and casks on both macOS and Linux unless noted.

### AI agents and agent tooling

| Tool | ID | Source | Default |
|---|---|---|---|
| Claude Code (CLI) | `claude-code` | Cask `claude-code` | On |
| Claude desktop app | `claude-desktop` | Cask `claude`; macOS only (host install hint on WSL) | On |
| GitHub Copilot CLI | `copilot-cli` | Cask `copilot-cli` | On |
| OpenAI Codex CLI | `codex` | Cask `codex` | On |
| Google Antigravity CLI (`agy`) | `antigravity-cli` | Cask `antigravity-cli` | On |
| Hermes Agent CLI (Nous Research) | `hermes-agent` | Formula `hermes-agent`; brings Python 3.14 | On |
| Orca agent IDE (Stably AI) | `orca` | Tap cask `stablyai/orca/orca`, trusted per item; macOS | On |
| Paperclip agent orchestration server | `paperclip` | npm `paperclipai`, with Node.js 24 installed first when needed; running it as a user service is planned (Increment 2) | On |
| GitHub Copilot app | `github-copilot-app` | Cask `github-copilot-app` | Off |
| T3 Code (beta) | `t3-code` | Cask `t3-code` | Off |
| Hermes desktop app (Nous Research) | `hermes-desktop` | Cask `hermes-desktop`; Apple silicon Macs with macOS 13+ only (host install hint on WSL) | Off |
| OpenCode | `opencode` | Formula `opencode` | Off |
| OMP (oh-my-pi) | `omp` | Tap formula `can1357/tap/omp`, trusted per item | Off |

Gemini CLI is detected but never installed: Antigravity CLI supersedes it.

### Developer basics

| Tool | ID | Source | Default |
|---|---|---|---|
| git | `git` | Formula `git` | On |
| GitHub CLI | `gh` | Formula `gh` | On |
| tmux | `tmux` | Formula `tmux` | On |
| SQLite CLI | `sqlite` | Formula `sqlite` | On |
| uv (Astral) | `uv` | Formula `uv` | On |
| jq | `jq` | Formula `jq` | On |
| ripgrep | `ripgrep` | Formula `ripgrep` | On |
| Visual Studio Code | `visual-studio-code` | Cask `visual-studio-code` on macOS; install hint on Linux and WSL | On |
| iTerm2 | `iterm2` | Cask `iterm2`; macOS only | On |

### Development languages

Each language brings its companions (build tools, linters, formatters), which are planned only when the language is selected. Details are in [Development languages](user-docs/development-languages.md).

| Language | ID | Source | Companions installed with it | Default |
|---|---|---|---|---|
| JavaScript (Node.js 24 LTS, npm) | `node` | Formula `node@24` | pnpm, ESLint, Prettier | On |
| TypeScript 7 (native `tsc`) | `typescript` | Formula `typescript` | Node.js | On |
| Java (Eclipse Temurin 25 LTS) | `java` | Cask `temurin@25` on macOS; formula `openjdk@25` on Linux | Maven, Gradle | On |
| Go | `go` | Formula `go` | golangci-lint | On |
| Rust (cargo, clippy, rustfmt) | `rust` | Formula `rust` | native toolchain (advisory) | On |
| Python 3.14 | `python` | Formula `python@3.14` | uv, Ruff | Off (on when Hermes Agent is selected) |
| Kotlin | `kotlin` | Formula `kotlin` | Java | Off |
| C# (.NET SDK) | `dotnet-sdk` | Cask `dotnet-sdk` on macOS; formula `dotnet` on Linux | | Off |
| C++ tools (CMake) | `cmake` | Formula `cmake` | Ninja, clang-format, native toolchain (advisory) | Off |
| Zig | `zig` | Formula `zig` | | Off |
| Elixir (with Erlang/OTP) | `elixir` | Formula `elixir` | | Off |
| Deno | `deno` | Formula `deno` | | Off |
| Bun | `bun` | Formula `bun` | | Off |
| Lua | `lua` | Formula `lua` | | Off |
| Carbon (experimental) | `carbon` | Reported only: nightly builds, no package | | Off |

A Node.js 24.11 or newer from nvm, fnm, asdf or Volta also satisfies `node`. The native toolchain (Xcode Command Line Tools on macOS, `build-essential` on Linux) cannot be installed through Homebrew; when it is missing, the plan shows a warning with the command to run and still installs the languages that need it.

### Language tooling and database clients

| Tool | ID | Source | Default |
|---|---|---|---|
| mise (per-project tool versions) | `mise` | Formula `mise` | Off |
| Yarn (classic 1.x) | `yarn` | Formula `yarn` | Off |
| ShellCheck | `shellcheck` | Formula `shellcheck` | Off |
| shfmt | `shfmt` | Formula `shfmt` | Off |
| PostgreSQL client (`psql`) | `psql` | Formula `libpq` | Off |
| SQL Server client (`sqlcmd`) | `sqlcmd` | Formula `sqlcmd` | Off |
| MySQL client | `mysql-client` | Formula `mysql-client` | Off |
| Redis client (`redis-cli`) | `redis-cli` | Formula `redis` | Off |
| MongoDB Shell (`mongosh`) | `mongosh` | Formula `mongosh` | Off |

### Cloud CLIs

| Tool | ID | Source | Default |
|---|---|---|---|
| AWS CLI v2 | `awscli` | Formula `awscli` | On |
| AWS Session Manager plugin | `session-manager-plugin` | Cask on macOS; install hint on Linux | Off |
| Google Cloud CLI | `gcloud-cli` | Cask `gcloud-cli` | Off |
| Azure CLI | `azure-cli` | Formula `azure-cli` | Off |

### Container runtime (choose one, or none)

Off by default. If any runtime is already present the group is satisfied, and `facman` never installs a second one.

| Tool | ID | Source |
|---|---|---|
| OrbStack | `orbstack` | Cask `orbstack`; macOS only |
| Colima, with the Docker CLI and Docker Compose | `colima` | Formulae `colima`, `docker`, `docker-compose` |
| Docker Desktop | `docker-desktop` | Cask `docker-desktop` on macOS; on WSL, install on the Windows host |

### Local LLM hosts (any, or none)

Off by default, and shown directly below the container runtime on the Plan screen. You can pick both. `facman` installs the program only: it does not start a server or download a model. See [Local LLM hosts](user-docs/local-llm-hosts.md).

| Tool | ID | Source |
|---|---|---|
| Ollama | `ollama` | Cask `ollama-app` on macOS 14+; cask `ollama-binary` on Linux and WSL |
| oMLX | `omlx` | Cask `omlx`; Apple silicon Macs with macOS 15+ only |

### Using your own catalog

The catalog is data, not code. Copy [the built-in catalog](internal/adapter/catalogyaml/embedded/) to a directory, edit it, and pass `--catalog <dir>` to any command or the TUI. Your catalog replaces the built-in one rather than merging with it, and it is validated strictly before anything runs. Review it like code: it decides which commands `facman` proposes. The format is in [Catalog format](docs/catalog-format.md), and the rules are in [Configuration: catalog directories](user-docs/configuration.md#catalog-directories).

## Documentation

### User guides ([user-docs/](user-docs/README.md))

| Guide | Covers |
|---|---|
| [Getting started](user-docs/getting-started.md) | Installing `facman`, the first scan, plan and install, and the TUI |
| [Usage examples](user-docs/usage-examples.md) | Scripting with `--json`, optional packages, custom catalogs, conflicts, the Homebrew bootstrap, Linux and WSL |
| [Configuration](user-docs/configuration.md) | Every flag, environment variable, state path and exit code |
| [Development languages](user-docs/development-languages.md) | The language entries, their companions and platform notes |
| [Local LLM hosts](user-docs/local-llm-hosts.md) | Ollama and oMLX: what is installed where, and first steps |
| [Field check](user-docs/field-check.md) | Verifying detection on real lab machines |
| [Configuration lists](user-docs/configuration-list.md) | Unattended runs with `-cl` (Increment 3) |
| [Templates and validation](user-docs/templates-and-validation.md) | Templates, schemas and `facman validate` (Increment 4) |
| [Hermes](user-docs/hermes-setup.md), [Paperclip](user-docs/paperclip-setup.md), [Orca](user-docs/orca-setup.md), [T3 Code](user-docs/t3-setup.md) setup | Per-tool setup flags (Increment 5) |

### Product and engineering ([docs/](docs/README.md))

| Document | Covers |
|---|---|
| [INTENT.md](INTENT.md) | Purpose, audience, scope, key decisions and non-goals on one page |
| [Product summary](docs/product-summary.md) | What the product is and why it exists |
| [Product details](docs/product-details.md) | Features, behaviour and requirements |
| [Technical details](docs/technical-details.md) | Components, data flow, interfaces and dependencies |
| [Catalog format](docs/catalog-format.md) | The catalog and profile YAML (`facman/v1`) and the state database |
| [Design](docs/design/software-factory-installer-design.md) | The full working design, package research and phased plan |
| [Architecture decision record](docs/architecture-decision-record.md) | Dated architectural decisions and their rationale |
| [Screenshots](docs/images/README.md) | The TUI images and how they are produced |

## Contributing

Contributions follow [AGENTS.md](AGENTS.md): Clean Architecture (`domain` ← `usecase` ← `adapter`/`cmd`, enforced by `make archcheck`), test-driven development, a README in every folder, and documentation updated in the same change as the code. Larger features go through the spec workflow in [specs/](specs/README.md).

```sh
make check        # fmt, lint, archcheck, doccheck and tests: run before every commit
make cover        # tests with coverage (target ≥ 80%)
make integration  # read-only checks against a real Homebrew
make build-all    # cross-compile darwin/linux × amd64/arm64 into bin/
```

Every pull request and push to `main` runs CI on Linux and macOS. A `v*` tag runs `make check` and publishes the release binaries. Workflows are described in [.github/WORKFLOWS.md](.github/WORKFLOWS.md).

| Folder | Holds |
|---|---|
| [cmd/facman/](cmd/facman/README.md) | Entry point: flags and wiring only |
| [internal/](internal/README.md) | The [domain](internal/domain/README.md), [usecase](internal/usecase/README.md) and [adapter](internal/adapter/README.md) layers, plus the [test kit](internal/testkit/README.md) |
| [docs/](docs/README.md) | Product, technical and design documentation |
| [user-docs/](user-docs/README.md) | User and operator guides |
| [specs/](specs/README.md) | Active feature specs, and completed ones in `specs/archive/` |
| [testdata/](testdata/README.md) | Test fixtures, including the simulated Homebrew |
| [scripts/](scripts/README.md) | Repository checks run by `make` |

## License

See [LICENSE](LICENSE).
