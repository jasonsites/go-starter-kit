package task

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jasonsites/go-starter-kit/internal/database"
)

type mutator struct {
	newID func() (uuid.UUID, error)
}

func (m *mutator) create(ctx context.Context, db database.Client, projectID *uuid.UUID, in Input) (Task, error) {
	if err := in.normalize(); err != nil {
		return Task{}, err
	}
	id, err := m.newID()
	if err != nil {
		return Task{}, err
	}
	slog.DebugContext(ctx, "creating task", "task_id", id)
	t, err := scan(db.QueryRow(ctx, `INSERT INTO tasks (id,project_id,title,completed)
		VALUES ($1,$2,$3,$4) RETURNING `+columns, id, projectID, in.Title, in.Completed))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "tasks_project_id_fkey" {
		return Task{}, errProject
	}
	return t, err
}
