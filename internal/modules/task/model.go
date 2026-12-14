package task

import (
	"errors"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type Task struct {
	ID        uuid.UUID  `json:"id"`
	ProjectID *uuid.UUID `json:"project_id,omitempty"`
	Title     string     `json:"title"`
	Completed bool       `json:"completed"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type Input struct {
	Title     string `json:"title" validate:"required,max=200"`
	Completed bool   `json:"completed"`
}

var (
	validate    = validator.New()
	ErrTitle    = errors.New("Title must contain 1 to 200 characters")
	errNotFound = errors.New("Task not found")
	errProject  = errors.New("Project not found")
)

func (in *Input) normalize() error {
	in.Title = strings.TrimSpace(in.Title)
	if validate.Struct(in) != nil || strings.ContainsRune(in.Title, 0) {
		return ErrTitle
	}
	return nil
}
