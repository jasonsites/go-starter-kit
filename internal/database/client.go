// Package database defines the database capabilities shared by feature modules.
package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Client can execute statements but cannot start or commit a transaction.
// Both a pgx pool and an existing transaction satisfy this interface.
type Client interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

// DB is for repositories that own a transaction boundary.
type DB interface {
	Client
	Begin(context.Context) (pgx.Tx, error)
}
