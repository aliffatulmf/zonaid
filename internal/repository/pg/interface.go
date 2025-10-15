package pg

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type PgQuery interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type PgTx interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

var (
	ErrBadQueryFormat = errors.New("bad query format")
	orderByToken      = "ORDER BY"
	fromToken         = "FROM"
)

func BuildCountQuery(query string) (string, error) {
	upperQuery := strings.ToUpper(query)
	if idx := strings.Index(upperQuery, orderByToken); idx != -1 {
		query = query[:idx]
		upperQuery = upperQuery[:idx]
	}

	fromIdx := strings.Index(upperQuery, fromToken)
	if fromIdx == -1 {
		return "", ErrBadQueryFormat
	}

	fromPart := strings.TrimSpace(query[fromIdx+len(fromToken):])
	if fromPart == "" {
		return "", ErrBadQueryFormat
	}

	var b strings.Builder
	b.Grow(len(fromPart) + 20)
	b.WriteString("SELECT COUNT(*) FROM ")
	b.WriteString(fromPart)

	return b.String(), nil
}
