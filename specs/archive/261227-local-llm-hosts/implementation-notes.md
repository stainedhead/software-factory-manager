# Implementation notes: local LLM hosts

- **The group is a category, not a catalog structure.** The TUI pulls category `llm-host` (`catalog.CategoryLLMHost`) out of the state sections. A choice group is single-select, and a new multi-select group type would touch resolve, planning and the format for no gain here.
- **`arch` applies to installable steps only.** A `report` step is checked first, so Linux shows oMLX's own hint and not a CPU message.
- **oMLX is `kind: cli`** although it has an app. A `gui` entry on headless Linux says "no display", and on WSL it points to the Windows host; both would be wrong.
- **An unknown CPU does not match `arch`.** The platform probe always fills it in, so this only affects a broken probe.
- **Not tested on real hardware.** The plans run against the simulated Homebrew. The two bundle IDs come from the cask sources, and a real install on a lab Mac is still to do.
