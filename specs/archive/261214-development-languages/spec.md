# Spec: development languages in the catalog

## Request (J, 2026-12-14)

The first build installed no languages. Add them:

- **On by default:** Java (Temurin), JavaScript, TypeScript 7, Go, Rust.
- **Off by default:** Kotlin, C#, Zig, Python, Carbon, C++ tools (cmake, ninja), SQL tools (psql, sqlcmd), plus Elixir, Deno, Bun, Node/npm, Lua, more data-store clients (sqlite3, mysql, redis-cli, mongosh) and GitHub tools (git, gh).
- When a language is selected, auto-resolve and show its native toolchain, build tools, linters and formatters as dependencies, installed only after consent.
- Drop Goose as an entry: it is installed with mise, so add mise.

## Acceptance criteria

1. A `dev-languages` profile, included by `agentic-factory`, lists every language above with the requested default.
2. Each language's companions are its `requires`: they are selected only with it and shown as "needed by" it.
3. A missing native toolchain never blocks a language; the plan warns once with the install command.
4. Agent tools that need Python (Hermes Agent) pull it in.
5. Every install ID exists in homebrew-core or homebrew-cask today; Carbon is report-only.
6. macOS shims (`/usr/bin/cc`, `python3`, `java` and the like) are never run when they would open an install dialog.
7. `make check` passes; design, user-docs, ADR and READMEs are updated in the same change.

## Non-goals

- The npm backend (Increment 2). Every new entry has a Homebrew path.
- Untickable companions (design §12 Q15).
- Printing `PATH` lines for keg-only `openjdk@25`, `libpq` and `mysql-client` (the Summary does it only for `node@24`).
