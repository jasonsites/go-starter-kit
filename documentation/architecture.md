# Application architecture

The [entry point](../cmd/httpserver/main.go) turns termination signals into cancellation. The [runtime](../internal/runtime/runtime.go) loads settings, installs structured logging, verifies PostgreSQL connectivity, and serves the handler. On shutdown it stops accepting new work, allows up to ten seconds for requests to finish, then releases the connection pool.

## Follow a request

![Application layers](images/layers.png)

1. The [router](../internal/app/handler.go) establishes request identity and records status and duration. The [controller](../internal/task/controller.go) handles HTTP and converts input into typed values. [List parsing](../internal/task/query.go) rejects unknown fields, duplicates, and invalid pagination.
2. The [service](../internal/task/service.go) normalizes titles, validates input, and assigns an ID on create. Its repository contract contains no HTTP or pgx types.
3. The [repository](../internal/task/repository.go) executes parameterized SQL. Sort identifiers come from an allowlist, not raw query text. It maps a missing row to a domain error; the controller translates that into a `404`.

## Test at the boundary

Production and [full-request tests](../internal/app/handler_test.go) both call `app.NewHandler`. Production passes a pool and `uuid.NewV7`. Tests pass a transaction and can inject a deterministic ID function. This exercises real routing, validation, business logic, and SQL without having to replace a layer to control an external call.

Use the same pattern for a network client: define the needed method at the consuming service, supply the real implementation at startup, and pass a fake in tests. Keep the fake local to the test. Each database test creates its own schema in a transaction and rolls it back rather than deleting shared data.

## Context and configuration

Pass `ctx` through every layer and use `slog.InfoContext`, `slog.DebugContext`, or `slog.ErrorContext`. The [handler](../internal/logger/logger.go) adds available `trace_id`, `tenant_id`, and `user_id` fields. Trusted upstream middleware can set them with `requestctx.With`; request headers alone do not establish identity. Authentication is not included.

The [configuration watcher](../config/live.go) watches the parent directory so editor file replacements work. It reads each candidate into a fresh Viper instance, validates it, keeps the active listener and database settings, and atomically publishes a snapshot. Logging and pagination consult the snapshot at use time. See [configuration](getting-started.md#configuration) for settings and precedence.
