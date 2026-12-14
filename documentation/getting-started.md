# Getting started

Start with the [Docker quick start](../README.md#run-it). The example credentials are for local development only. Compose exposes the API on loopback and does not publish database ports. Set `API_PORT` to change the host port, or `COMPOSE_PROJECT_NAME` to run a second copy with isolated storage.

## Configuration

Run from the repository root. Viper reads [config/config.toml](../config/config.toml); nonempty environment overrides take precedence. Air rebuilds for Go changes, not TOML edits. To try live reload, change `defaultLimit` to `1` and request `/tasks` without a `limit`. Set `level` to `"debug"` to see the repository's selected limit.

| TOML | Environment | Behavior |
| --- | --- | --- |
| `logger.level` | `LOGGER_LEVEL` | Live: `debug`, `info`, `warn`, `error` |
| `logger.format` | `LOGGER_FORMAT` | Live: `styled` (colorized development output), `json`, or `text` |
| `logger.verbose` | `LOGGER_VERBOSE` | Live: include source locations |
| `http.router.paging.defaultLimit` | `HTTP_DEFAULT_LIMIT` | Live: integer from 1 to 100 |
| `http.addr` | `HTTP_ADDR` | Restart: defaults to `127.0.0.1:9202`; Compose sets `:9202` |
| `databaseURL` | `DATABASE_URL` | Restart: required PostgreSQL URL; provide credentials through the environment |

Use `docker compose logs -f --no-log-prefix api` to see the styled output without Compose's service prefix. The header shows the time, application, version (`APP_VERSION`, default `local`), severity, and message. Structured fields appear below it as indented JSON. Set `verbose = false` to hide source locations. Use `json` for log collectors or `text` for plain terminals.

Invalid edits leave the last valid configuration active. Changing an environment variable requires starting a new process. In Compose, add overrides to the API service's `environment` and recreate it. Do not commit secrets.

## Native commands

```sh
go mod verify
go vet ./...
go test -race ./...
go build -o out/go-starter-kit ./cmd/httpserver
```

Without `TEST_DATABASE_URL` the PostgreSQL tests skip. Use `docker compose run --build --rm test` for the full suite, or supply a dedicated, disposable database named `starter_test`. Never use an application connection string for tests.

To run natively, apply the SQL migrations to a **fresh** PostgreSQL database, export its `DATABASE_URL`, then run `go run ./cmd/httpserver`. For Compose development, `docker compose run --build --rm migrate` applies pending migrations. Add numbered `.up.sql` and `.down.sql` pairs in [database/migrations](../database/migrations) as the schema evolves.

## Make it yours

1. Create a new repository from the starter. Replace `github.com/jasonsites/go-starter-kit` in `go.mod` and Go imports with your module path. Update the Compose name, binary paths, and log application name together.
2. Start with [Project](../internal/modules/project) for a module that consumes a capability or [Task](../internal/modules/task) for one that shares a capability. Keep controllers, services, and repositories private. Add a migration and update the [HTTP tests](../internal/app/handler_test.go) alongside the contract.
3. Construct shared accessors first in [app.New](../internal/app/app.go), then register your module in the HTTP module list. Keep third-party clients at the application boundary and inject only the operations a consumer needs.
4. Run `go mod tidy`, repeat the native checks, and run the full suite before shipping.
