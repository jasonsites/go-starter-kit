package resolver

import (
	"github.com/google/uuid"
	"github.com/jasonsites/go-starter-kit/internal/task"
)

// Config permits substituting components when constructing an application.
type Config struct {
	DB           task.DB
	NewID        func() (uuid.UUID, error)
	DefaultLimit func() int
	Repository   task.Repository
	Service      task.Operations
	Controller   *task.Controller
}

// Resolver builds and caches components during single-threaded startup.
type Resolver struct{ config Config }

func NewResolver(c Config) *Resolver { return &Resolver{config: c} }

func (r *Resolver) TaskRepository() task.Repository {
	if r.config.Repository == nil {
		r.config.Repository = task.NewRepository(r.config.DB)
	}
	return r.config.Repository
}

func (r *Resolver) TaskService() task.Operations {
	if r.config.Service == nil {
		r.config.Service = task.NewService(r.TaskRepository(), r.config.NewID)
	}
	return r.config.Service
}

func (r *Resolver) TaskController() *task.Controller {
	if r.config.Controller == nil {
		r.config.Controller = task.NewController(r.TaskService(), r.config.DefaultLimit)
	}
	return r.config.Controller
}
