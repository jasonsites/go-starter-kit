package runtime

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jasonsites/go-starter-kit/config"
	"github.com/jasonsites/go-starter-kit/internal/app"
	"github.com/jasonsites/go-starter-kit/internal/logger"
)

func Run(ctx context.Context, path string) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	live, err := config.Open(ctx, path)
	if err != nil {
		return err
	}
	version := os.Getenv("APP_VERSION")
	if version == "" {
		version = "local"
	}
	log := logger.New(os.Stdout, func() config.Logger { return live.Current().Logger })
	slog.SetDefault(log.With("app", "go-starter-kit", "version", version))
	settings := live.Current()
	db, err := pgxpool.New(ctx, settings.DatabaseURL)
	if err != nil {
		return errors.New("Invalid database connection settings")
	}
	defer func() {
		db.Close()
		slog.Debug("PostgreSQL connection pool closed")
	}()
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	err = db.Ping(startup)
	cancel()
	if err != nil {
		return errors.New("Cannot connect to PostgreSQL")
	}
	application := app.New(app.Dependencies{
		DB:           db,
		NewID:        uuid.NewV7,
		DefaultLimit: func() int { return live.Current().HTTP.Router.Paging.DefaultLimit },
	})
	handler := application.Handler()
	listener, err := net.Listen("tcp", settings.HTTP.Addr)
	if err != nil {
		return err
	}
	slog.Info("listening", "address", listener.Addr().String())
	return serve(ctx, listener, handler, 10*time.Second)
}

func serve(ctx context.Context, listener net.Listener, handler http.Handler, grace time.Duration) error {
	server := &http.Server{
		Handler: handler, ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	var serveErr error
	select {
	case serveErr = <-done:
	case <-ctx.Done():
		slog.Info("Graceful shutdown started", "reason", context.Cause(ctx), "grace_period", grace.String())
	}
	shutdown, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	err := server.Shutdown(shutdown)
	if err != nil {
		slog.Warn("Graceful shutdown failed; forcing HTTP connections closed", "error", err)
		err = errors.Join(err, server.Close())
	} else {
		slog.Debug("HTTP server drained")
	}
	if serveErr == nil {
		serveErr = <-done
	}
	if errors.Is(serveErr, http.ErrServerClosed) {
		serveErr = nil
	}
	return errors.Join(serveErr, err)
}
