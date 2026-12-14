# Research: package names (checked 2026-12-14)

Checked against `Formula/<x>/<name>.rb` in Homebrew/homebrew-core, `Casks/<x>/<name>.rb` in Homebrew/homebrew-cask, and the npm registry.

| Item | Found | Notes |
|---|---|---|
| Temurin | casks `temurin`, `temurin@25`, `temurin@21` | `.pkg`, `depends_on :macos`; Temurin 25.0.5 |
| OpenJDK | formulae `openjdk`, `openjdk@25`, `openjdk@21` | `openjdk@25` keg-only; used on Linux |
| Maven, Gradle, Kotlin | formulae `maven`, `gradle`, `kotlin` | each `depends_on "openjdk"` |
| TypeScript 7 | formula `typescript` 7.0.2; npm `typescript` latest 7.0.2 | the formula builds the native Go `tsc`; npm `@typescript/native-preview` last published 2026-07-07; no `tsgo` formula |
| pnpm, Yarn | formulae `pnpm` (12.x), `yarn` (1.22.22, classic) | |
| ESLint, Prettier | formulae `eslint`, `prettier` | `depends_on "node"` |
| Go, golangci-lint | formulae `go`, `golangci-lint` | |
| Rust | formula `rust` (1.100) | installs cargo, clippy and rustfmt; `rustup` also exists |
| Zig | formula `zig` 0.17.1 | bundles LLVM/lld |
| .NET | cask `dotnet-sdk`; formula `dotnet` (11.0, Linux bottles) | |
| Python | formulae `python@3.14` (3.14.11), `python@3.15` | `hermes-agent` depends on `python@3.14` |
| Ruff, uv | formulae `ruff`, `uv` | |
| Carbon | no formula | experimental, nightly builds only |
| CMake, Ninja, clang-format | formulae of the same names | |
| Elixir | formula `elixir` 1.20.5 | depends on `erlang` |
| Deno, Bun, Lua, LuaRocks, mise | formulae of the same names | `bun` is in homebrew-core (1.4.5) |
| ShellCheck, shfmt | formulae of the same names | |
| psql | formula `libpq` (PostgreSQL 19, keg-only) | under `Formula/lib/` |
| sqlcmd | formula `sqlcmd` (go-sqlcmd 1.11) | |
| mysql | formula `mysql-client` (keg-only) | |
| redis-cli | formula `redis` (8.12) | also `valkey` |
| mongosh | formula `mongosh` (2.14) | depends on `node` |
| gcc (Linux toolchain alternative) | formula `gcc` | not used: Homebrew on Linux already needs a system compiler |
