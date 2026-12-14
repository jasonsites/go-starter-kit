package runtime

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jasonsites/go-starter-kit/config"
	"github.com/jasonsites/go-starter-kit/internal/app"
)

func Run(ctx context.Context, path string) error {
	settings, err := config.Load(path)
	if err != nil {
		return err
	}
	db, err := pgxpool.New(ctx, settings.DatabaseURL)
	if err != nil {
		return errors.New("invalid database connection settings")
	}
	defer db.Close()
	if err := db.Ping(ctx); err != nil {
		return errors.New("cannot connect to PostgreSQL")
	}
	handler := app.NewHandler(app.Dependencies{
		DB: db, NewID: uuid.NewV7,
		DefaultLimit: func() int { return settings.HTTP.Router.Paging.DefaultLimit },
	})
	server := &http.Server{Addr: settings.HTTP.Addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
