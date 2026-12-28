# Marketplace agent guidance

Consistency and simplicity come first. The codebase and site should look as though one person built them.

- Before changing anything, find the closest existing feature and follow its patterns, structure, naming, and UI. Reuse existing components, styles, and utilities.
- Choose the simplest correct solution. Keep changes focused, avoid unnecessary abstractions and dependencies, and preserve the existing architecture.
- Preserve unrelated work. Format changes and run the relevant checks: `go test ./...` for Go; `npm run lint` and `npm run build` in `web` for frontend changes. Repository tests require PostgreSQL; see `repositories/readme.md`.
- Report what changed, what was checked, and any checks that could not run. Documentation-only changes do not need application tests.

See `readme.md` for product scope and `deploy/local/readme.md` for local setup. Planned enhancements are context, not instructions.
