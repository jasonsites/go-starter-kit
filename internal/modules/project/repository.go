package project

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jasonsites/go-starter-kit/internal/database"
	"github.com/jasonsites/go-starter-kit/internal/modules/task"
)

// TaskAccessor describes only the operations Project needs from Task.
type TaskAccessor interface {
	CreateForProject(context.Context, database.Client, uuid.UUID, task.Input) (task.Task, error)
	ListForProject(context.Context, database.Client, uuid.UUID, int, int) ([]task.Task, error)
}

type repository struct {
	db    database.DB
	tasks TaskAccessor
}

type invalidTask struct{ index int }

func (e invalidTask) Error() string { return task.ErrTitle.Error() }

func (p *repository) create(ctx context.Context, id uuid.UUID, in input) (detail, error) {
	var out detail
	// The project and every initial task commit or roll back together.
	err := pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `INSERT INTO projects (id,name) VALUES ($1,$2)
			RETURNING id,name,created_at`, id, in.Name).Scan(&out.ID, &out.Name, &out.CreatedAt)
		if err != nil {
			return err
		}
		items := make([]task.Task, 0, len(in.Tasks))
		for i, entry := range in.Tasks {
			item, err := p.tasks.CreateForProject(ctx, tx, id, entry)
			if errors.Is(err, task.ErrTitle) {
				return invalidTask{index: i}
			}
			if err != nil {
				return err
			}
			items = append(items, item)
		}
		out.Tasks = &items
		return nil
	})
	if err != nil {
		return detail{}, err
	}
	return out, nil
}

func (p *repository) get(ctx context.Context, id uuid.UUID, opts options) (detail, error) {
	var out detail
	err := p.db.QueryRow(ctx, `SELECT id,name,created_at FROM projects WHERE id=$1`, id).
		Scan(&out.ID, &out.Name, &out.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return detail{}, errNotFound
	}
	if err != nil {
		return detail{}, err
	}
	if opts.IncludeTasks {
		items, err := p.tasks.ListForProject(ctx, p.db, id, opts.Limit, opts.Offset)
		if err != nil {
			return detail{}, err
		}
		out.Tasks = &items
	}
	return out, nil
}

func (p *repository) list(ctx context.Context, limit, offset int) ([]project, error) {
	rows, err := p.db.Query(ctx, `SELECT id,name,created_at FROM projects
		ORDER BY created_at DESC,id LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[project])
}
