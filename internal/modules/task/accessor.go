package task

import (
	"context"

	"github.com/google/uuid"
	"github.com/jasonsites/go-starter-kit/internal/database"
)

// Accessor exposes only project-scoped operations. It has no pool of its own:
// the caller supplies the client, including any transaction already in progress.
type Accessor struct {
	writes *mutator
}

func NewAccessor(newID func() (uuid.UUID, error)) *Accessor {
	return &Accessor{writes: &mutator{newID: newID}}
}

func (a *Accessor) CreateForProject(ctx context.Context, db database.Client, projectID uuid.UUID, in Input) (Task, error) {
	return a.writes.create(ctx, db, &projectID, in)
}

func (a *Accessor) ListForProject(ctx context.Context, db database.Client, projectID uuid.UUID, limit, offset int) ([]Task, error) {
	return selectPage(ctx, db, &projectID, listOptions{Limit: limit, Offset: offset, Sort: defaultSort()})
}
