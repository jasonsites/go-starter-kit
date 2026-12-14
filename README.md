# go-starter-kit

A Go HTTP starter with a working task API, PostgreSQL migrations, and a full-request test suite. Follow one request from a [Chi controller](internal/task/controller.go) through a [service](internal/task/service.go) to a [pgx repository](internal/task/repository.go).

## Run it

From the repository root, with Docker Compose v2:

```sh
docker compose up --build api
```

Compose starts PostgreSQL 19, applies migrations, then starts the API under Air. Once the server logs `listening`, try this in another terminal:

```sh
curl -i http://localhost:9202/health
curl -i http://localhost:9202/tasks \
  -H 'Content-Type: application/json' -d '{"title":"Ship the first release"}'
curl 'http://localhost:9202/tasks?sort=completed,-created_at&limit=10'
```

The health check returns `204`. A successful create returns `201`, a `Location` header, and the new task. Use its URL to read (`GET`), replace (`PUT`), or delete (`DELETE`, `204`) the task. A replacement takes the same body as a create; omitted `completed` defaults to `false`.

| Input | Rules |
| --- | --- |
| `title` | Required string, 1–200 characters after trimming |
| `completed` | Boolean |
| `limit`, `offset` | 1–100 (default 20), nonnegative (default 0) |
| `sort` | Comma-separated `title`, `completed`, `created_at`, or `updated_at`. Prefix `-` for descending. Default `-created_at`; ID breaks ties. |

Invalid input returns `400`, for example `{"error":"title must contain 1 to 200 characters","pointer":"/title"}`. A missing task returns `404`. Responses carry `X-Trace-ID`.

## Test and build

```sh
docker compose run --build --rm test
docker build --target prod -t go-starter-kit:local .
docker compose --profile test down
```

Tests use the race detector and a separate, in-memory PostgreSQL service. Shutdown keeps development data. The production image runs as a non-root user. Supply `DATABASE_URL` and `HTTP_ADDR=:9202` and run migrations separately before starting it.

Go 1.27.5 or newer is required for native builds. `just` is optional; `just --list` shows the shortcuts. See [Getting started](documentation/getting-started.md) for configuration, development, and adapting the kit, and [Architecture](documentation/architecture.md) for the boundaries and test pattern.

This is a fresh starting point, not an in-place upgrade. The old `/domain/examples` envelope and database schema are not supported. Use a new volume; do not attach a PostgreSQL 17 data directory.

## License

[MIT](LICENSE.md) · Copyright (c) 2022 Jason Sites
