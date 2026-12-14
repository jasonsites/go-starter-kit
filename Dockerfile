# syntax=docker/dockerfile:1
FROM golang:1.27.5-alpine3.25 AS base
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download && go mod verify

FROM base AS migrate
RUN go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
COPY database/migrations ./database/migrations
ENTRYPOINT ["migrate", "-path", "database/migrations"]

FROM base AS dev
RUN apk add --no-cache gcc musl-dev \
    && go install github.com/air-verse/air@v1.67.6 \
    && go install gotest.tools/gotestsum@v1.13.0
COPY . .
CMD ["air", "-c", ".air.toml"]

FROM base AS build
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /go-starter-kit ./cmd/httpserver

FROM alpine:3.25.0 AS prod
WORKDIR /app
COPY --from=build /go-starter-kit ./
# Use the application's JSON defaults unless a runtime config is mounted.
RUN mkdir config && touch config/config.toml
USER 65532:65532
EXPOSE 9202
ENTRYPOINT ["/app/go-starter-kit"]
