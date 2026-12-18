# Context for AI-assisted development

## Goal

Build a small Go + Viper research PoC showing that a running service can reload a changed config file and notify an application component to reconnect to a database without restarting the process.

## Current design

- `main.go` at the project root wires the watcher, connector, HTTP endpoint, and graceful process lifetime.
- `config` owns config types, initial load, validation, Viper file watching, and the apply callback.
- `internal/handler` serves application and build information at `/` without exposing database configuration.
- `GET /` returns `app.name`, `commit`, `version`, `buildID`, and `buildDate`.
- `internal/database` is a logging connector placeholder. It deliberately does not create a real database connection.
- `config.example.yaml` is the committed sample configuration. `config.yaml` is a local copy and is ignored by Git.

## Invariants

- Invalid or unreadable updates must not replace the currently applied config.
- Identical configs must not trigger repeated reconnects.
- Never log database passwords or full DSNs.
- Apply a database change through the callback; do not make Viper itself responsible for managing database connections.
- Keep the sample runnable without external services.

## Suggested next steps

1. Add a real `database/sql` connector behind a small interface, selected by a config option.
2. Build and health-check a replacement pool before atomically swapping it for the active pool.
3. Add unit/integration tests for valid changes, invalid changes, duplicate events, and callback failures.
4. Document platform-specific file replacement behavior and secret management before production use.

## Working agreement for coding agents

- Keep this repository focused on config reload behavior.
- Explain behavior changes in README and keep config keys documented in `config.example.yaml`.
- Do not add a database dependency unless the task explicitly asks for a real connection.
- Do not print secrets or commit local credentials.
