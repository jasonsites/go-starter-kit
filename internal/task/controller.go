package task

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Operations interface {
	Create(context.Context, Input) (Task, error)
	Get(context.Context, uuid.UUID) (Task, error)
	List(context.Context, ListOptions) ([]Task, error)
	Update(context.Context, uuid.UUID, Input) (Task, error)
	Delete(context.Context, uuid.UUID) error
}

type Controller struct {
	service      Operations
	defaultLimit func() int
}

func NewController(service Operations, defaultLimit func() int) *Controller {
	return &Controller{service: service, defaultLimit: defaultLimit}
}

func (c *Controller) Register(r chi.Router) {
	r.Get("/tasks", c.list)
	r.Post("/tasks", c.create)
	r.Get("/tasks/{id}", c.get)
	r.Put("/tasks/{id}", c.update)
	r.Delete("/tasks/{id}", c.delete)
}

func write(w http.ResponseWriter, r *http.Request, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.ErrorContext(r.Context(), "write response", "error", err)
	}
}

type problem struct {
	Error   string `json:"error"`
	Pointer string `json:"pointer,omitempty"`
}

func respond(w http.ResponseWriter, r *http.Request, status int, value any, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		write(w, r, http.StatusNotFound, problem{Error: ErrNotFound.Error()})
	case errors.Is(err, ErrTitle):
		write(w, r, http.StatusBadRequest, problem{Error: ErrTitle.Error(), Pointer: "/title"})
	case err != nil:
		slog.ErrorContext(r.Context(), "task operation failed", "error", err)
		write(w, r, http.StatusInternalServerError, problem{Error: "internal server error"})
	case status == http.StatusNoContent:
		w.WriteHeader(status)
	default:
		write(w, r, status, value)
	}
}

func input(w http.ResponseWriter, r *http.Request) (Input, bool) {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	var in Input
	if err := dec.Decode(&in); err != nil || dec.Decode(new(any)) != io.EOF {
		p := problem{Error: "expected a single task object"}
		var field *json.UnmarshalTypeError
		if errors.As(err, &field) && field.Field != "" {
			p = problem{Error: "invalid field type", Pointer: "/" + field.Field}
		}
		write(w, r, http.StatusBadRequest, p)
		return Input{}, false
	}
	return in, true
}

func taskID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		write(w, r, http.StatusBadRequest, problem{Error: "invalid task ID"})
	}
	return id, err == nil
}

func (c *Controller) create(w http.ResponseWriter, r *http.Request) {
	in, ok := input(w, r)
	if !ok {
		return
	}
	t, err := c.service.Create(r.Context(), in)
	if err == nil {
		w.Header().Set("Location", "/tasks/"+t.ID.String())
	}
	respond(w, r, http.StatusCreated, t, err)
}

func (c *Controller) get(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	t, err := c.service.Get(r.Context(), id)
	respond(w, r, http.StatusOK, t, err)
}

func (c *Controller) update(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	in, ok := input(w, r)
	if !ok {
		return
	}
	t, err := c.service.Update(r.Context(), id, in)
	respond(w, r, http.StatusOK, t, err)
}

func (c *Controller) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	respond(w, r, http.StatusNoContent, nil, c.service.Delete(r.Context(), id))
}

func (c *Controller) list(w http.ResponseWriter, r *http.Request) {
	opts, err := parseList(r.URL.RawQuery, c.defaultLimit())
	if err != nil {
		write(w, r, http.StatusBadRequest, problem{Error: err.Error()})
		return
	}
	items, err := c.service.List(r.Context(), opts)
	respond(w, r, http.StatusOK, items, err)
}
