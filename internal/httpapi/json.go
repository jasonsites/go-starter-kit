// Package httpapi handles the wire conventions shared by HTTP controllers.
package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Problem struct {
	Error   string `json:"error"`
	Pointer string `json:"pointer,omitempty"`
}

func Write(w http.ResponseWriter, r *http.Request, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.ErrorContext(r.Context(), "Write response", "error", err)
	}
}

func InternalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "Request failed", "error", err)
	Write(w, r, http.StatusInternalServerError, Problem{Error: "Internal server error"})
}

func Decode(w http.ResponseWriter, r *http.Request, dest any) bool {
	if p := DecodeObject(http.MaxBytesReader(w, r.Body, 1<<20), dest); p != nil {
		Write(w, r, http.StatusBadRequest, p)
		return false
	}
	return true
}

// DecodeObject applies the same rules to a whole request and a nested object.
func DecodeObject(src io.Reader, dest any) *Problem {
	dec := json.NewDecoder(src)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dest); err != nil || dec.Decode(new(any)) != io.EOF {
		p := Problem{Error: "Expected a single JSON object"}
		var field *json.UnmarshalTypeError
		if errors.As(err, &field) && field.Field != "" {
			p = Problem{Error: "Invalid field type", Pointer: "/" + strings.ReplaceAll(field.Field, ".", "/")}
		}
		return &p
	}
	return nil
}

func ID(w http.ResponseWriter, r *http.Request, resource string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Write(w, r, http.StatusBadRequest, Problem{Error: "Invalid " + resource + " ID"})
	}
	return id, err == nil
}
