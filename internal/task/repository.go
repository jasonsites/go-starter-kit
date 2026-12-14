package task

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// DB accepts both a connection pool and a transaction.
type DB interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type Postgres struct{ db DB }

func NewRepository(db DB) *Postgres { return &Postgres{db: db} }

const columns = "id, title, completed, created_at, updated_at"

func scan(row pgx.Row) (Task, error) {
	var t Task
	err := row.Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	return t, err
}

func (p *Postgres) Create(ctx context.Context, id uuid.UUID, in Input) (Task, error) {
	return scan(p.db.QueryRow(ctx, `INSERT INTO tasks (id,title,completed)
		VALUES ($1,$2,$3) RETURNING `+columns, id, in.Title, in.Completed))
}

func (p *Postgres) Get(ctx context.Context, id uuid.UUID) (Task, error) {
	return scan(p.db.QueryRow(ctx, `SELECT `+columns+` FROM tasks WHERE id=$1`, id))
}

func (p *Postgres) Update(ctx context.Context, id uuid.UUID, in Input) (Task, error) {
	return scan(p.db.QueryRow(ctx, `UPDATE tasks SET title=$2,completed=$3,updated_at=now()
		WHERE id=$1 RETURNING `+columns, id, in.Title, in.Completed))
}

func (p *Postgres) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := p.db.Exec(ctx, `DELETE FROM tasks WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *Postgres) List(ctx context.Context, opts ListOptions) ([]Task, error) {
	order := make([]string, 0, len(opts.Sort)+1)
	for _, s := range opts.Sort {
		if !sortable(s.Name) {
			return nil, errSort
		}
		field := pgx.Identifier{s.Name}.Sanitize()
		if s.Desc {
			field += " DESC"
		}
		order = append(order, field)
	}
	// Guarantee a stable order when page boundaries fall inside a tie.
	order = append(order, "id")
	slog.DebugContext(ctx, "listing tasks", "limit", opts.Limit, "offset", opts.Offset)
	rows, err := p.db.Query(ctx, `SELECT `+columns+` FROM tasks ORDER BY `+strings.Join(order, ",")+` LIMIT $1 OFFSET $2`, opts.Limit, opts.Offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Task])
}
