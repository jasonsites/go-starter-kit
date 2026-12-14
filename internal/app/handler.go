package app

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jasonsites/go-starter-kit/internal/resolver"
	"github.com/jasonsites/go-starter-kit/internal/task"
)

type Dependencies struct {
	DB           task.DB
	NewID        func() (uuid.UUID, error)
	DefaultLimit func() int
}

func NewHandler(d Dependencies) http.Handler {
	components := resolver.NewResolver(resolver.Config{DB: d.DB, NewID: d.NewID, DefaultLimit: d.DefaultLimit})
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	components.TaskController().Register(r)
	return r
}
