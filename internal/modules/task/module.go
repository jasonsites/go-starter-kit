// Package task owns the task HTTP endpoints and the task operations shared
// with other modules. A caller can use the accessor without building HTTP.
package task

import (
	"github.com/go-chi/chi/v5"
	"github.com/jasonsites/go-starter-kit/internal/database"
)

type Module struct {
	controller *controller
}

func New(db database.Client, tasks *Accessor, defaultLimit func() int) *Module {
	repo := &repository{db: db, writes: tasks.writes}
	svc := &service{repo: repo}
	return &Module{controller: &controller{service: svc, defaultLimit: defaultLimit}}
}

func (m *Module) Register(r chi.Router) {
	c := m.controller
	r.Get("/tasks", c.list)
	r.Post("/tasks", c.create)
	r.Get("/tasks/{id}", c.get)
	r.Put("/tasks/{id}", c.update)
	r.Delete("/tasks/{id}", c.delete)
	r.Post("/projects/{id}/tasks", c.create)
}
