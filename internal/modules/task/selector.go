package task

import (
	"context"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jasonsites/go-starter-kit/internal/database"
)

func selectPage(ctx context.Context, db database.Client, projectID *uuid.UUID, opts listOptions) ([]Task, error) {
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
	query := `SELECT ` + columns + ` FROM tasks`
	args := []any{opts.Limit, opts.Offset}
	if projectID != nil {
		query += ` WHERE project_id=$3`
		args = append(args, *projectID)
	}
	query += ` ORDER BY ` + strings.Join(order, ",") + ` LIMIT $1 OFFSET $2`
	slog.DebugContext(ctx, "listing tasks", "limit", opts.Limit, "offset", opts.Offset)
	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Task])
}
