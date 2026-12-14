package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jasonsites/go-starter-kit/internal/httpapi"
	"github.com/jasonsites/go-starter-kit/internal/modules/task"
)

const maxInitialTasks = 100

type controller struct {
	service      *service
	defaultLimit func() int
}

func (c *controller) create(w http.ResponseWriter, r *http.Request) {
	// Decode each item separately: encoding/json omits array indexes in type errors.
	var body struct {
		Name  string            `json:"name"`
		Tasks []json.RawMessage `json:"tasks"`
	}
	if !httpapi.Decode(w, r, &body) {
		return
	}
	if len(body.Tasks) > maxInitialTasks {
		httpapi.Write(w, r, http.StatusBadRequest, httpapi.Problem{Error: fmt.Sprintf("Provide at most %d initial tasks", maxInitialTasks), Pointer: "/tasks"})
		return
	}
	in := input{Name: body.Name, Tasks: make([]task.Input, len(body.Tasks))}
	for i, raw := range body.Tasks {
		if p := httpapi.DecodeObject(bytes.NewReader(raw), &in.Tasks[i]); p != nil {
			p.Pointer = fmt.Sprintf("/tasks/%d%s", i, p.Pointer)
			httpapi.Write(w, r, http.StatusBadRequest, p)
			return
		}
	}
	result, err := c.service.create(r.Context(), in)
	var invalid invalidTask
	switch {
	case errors.Is(err, errName):
		httpapi.Write(w, r, http.StatusBadRequest, httpapi.Problem{Error: errName.Error(), Pointer: "/name"})
	case errors.As(err, &invalid):
		httpapi.Write(w, r, http.StatusBadRequest, httpapi.Problem{Error: invalid.Error(), Pointer: fmt.Sprintf("/tasks/%d/title", invalid.index)})
	case err != nil:
		httpapi.InternalError(w, r, err)
	default:
		w.Header().Set("Location", "/projects/"+result.ID.String())
		httpapi.Write(w, r, http.StatusCreated, result)
	}
}

func (c *controller) get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpapi.ID(w, r, "project")
	if !ok {
		return
	}
	q, limit, offset, err := httpapi.Query(r.URL.RawQuery, c.defaultLimit(), "include")
	if err != nil {
		httpapi.Write(w, r, http.StatusBadRequest, httpapi.Problem{Error: err.Error()})
		return
	}
	expand := q.Get("include") == "tasks"
	if len(q) > 0 && !expand {
		httpapi.Write(w, r, http.StatusBadRequest, httpapi.Problem{Error: "Use include=tasks to request a page of tasks"})
		return
	}
	result, err := c.service.get(r.Context(), id, options{IncludeTasks: expand, Limit: limit, Offset: offset})
	switch {
	case errors.Is(err, errNotFound):
		httpapi.Write(w, r, http.StatusNotFound, httpapi.Problem{Error: errNotFound.Error()})
	case err != nil:
		httpapi.InternalError(w, r, err)
	default:
		httpapi.Write(w, r, http.StatusOK, result)
	}
}

func (c *controller) list(w http.ResponseWriter, r *http.Request) {
	_, limit, offset, err := httpapi.Query(r.URL.RawQuery, c.defaultLimit(), "")
	if err != nil {
		httpapi.Write(w, r, http.StatusBadRequest, httpapi.Problem{Error: err.Error()})
		return
	}
	items, err := c.service.list(r.Context(), limit, offset)
	if err != nil {
		httpapi.InternalError(w, r, err)
		return
	}
	httpapi.Write(w, r, http.StatusOK, items)
}
