# Implementation notes: development languages

- **`requires` carries the companions.** Resolve already selects transitive requires, orders them first and shows "needed by"; no new relation was needed. Cost: a companion cannot be unticked alone (design §12 Q15).
- **`advisory` exists because of the native toolchain.** As a plain report-only requirement it made Rust `dependency-excluded` on a fresh machine, including a fresh Mac where step 1 (the Homebrew installer) installs the CLT. `excludedDep` now skips an advisory requirement that is only `unavailable-here`, and `advisoryWarnings` adds one `advisory-missing` warning per advisory entry with the planned dependents and the entry's hint. Validation allows `advisory` only on entries whose steps are all report-only.
- **JavaScript is the existing `node` entry.** `node` now requires `pnpm`, `eslint` and `prettier`, so machines that get Node only for Paperclip also get them. A separate JavaScript entry would have duplicated `node@24`.
- **Zig does not require the native toolchain.** It ships its own clang and lld.
- **Detection gotchas.** `/usr/bin/cc`, `c++`, `clang`, `clang++`, `make` and `python3` joined the CLT shim list. `/usr/bin/java` and `javac` are run only when `/Library/Java/JavaVirtualMachines/*.jdk` exists. Gradle and Kotlin have no version probe (each starts a JVM).
- **Summary PATH lines.** Only `node@24` gets one today; `openjdk@25` (Linux), `libpq` and `mysql-client` are keg-only and documented in the user guide. `post_install` is still parsed but unused.
