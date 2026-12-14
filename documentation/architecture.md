# Application architecture

The [entry point](../cmd/httpserver/main.go) turns termination signals into cancellation. The [runtime](../internal/runtime/runtime.go) loads settings, installs structured logging, verifies PostgreSQL connectivity, and serves the handler. On shutdown it stops accepting new work, allows up to ten seconds for requests to finish, then releases the connection pool.

## Assemble the application

[`app.New`](../internal/app/app.go) builds the Task accessor once, then supplies it to [Project](../internal/modules/project/module.go) and [Task](../internal/modules/task/module.go). Each module constructs its own private controller, service, and repository. [`Application.Handler`](../internal/app/handler.go) installs middleware and calls each module's `Register` method. It doesn't construct dependencies or look them up by name.

Construct shared capabilities in local variables before the modules that use them. This makes dependencies visible to the compiler. Project can register before Task because it needs the accessor, not Task's HTTP routes. Never pass the entire application into a module.

## Follow a project request

![Application layers](images/layers.png)

1. The [Project controller](../internal/modules/project/controller.go) decodes `POST /projects` and bounds the initial task count. Its [service](../internal/modules/project/service.go) validates the name and assigns a project ID.
2. The [Project repository](../internal/modules/project/repository.go) opens a transaction, inserts the project, then passes **that transaction** to `CreateForProject` for each initial task. A failure rolls back the entire operation.
3. The [Task accessor](../internal/modules/task/accessor.go) delegates to the same [mutator](../internal/modules/task/mutator.go) that handles standalone task creation. Task owns title validation, ID generation, and SQL. Project never writes the `tasks` table directly.
4. On `GET /projects/{id}?include=tasks`, the repository supplies its ordinary client to `ListForProject`. The [selector](../internal/modules/task/selector.go) scopes the query to one project **before** sorting and pagination. Without the expansion no task query runs.

The accessor accepts a [database client](../internal/database/client.go) with no transaction management methods. Only the caller decides when a transaction is necessary. The consuming repository defines the `TaskAccessor` interface. Introduce an accessor when a second module needs a capability; Project itself doesn't need one yet.

## Test at the boundary

Production and [full-request tests](../internal/app/handler_test.go) both use `app.New(deps).Handler()`. Production passes a pool and `uuid.NewV7`. Tests pass a transaction and can inject a deterministic ID function. [TestProjectRollback](../internal/app/project_test.go) fails the second task's ID generation and checks both collections. The transaction opened by Project becomes a savepoint inside the test transaction.

Use the same pattern for a network client: define the needed method at the consuming service, supply the real implementation at startup, and pass a fake in tests. Keep the fake local to the test. Each database test creates its own schema in a transaction and rolls it back rather than deleting shared data.

## Context and configuration

Pass `ctx` through every layer and use `slog.InfoContext`, `slog.DebugContext`, or `slog.ErrorContext`. The [handler](../internal/logger/logger.go) adds available `trace_id`, `tenant_id`, and `user_id` fields. Trusted upstream middleware can set them with `requestctx.With`; request headers alone do not establish identity. Authentication is not included.

The [configuration watcher](../config/live.go) watches the parent directory so editor file replacements work. It reads each candidate into a fresh Viper instance, validates it, keeps the active listener and database settings, and atomically publishes a snapshot. Logging and pagination consult the snapshot at use time. See [configuration](getting-started.md#configuration) for settings and precedence.
