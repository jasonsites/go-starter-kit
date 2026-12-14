package task

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jasonsites/go-starter-kit/internal/database"
)

type repository struct {
	db     database.Client
	writes *mutator
}

const columns = "id, project_id, title, completed, created_at, updated_at"

func scan(row pgx.Row) (Task, error) {
	var t Task
	err := row.Scan(&t.ID, &t.ProjectID, &t.Title, &t.Completed, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Task{}, errNotFound
	}
	return t, err
}

func (p *repository) create(ctx context.Context, projectID *uuid.UUID, in Input) (Task, error) {
	return p.writes.create(ctx, p.db, projectID, in)
}

func (p *repository) get(ctx context.Context, id uuid.UUID) (Task, error) {
	return scan(p.db.QueryRow(ctx, `SELECT `+columns+` FROM tasks WHERE id=$1`, id))
}

func (p *repository) update(ctx context.Context, id uuid.UUID, in Input) (Task, error) {
	return scan(p.db.QueryRow(ctx, `UPDATE tasks SET title=$2,completed=$3,updated_at=now()
		WHERE id=$1 RETURNING `+columns, id, in.Title, in.Completed))
}

func (p *repository) delete(ctx context.Context, id uuid.UUID) error {
	tag, err := p.db.Exec(ctx, `DELETE FROM tasks WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errNotFound
	}
	return nil
}

func (p *repository) list(ctx context.Context, opts listOptions) ([]Task, error) {
	return selectPage(ctx, p.db, nil, opts)
}
