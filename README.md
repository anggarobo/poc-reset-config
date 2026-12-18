# poc-reset-config

A proof of concept showing how Viper can watch a configuration file and notify an application to apply changes without restarting. It uses Go and Viper; `LogConnector` simulates a database reconnect without requiring a database server.

## Requirements

- Go 1.27.5 or later in the Go 1.27 release line. This is the minimum fixed version for the affected Go versions listed in the security advisory.

This repository contains one Go service, `poc-reset-config`. It has no Dockerfile, container build configuration, or published container image, so there are no container images in this repository to identify or update.

## Run

Create a local configuration file from the example:

```sh
cp config.example.yaml config.yaml
```

Then start the service:

```sh
go run .
```

You can pass a different configuration path as an argument:

```sh
go run . ./path/to/config.yaml
```

Change `database.host`, `database.port`, or another database field in `config.yaml`. The service logs `database reconnect requested` after accepting a change and keeps running until it receives Ctrl+C.

The `GET http://localhost:8080/` endpoint returns JSON with the application name and build metadata (`commit`, `version`, `buildID`, and `buildDate`). It does not expose database configuration.

Build metadata is omitted when unset, so local builds only return `app.name`. Set metadata at build time with linker flags when needed, for example:

```sh
go build -ldflags "-X main.commit=$(git rev-parse HEAD) -X main.version=1.0.0 -X main.buildID=local -X main.buildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)" -o poc-reset-config .
```

## How it works

1. `main.go` wires together the watcher, connector, HTTP endpoint, and graceful shutdown.
2. The `config` package loads and validates the initial configuration.
3. Viper's `WatchConfig` and `OnConfigChange` detect file changes.
4. New configuration is decoded and validated. Invalid configuration is rejected, leaving the active configuration unchanged.
5. The `ApplyFunc` callback runs only when values change. A successful callback makes the new configuration active.
6. `internal/database.LogConnector` shows where a real database reconnect would be integrated. A production implementation should create and verify a new pool before switching from the old pool and closing it.
7. `internal/handler` serves build information at `/` without exposing database configuration.

The callback runs on Viper's watcher goroutine and is serialized with a mutex. Avoid blocking it for long periods. A production implementation should add timeouts, watcher and pool shutdown, retries with backoff, and an atomic pool swap strategy.

## PoC limitations

This PoC demonstrates file reload and notification to the application layer. It does not open a real database connection. `config.yaml` is a local file and is ignored by Git. Never put production secrets in a committed configuration file.
