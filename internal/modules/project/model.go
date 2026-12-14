package project

import (
	"time"

	"github.com/google/uuid"
	"github.com/jasonsites/go-starter-kit/internal/modules/task"
)

type input struct {
	Name  string `validate:"required,max=200"`
	Tasks []task.Input
}

type project struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type detail struct {
	project
	// Omit when not requested, but return [] for an expanded empty project.
	Tasks *[]task.Task `json:"tasks,omitempty"`
}

type options struct {
	IncludeTasks  bool
	Limit, Offset int
}
