package app

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jasonsites/go-starter-kit/internal/requestctx"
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
	r.Use(requestLog, middleware.Recoverer)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	components.TaskController().Register(r)
	return r
}

func requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := requestctx.From(r.Context())
		if id.TraceID == "" {
			id.TraceID = uuid.NewString()
		}
		ctx := requestctx.With(r.Context(), id)
		w.Header().Set("X-Trace-ID", id.TraceID)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		response := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(response, r.WithContext(ctx))
		slog.InfoContext(ctx, "request", "method", r.Method, "path", r.URL.Path, "status", response.Status(), "duration", time.Since(start))
	})
}
