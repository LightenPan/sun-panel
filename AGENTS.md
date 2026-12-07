# AGENTS.md

## Build artifacts

- Do not commit or push build artifacts, generated files, or local runtime data.
- This includes, but is not limited to:
  - `dist/`, `node_modules/`, `runtime/`
  - `service/assets/bindata.go`
  - `service/web/`, `service/database/`, `service/uploads/`, `service/custom/`, `service/plugins/`
  - compiled binaries (`sun-panel`, `*.exe`, `*.so`, `*.dll`, `*.a`, `*.o`), archives, logs, and local database files
- Commit only source code, configuration examples, documentation, and tests.
- Do not use `git add -f` to add ignored build output unless the user explicitly requests it.
- Before committing, inspect `git status --short` and confirm that no build artifact is staged.
