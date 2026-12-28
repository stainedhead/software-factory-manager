# Catalog format and state database

The reference for the two formats `facman` reads and writes: the catalog and profile YAML (`apiVersion: facman/v1`), and the tables of the state database. It replaces §4 and §6 of the archived Increment 1 data dictionary as the place to look. The user-facing rules for `--catalog` directories (allow-lists, exit codes) are in [user-docs/configuration.md](../user-docs/configuration.md#catalog-directories). Back to [docs](README.md).

## Catalog directory

A catalog is a directory with one `catalog.yaml` and a `profiles/` folder with one `<name>.yaml` per profile. The embedded catalog is [internal/adapter/catalogyaml/embedded/](../internal/adapter/catalogyaml/embedded/). `--catalog <dir>` replaces it whole. The smallest working example is [testdata/catalogs/integration/](../testdata/catalogs/integration/).

Decoding is strict. An unknown key, a wrong type, or a value outside the allow-lists is exit 3 with `file:line:col` and the field path. The two exceptions are `service:` and `policy:`, which are kept opaque for later increments. Order is preserved from the YAML node order.

## `catalog.yaml`

```yaml
apiVersion: facman/v1
packages:
  <package id>:          # lowercase letters, digits and . _ + @ -, starting with a letter or digit
    display: <text>      # name shown in every screen
    category: <text>     # llm-host puts the entry in the Plan screen's local LLM hosts group
    kind: cli | gui      # required, except on a choice group
    platforms: [darwin, linux, wsl]   # optional: where the entry is offered at all
    arch: [arm64, amd64]              # optional: the CPUs it can be installed on (below)
    detect: { ... }      # how scan finds it (below)
    install: { ... }     # per platform, ordered steps (below)
    version_policy: track | pinned | delegate   # default track
    requires: [<id>, {package: <id>, min_version: "x.y"}]
    satisfies_if: { min_version: "24.11" }      # any install at or above counts as present
    reject_if: { version_lt: "2.0" }            # a found install below this is not the tool
    choice: [{id: <member>, platforms: [...], host_on: [wsl]}]   # a choice group (one of)
    satisfied_by_any_present: true              # a choice group is met by any member present
    sign_in_required: true                      # the Summary prints a sign-in step
    superseded_by: <id>                         # detection-only entry: never installed, reported foreign
    advisory: true                              # report-only entry whose absence warns instead of excluding dependents
    service: { ... }                            # opaque until Increment 2, except setup_cmd, which the Summary shows after an install
```

### `detect`

| Key | Meaning |
|---|---|
| `commands` | Bare executable names looked up on the absolute entries of `PATH` (no `/`, no `..`, no leading `-` or `.`) |
| `version` | `{cmd: [<one of commands>, args...], regex: '<RE2 with one group>'}`: the version probe. `cmd[0]` must be one of `commands` |
| `provenance` | A map of provenance to path glob, for example `brew-cask: "{brew_prefix}/Caskroom/claude-code*/**"`. Templates: `{brew_prefix}`, `{npm_prefix}`, `~`. Provenances: `brew`, `brew-cask`, `native`, `npm`, `nvm`, `fnm`, `asdf`, `volta`, `script`, `app-bundle`, `os` (and `unknown` when nothing matches) |
| `bundle_ids` | macOS app bundle IDs, found with Spotlight and `/Applications` |
| `npm_package` | The global npm package name |
| `winget_id` | The Windows-host package, for the WSL hint |

### `install`

`install` maps a platform key (`darwin`, `linux`, `wsl`) to an ordered list of steps. The first step whose backend this build implements is used; a `report` or `host-report` step makes the entry `unavailable-here` with its hint. A missing platform means the entry is not offered there (`unavailable-here`). `wsl` inherits `linux` for `cli` entries.

| Key | Meaning |
|---|---|
| `backend` | `brew-formula`, `brew-cask`, `npm` (a global `npm install -g`; the entry must require `node`, which brings npm), `report` or `host-report` (never install; show `hint`) |
| `id` | The formula, cask or npm package: `name` or `user/repo/name` for brew, never starting with `-` |
| `tap` | `user/repo`. A step with a tap must name an item of that tap (`stablyai/orca/orca` for `stablyai/orca`) |
| `trust` | `item`: grant tap trust for this one item only (`brew trust --cask <item>`). Whole-tap trust does not exist |
| `version` | A pin, used with `version_policy: pinned` |
| `hint` | Text shown for `report`/`host-report` steps |
| `post_install` | Lines the Summary shows after the install |
| `keg_only` | `true` on a `brew-formula` that links nothing. When a selected package needs a newer version than the one present, or an npm that works, the formula is installed next to the existing copy. Without it the package that needs it is excluded |
| `legacy_peer_deps` | `true` on an `npm` step adds `--legacy-peer-deps`, for a package whose global install is incomplete without it (Paperclip) |
| `link` | Rejected: `facman` never runs `brew link --force`; keg-only formulae go on `PATH` instead |

No value may contain a control character (escape, newline, tab and the like).

### `arch`

`arch` lists the CPUs (`arm64`, `amd64`) an entry's install steps work on. On any other CPU the entry is `unavailable-here` with a reason such as "needs Apple silicon (arm64); this machine is amd64". A `report` or `host-report` step keeps its own hint on every CPU. An unknown value, or `arch` on a choice group, is exit 3. The built-in `omlx` and `hermes-desktop` use it.

### `provides`

`provides` lists the packages an entry brings along, such as a desktop app that installs its own CLI. When the entry is selected and can be installed here, or is already installed, those packages are left out as `not-selected` with the reason "<entry> provides it". Naming one with `--with`, or ticking it again on the Plan screen, installs both. An item that another selected entry `requires` stays selected. An unknown ID, or an entry that provides itself, is exit 3. The built-in `hermes-desktop` provides `hermes-agent`.

### `advisory`

An entry with `advisory: true` must have only `report` or `host-report` install steps (exit 3 otherwise). When it is missing on this machine, the entries that `requires` it are still planned, and the plan carries one warning (code `advisory-missing`) that names them and shows the entry's hint. Without the flag, an unavailable requirement excludes its dependents as `dependency-excluded`. The built-in `native-toolchain` (Xcode CLT or `build-essential`) is advisory, so Rust and CMake are installed on a machine without a C compiler, with a warning.

## `profiles/<name>.yaml`

```yaml
apiVersion: facman/v1
profile: agentic-factory          # same rules as a package id
description: <text>
include: [base-dev]               # other profiles, unioned
packages:
  - jq                            # required
  - t3-code: { optional: true }   # off unless --with t3-code (or ticked in the TUI)
  - node: { version: "24" }
policy: { ... }                   # opaque in Increment 1
```

The built-in profiles are `agentic-factory` (includes `base-dev` and `dev-languages`), `base-dev` and `dev-languages`. `--profile` can repeat; the profiles are unioned. An unknown package ID, a cycle in `include` or `requires`, or conflicting pins is exit 3.

## State database

`<state dir>/state.db` is SQLite in WAL mode (pure Go, `modernc.org/sqlite`), readable with the system `sqlite3`. The state directory is listed in [user-docs/configuration.md](../user-docs/configuration.md#state-and-logs). Migrations are numbered and embedded in [internal/adapter/sqlite](../internal/adapter/sqlite/). Each runs in a `BEGIN IMMEDIATE` transaction, so simultaneous first launches are safe. `facman` never migrates down: a database with a newer `schema_version` is exit 4.

| Table | Columns | Notes |
|---|---|---|
| `meta` | `key`, `value` | `schema_version` (1), `machine_id` (random UUID), `last_manifest_rev` |
| `packages` | `id`, `state` (`managed` or `adopted`), `backend`, `backend_ref`, `installed_version`, `install_path`, `installed_at`, `installed_by`, `adopted_at`, `manifest_rev`, `scope` (`user`), `bootstrap` | Only what `facman` owns. Other states (`absent`, `foreign`, `drifted`, `duplicate`, `conflict`, `unavailable-here`) are computed per scan and never stored. The Homebrew bootstrap writes `id = 'homebrew'`, `backend = 'script'`, `bootstrap = 1` |
| `operations` | `id`, `started_at`, `finished_at`, `package_id`, `op`, `commands_json`, `exit_code`, `status`, `log_path`, `consent_by` | Append-only audit log, never pruned. A row is written `in_progress` before its command runs. A signal-killed command records `128 + signo`. An interrupted row is marked at the next launch |
| `detections` | `scanned_at`, `package_id`, `found`, `version`, `provenance`, `path` | The last 10 scans per package |
| `tap_trust` | `package_id`, `tap`, `item`, `granted_at`, `operation_id` | One row per item-trust grant |
| `services` | `package_id`, `manager`, `unit_path`, `port`, `exposure`, `last_health`, `last_backup_path` | Created empty; Increment 2 writes it |

Times are RFC 3339 UTC text. `consent_by` is `<os user>@<RFC 3339 time>`.
