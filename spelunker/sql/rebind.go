package sql

import (
	"context"
	db_sql "database/sql"
	"strconv"
	"strings"
)

// rebind rewrites the "?" parameter placeholders in 'q' to the "$1", "$2", ... form if the database engine
// is Postgres. Question marks inside single-quoted string literals are left alone.
func (s *SQLSpelunker) rebind(q string) string {

	if s.engine != "postgres" {
		return q
	}

	var b strings.Builder
	quoted := false
	n := 0

	for _, r := range q {

		if r == '\'' {
			quoted = !quoted
		}

		if r == '?' && !quoted {
			n++
			b.WriteString("$" + strconv.Itoa(n))
			continue
		}

		b.WriteRune(r)
	}

	return b.String()
}

// query is `sql.DB.QueryContext` with the placeholders in 'q' adapted to the database engine.
func (s *SQLSpelunker) query(ctx context.Context, q string, args ...any) (*db_sql.Rows, error) {
	return s.db.QueryContext(ctx, s.rebind(q), args...)
}

// queryRow is `sql.DB.QueryRowContext` with the placeholders in 'q' adapted to the database engine.
func (s *SQLSpelunker) queryRow(ctx context.Context, q string, args ...any) *db_sql.Row {
	return s.db.QueryRowContext(ctx, s.rebind(q), args...)
}
