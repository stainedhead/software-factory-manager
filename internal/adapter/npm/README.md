# internal/adapter/npm

The npm install backend, for packages with no Homebrew path (Paperclip). npm itself comes from the catalog's `node` entry, which every npm-installed package requires.

| File | Contents |
|---|---|
| `backend.go` | `Backend` (`planning.Backend`, `conflicts.Backend`): `InstallActions` (one `npm install -g [--legacy-peer-deps] <package>[@<version>]`, built by `conflicts.InstallArgv`), `LinkPaths` (`detect.commands` under `{prefix}/bin`) |

Rules kept here:

- No sudo and no `--force`. `plan.Validate` rejects every other npm command.
- The global prefix is read through a function, because it changes when `facman` installs Homebrew or Node.js. The session sets it: npm's own prefix when the present Node.js is used, else the Homebrew prefix, where the `node@24` formula's npm installs.
- Installed npm packages are found by `NPMDetector` in [../detect](../detect/).

**Architecture.** Adapter: imports domain `catalog`, `plan` and the port packages it satisfies (`usecase/planning`, `conflicts`). Wired in `cmd/facman`. Related: [design §4a](../../../docs/design/software-factory-installer-design.md#4a-startup-bootstrap-homebrew-and-npm-j-2026-11-14). Back to [internal/adapter](../README.md).
