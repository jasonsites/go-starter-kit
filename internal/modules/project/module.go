// Package project owns project workflows. Only its HTTP registration is public.
package project

import (
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jasonsites/go-starter-kit/internal/database"
)

type Module struct {
	controller *controller
}

func New(db database.DB, tasks TaskAccessor, newID func() (uuid.UUID, error), defaultLimit func() int) *Module {
	repo := &repository{db: db, tasks: tasks}
	svc := &service{repo: repo, newID: newID}
	return &Module{controller: &controller{service: svc, defaultLimit: defaultLimit}}
}

func (m *Module) Register(r chi.Router) {
	r.Post("/projects", m.controller.create)
	r.Get("/projects", m.controller.list)
	r.Get("/projects/{id}", m.controller.get)
}
