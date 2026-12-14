# Optional host shortcuts for Docker Compose and Go.
default:
    just --list

serve:
    docker compose up --build api

down:
    docker compose --profile test down

migrate:
    docker compose run --build --rm migrate

test:
    docker compose run --build --rm test

check:
    go mod verify
    go vet ./...
    go test -race ./...

cover:
    mkdir -p out
    docker compose run --build --rm -v "$PWD/out:/reports" test go test -race -coverpkg=./internal/... -coverprofile=/reports/coverage.out ./...
    go tool cover -html=out/coverage.out -o out/coverage.html

build:
    go build -o out/go-starter-kit ./cmd/httpserver
