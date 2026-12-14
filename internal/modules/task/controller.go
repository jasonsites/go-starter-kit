package task

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jasonsites/go-starter-kit/internal/httpapi"
)

type controller struct {
	service      *service
	defaultLimit func() int
}

func respond(w http.ResponseWriter, r *http.Request, status int, value any, err error) {
	switch {
	case errors.Is(err, errNotFound), errors.Is(err, errProject):
		httpapi.Write(w, r, http.StatusNotFound, httpapi.Problem{Error: err.Error()})
	case errors.Is(err, ErrTitle):
		httpapi.Write(w, r, http.StatusBadRequest, httpapi.Problem{Error: ErrTitle.Error(), Pointer: "/title"})
	case err != nil:
		httpapi.InternalError(w, r, err)
	case status == http.StatusNoContent:
		w.WriteHeader(status)
	default:
		httpapi.Write(w, r, status, value)
	}
}

func (c *controller) create(w http.ResponseWriter, r *http.Request) {
	var projectID *uuid.UUID
	if chi.URLParam(r, "id") != "" {
		id, ok := httpapi.ID(w, r, "project")
		if !ok {
			return
		}
		projectID = &id
	}
	var in Input
	if !httpapi.Decode(w, r, &in) {
		return
	}
	t, err := c.service.create(r.Context(), projectID, in)
	if err == nil {
		w.Header().Set("Location", "/tasks/"+t.ID.String())
	}
	respond(w, r, http.StatusCreated, t, err)
}

func (c *controller) get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpapi.ID(w, r, "task")
	if !ok {
		return
	}
	t, err := c.service.get(r.Context(), id)
	respond(w, r, http.StatusOK, t, err)
}

func (c *controller) update(w http.ResponseWriter, r *http.Request) {
	id, ok := httpapi.ID(w, r, "task")
	if !ok {
		return
	}
	var in Input
	if !httpapi.Decode(w, r, &in) {
		return
	}
	t, err := c.service.update(r.Context(), id, in)
	respond(w, r, http.StatusOK, t, err)
}

func (c *controller) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := httpapi.ID(w, r, "task")
	if !ok {
		return
	}
	respond(w, r, http.StatusNoContent, nil, c.service.delete(r.Context(), id))
}

func (c *controller) list(w http.ResponseWriter, r *http.Request) {
	opts, err := parseList(r.URL.RawQuery, c.defaultLimit())
	if err != nil {
		httpapi.Write(w, r, http.StatusBadRequest, httpapi.Problem{Error: err.Error()})
		return
	}
	items, err := c.service.list(r.Context(), opts)
	respond(w, r, http.StatusOK, items, err)
}
