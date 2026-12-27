# Getting Started

This guide takes you from a clone of the repository to a machine with the agentic-factory toolset installed. It covers Increment 1 of `facman`, the **Agentic Software Factory Manager**: the TUI and the headless commands `scan`, `plan`, `apply`, `status` and `doctor`.

`facman` works the same way everywhere. It **detects** what is already installed and how it got there. It **proposes** only what is missing. It **asks** before it changes anything, and it then **manages only what it installed**. Nothing on your machine changes until you consent.

## 1. Before you start

| You need | Notes |
|---|---|
| macOS (Apple silicon or Intel), Linux (amd64 or arm64), or WSL 2 | macOS is the primary target. On Linux, GUI apps (casks) are offered only when a display is present. On WSL, Windows GUI apps are reported with their `winget` command for you to run on the Windows side. |
| A normal user account | `facman` refuses to run as root (exit 4), as Homebrew does. It asks for `sudo` itself only for steps that need it, by handing the terminal to that command. |
| Homebrew (optional) | If Homebrew is missing, `apply` and the TUI offer to install it as the first step of the plan. On Linux, Homebrew is found at `/home/linuxbrew/.linuxbrew` even when it is not on `PATH`. |
| Go 1.27 or later | Only for building from source. Release binaries need nothing. |
| Xcode Command Line Tools (macOS) | Homebrew needs them. `facman` reports when they are missing. |

## 2. Get `facman`

Pick one of five ways. Each gives the same static binary with no runtime dependencies. The [root README](../README.md#install) has the archive names and checksum steps in full.

### Install script (recommended)

```sh
curl -fsSL https://raw.githubusercontent.com/stainedhead/software-factory-manager/main/scripts/install/install.sh | bash
facman --version      # facman <version> (Agentic Software Factory Manager)
```

The script picks the archive for your OS (macOS or Linux, WSL 2 included) and CPU (amd64 or arm64; the native build on Apple silicon, even under Rosetta), downloads it from the latest GitHub release, checks its SHA-256 against the release's `checksums.txt`, and installs `facman` into `~/.local/bin`. It never needs root, and it stops before installing anything if the checksum does not match.

| You want | Run |
|---|---|
| A specific release | `bash install.sh --version X.Y.Z` (or `FACMAN_VERSION=X.Y.Z`), with a number from the [releases page](https://github.com/stainedhead/software-factory-manager/releases) |
| Another directory | `bash install.sh --dir ~/bin` (or `FACMAN_INSTALL_DIR`) |
| `/usr/local/bin` | `bash install.sh --dir /usr/local/bin --sudo`: `sudo` runs only for the copy. Without `--sudo`, a directory you cannot write to is an error. |
| Options through the pipe | `curl -fsSL <url> \| bash -s -- --version X.Y.Z` |
| To read the script first | `curl -fsSLO <url>`, read `install.sh`, then `bash install.sh` |

If `~/.local/bin` is not on your `PATH`, the script prints the `export PATH=…` line to add to your shell profile. On a build image, pin `--version` so the tool is as repeatable as the configuration list.

### Homebrew

> **Pending:** the tap (`stainedhead/homebrew-tap`) is not published yet. Until the first release after it is set up, use the install script.

```sh
brew install --cask stainedhead/tap/facman
brew upgrade --cask facman
```

Naming the cask in full trusts only that item under Homebrew 6 tap trust; never trust the whole tap for it. The cask removes the macOS quarantine attribute after install. On Linux, `brew install --cask` needs a Homebrew with Linux cask support; if it fails, use the install script.

### macOS disk image (DMG)

Download the disk image for your processor from the [latest release](https://github.com/stainedhead/software-factory-manager/releases/latest): `facman-macos-apple-silicon.dmg` (M1 or later) or `facman-macos-intel.dmg`. Disk images ship from v1.4.0 on; earlier releases have only `.tar.gz` archives. Open the image. Each image opens as its own volume, `/Volumes/facman-X.Y.Z` (v1.4.0 and v1.4.1 images open as `/Volumes/facman`, so eject one before opening the other, and use that path). Then in Terminal:

```sh
sudo mkdir -p /usr/local/bin
sudo cp /Volumes/facman-*/facman /usr/local/bin/facman
sudo xattr -d com.apple.quarantine /usr/local/bin/facman   # not signed by Apple yet; "No such xattr" is fine
facman --version                                           # should be the release you downloaded
hdiutil detach /Volumes/facman-*                           # eject the disk image
```

If the version is not the one you downloaded:

| Cause | Fix |
|---|---|
| Images of two releases are open; `cp` says the target is not a directory | Eject the older one in Finder, then copy again. |
| An older download was opened. Browsers name a second download `facman-macos-apple-silicon (1).dmg` | Open the newest file. The volume name shows its release. |
| Another copy runs first, such as one from the install script in `~/.local/bin` | `which -a facman` lists every copy; delete the old one. |

### Download an archive by hand

Download `facman_<version>_<os>_<arch>.tar.gz` and `checksums.txt` from the [releases page](https://github.com/stainedhead/software-factory-manager/releases), verify with `shasum -a 256 --ignore-missing -c checksums.txt` (Linux: `sha256sum`), extract `facman` and copy it onto your `PATH`.

**macOS: a binary downloaded by a web browser will not open.** `facman` is not yet signed or notarized by Apple, and browsers mark downloads with the `com.apple.quarantine` attribute, so Gatekeeper refuses to run it ("cannot be opened because the developer cannot be verified"). `curl`, `wget`, the install script and Homebrew do not have this problem. After verifying the checksum, clear the attribute on the extracted binary:

```sh
xattr -d com.apple.quarantine facman
```

Do not turn Gatekeeper off, and do not clear the attribute recursively on folders you did not check.

### Build from source

```sh
git clone https://github.com/stainedhead/software-factory-manager.git
cd software-factory-manager
make build
bin/facman --version
```

Copy `bin/facman` anywhere on your `PATH`. To build for every supported platform at once, run `make build-all`. It writes `bin/<os>-<arch>/facman` for darwin and linux, amd64 and arm64.

You can also run straight from the source tree without building (`go run ./cmd/facman scan`), or install into `$(go env GOPATH)/bin` with `go install github.com/stainedhead/software-factory-manager/cmd/facman@latest`. Binaries built with `go run`, `go install` and `make build` report the version `dev`.

## 3. First scan: see what you already have

`scan` is read-only. It checks every package in the built-in catalog and reports its **ownership state** and **provenance**, meaning how it got there:

```console
$ facman scan
Machine:  darwin/arm64
Homebrew: /opt/homebrew/bin/brew

PACKAGE                 STATE             PROVENANCE  VERSION  PATH
claude-code             absent            -           -        -
gh                      foreign           brew        2.62.0   /opt/homebrew/bin/gh
node                    foreign           nvm         22.11.0  /Users/you/.nvm/versions/node/v22.11.0/bin/node
paperclip               absent            -           -        -
…
```

| State | Meaning |
|---|---|
| `absent` | Not installed. `facman` can propose it. |
| `managed` | Installed by `facman`. It is recorded with the consent that allowed it. |
| `adopted` | Installed by someone else and taken over by you. Adopting arrives in Increment 2. |
| `foreign` | Installed some other way (your own `brew install`, nvm, a `.dmg`, the OS). `facman` never touches it. |
| `drifted` | Recorded as managed, but no longer where `facman` put it. |
| `duplicate` | Installed more than once. The scan says which copy wins on `PATH`. |
| `conflict` | Files that `facman` does not own sit where the install would write. `facman` refuses to install over them. |
| `unavailable-here` | Not installable on this platform, or not until a later increment. The reason is shown. |

Use `facman scan --json` for a machine-readable report (schema v1). The [usage examples](usage-examples.md#script-with-json) show how to query it.

## 4. Plan: see exactly what would run

`plan` is read-only too. It needs at least one profile. The built-in profiles are `agentic-factory` (the default for the TUI, which includes the other two), `base-dev` (developer basics) and `dev-languages` ([development languages](development-languages.md)).

```console
$ facman plan --profile agentic-factory
Plan (profiles: agentic-factory), 33 command(s) in order:
   1. claude-code        brew install --cask claude-code
   …
  10. orca               brew tap stablyai/orca
  11. orca               brew trust --cask stablyai/orca/orca   [after 10]
  12. orca               brew install --cask stablyai/orca/orca   [may ask for sudo; after 11]
  13. pnpm               brew install pnpm
  14. eslint             brew install eslint
  15. prettier           brew install prettier
  16. node               brew install node@24   [after 13, 14, 15]
  17. paperclip          npm install -g --legacy-peer-deps paperclipai   [after 16]
  …
```

Every line is the exact command `facman` would run, in order, with dependencies first. Optional packages, such as `opencode`, `omp`, `gcloud-cli`, `azure-cli` or a container runtime, are left out until you ask for them with `--with` (for example `--with gcloud-cli`, or `--with colima` to pick a member of the `container-runtime` choice group). Anything already present in any form is not planned again, with one exception: if Paperclip is selected and your Node.js is too old for it, `node@24` is installed next to yours, and the plan warns you ([details](configuration.md)).

## 5. Install: the TUI or `apply`

### The TUI (recommended on a workstation)

Run `facman` with no command in a terminal:

```sh
facman                               # profile agentic-factory
facman --profile base-dev            # another profile
facman --with gcloud-cli             # pre-tick an optional package
```

The TUI walks through five screens:

| Screen | What you do |
|---|---|
| **Scan** | Read what was found: machine, Homebrew, Node, counts by state, and findings. Press `Enter`. |
| **Plan** | The container runtime and local LLM hosts come first, then packages grouped by state. Missing required packages start ticked. Use `space` to tick or untick, `i` for details (source, which profile wants it, detections, conflict evidence), and `/` to filter. Press `Enter`. |
| **Review** | Every exact command, in order, with the sudo, tap, trust and "unverified script" marks. **`Enter` here is your consent and the only key that gives it.** `Esc` goes back. |
| **Run** | Progress for each command. A command that needs `sudo` gets the terminal so you can type your password into it directly. `Ctrl+C` asks, then stops after the current command. `facman` never kills a running command; a `sudo` step that has the terminal receives `Ctrl+C` itself, like any program you run. |
| **Summary** | What was installed, which tools need a sign-in, any line to add to your shell profile, and where the logs are. Press `q` to quit. |

![The Plan screen: 23 packages ticked, a choose-one container runtime, the unticked local LLM hosts Ollama and oMLX, absent packages marked required, optional or needed by a language, in a scrolling list](../docs/images/facman-plan.png)

*Plan: required packages start ticked, optional ones do not.*

![The Review screen: the native-toolchain warning, the Homebrew path and the 33 numbered install commands in run order, with the dependency, tap, trust and sudo notes, then the consent line](../docs/images/facman-review.png)

*Review: the exact commands, in order. `Enter` here is your consent.*

Both screenshots come from the real `facman` code in a 100-column terminal (46 rows for Plan, 64 for Review so the whole command list fits), run against a simulated Homebrew on an empty machine, so every package shows as absent. The Homebrew path shows `/opt/homebrew`, the Apple silicon default.

Review names the Homebrew it uses (`Homebrew: /opt/homebrew/bin/brew`): every `brew` command it lists runs that program, even if another `brew` comes first on your `PATH`.

`?` shows help on every screen. `q` quits with nothing changed at any point before Review. When stdout is not a terminal (for example `facman | cat`), `facman` prints its about text and exits 0 instead of opening the TUI.

### Headless `apply`

`apply` prints the same plan and asks once on the terminal:

```console
$ facman apply --profile base-dev
Plan (profiles: base-dev), 11 command(s) in order:
   1. git                brew install git
   …
  11. awscli             brew install awscli

Proceed? [y/N] y
==> [1] git: brew install git
…
Summary:
  git: installed
  …
  Node.js (LTS 24): installed

Add to your shell profile:
  export PATH="/opt/homebrew/opt/node@24/bin:$PATH"
```

The default is No. An empty line, `n`, end of input or `Ctrl+C` at the prompt, or `Ctrl+C` while the scan or plan is still running, changes nothing and exits 0. There is no `--yes`. `apply` needs a terminal on stdin and exits 64 otherwise. Prompt-free runs for build machines arrive with [configuration lists (`-cl`)](configuration-list.md) in Increment 3. Use `facman apply --profile base-dev --dry-run` to print the plan anywhere, change nothing, and skip the prompt.

Run the same `apply` again and it finds nothing to do (`Nothing to install.`, exit 0). If a run was interrupted, the next one finishes the remaining work.

## 6. Afterwards: status and doctor

```sh
facman status     # what facman manages, plus foreign, drifted and duplicate packages
facman doctor     # link conflicts and untrusted taps across the whole catalog; exit 2 if something needs fixing
```

Every install is written to the audit log in the state database, along with who consented and when. Each command's output goes to its own log file. See [Configuration, state and logs](configuration.md#state-and-logs) for where those live.

## 7. Next steps

- [Usage examples](usage-examples.md): scripting with `--json`, optional packages, custom catalogs, conflicts, the Homebrew bootstrap, and Linux and WSL.
- [Configuration](configuration.md): every flag, environment variable, path and exit code.
- Sign in to the tools the Summary lists (for example `claude`, `codex`, `copilot`). `facman` never handles credentials.

Back to [user-docs](README.md).
