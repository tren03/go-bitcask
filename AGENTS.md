# AGENTS.md

- Do not write code comments unless absolutely needed. Only comment a non-obvious invariant or a paper-specific detail. No doc comments on every exported symbol, and no narration of what the code does.
- Work in small steps. Build one part at a time and test it before moving on.
- Confirm design changes with the user before making them.
- Run `make vet`, `make test` and `gofmt -l .` after changes.
- Do not commit or push unless asked.
- Do not spawn goroutines for reads. Callers already run on their own goroutines.
- The core package never imports `cmd/` and never reads environment variables.
- Prefer verbose names that describe the concept over short abbreviations. Use a short phrase, not a cryptic word: `deletedAt` or `hasCurrent` over `dead` or `live`.
