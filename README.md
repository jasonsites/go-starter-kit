# go-starter-kit

A Go HTTP starter with Project and Task modules, PostgreSQL migrations, and full-request tests. See how [one project request](documentation/architecture.md#follow-a-project-request) creates records in both modules without exposing either module's service or repository.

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

Invalid input returns `400`, for example `{"error":"Title must contain 1 to 200 characters","pointer":"/title"}`. A missing task returns `404`. Responses carry `X-Trace-ID`.

## Try a cross-module transaction

```sh
curl -i http://localhost:9202/projects \
  -H 'Content-Type: application/json' \
  -d '{"name":"Release","tasks":[{"title":"Review changes"},{"title":"Publish"}]}'
```

Copy the returned `Location` (for example, `/projects/<uuid>`) into `project` below:

```sh
project=/projects/REPLACE_WITH_ID
curl "http://localhost:9202${project}?include=tasks&limit=10"
curl -i "http://localhost:9202${project}/tasks" \
  -H 'Content-Type: application/json' -d '{"title":"Send release notes"}'
curl http://localhost:9202/projects
```

`POST /projects` accepts a trimmed `name` (1–200 characters) and up to 100 initial tasks. It returns the created project and tasks, or saves nothing if any task fails. Try a blank second title: the error points to `/tasks/1/title`.

`GET /projects` lists projects without tasks. `GET /projects/{id}` only loads tasks when `include=tasks` is present; `limit` and `offset` then page through that project's tasks. `GET /tasks` includes both standalone and project tasks. Updating a task preserves its `project_id`.

## Test and build

```sh
docker compose run --build --rm test
docker build --target prod -t go-starter-kit:local .
docker compose --profile test down
```

Tests use the race detector and a separate, in-memory PostgreSQL service. Shutdown keeps development data. The production image runs as a non-root user and defaults to JSON logging rather than the development `styled` format. Supply `DATABASE_URL` and `HTTP_ADDR=:9202` and run migrations separately before starting it. To live-reload production settings, mount a directory containing `config.toml` at `/app/config`.

Go 1.27.5 or newer is required for native builds. `just` is optional; `just --list` shows the shortcuts. See [Getting started](documentation/getting-started.md) for configuration, development, and adapting the kit, and [Architecture](documentation/architecture.md) for the boundaries and test pattern.

This is a fresh starting point, not an in-place upgrade. The old `/domain/examples` envelope and database schema are not supported. Use a new volume; do not attach a PostgreSQL 17 data directory.

## License

[MIT](LICENSE.md) · Copyright (c) 2022 Jason Sites
