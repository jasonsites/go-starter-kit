package app

import (
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jasonsites/go-starter-kit/internal/database"
	"github.com/jasonsites/go-starter-kit/internal/modules/project"
	"github.com/jasonsites/go-starter-kit/internal/modules/task"
)

type Dependencies struct {
	DB           database.DB
	NewID        func() (uuid.UUID, error)
	DefaultLimit func() int
}

type httpModule interface {
	Register(chi.Router)
}

type Application struct {
	modules []httpModule
}

// New constructs shared capabilities first. Neither feature depends on the
// other's HTTP module, so registration order is independent of construction.
func New(d Dependencies) *Application {
	tasks := task.NewAccessor(d.NewID)

	return &Application{modules: []httpModule{
		project.New(d.DB, tasks, d.NewID, d.DefaultLimit),
		task.New(d.DB, tasks, d.DefaultLimit),
	}}
}
