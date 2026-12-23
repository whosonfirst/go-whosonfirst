package prune

import (
	"context"
	"database/sql"
	"fmt"

	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/database/sql/tables"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// PruneTables will remove all the records in 'to_prune', in a single transaction.
func PruneTables(ctx context.Context, db *sql.DB, to_prune ...database_sql.Table) error {

	return pruneTables(ctx, db, nil, to_prune...)
}

// PruneTablesWithID removes all geometry variants of a feature in a single transaction.
func PruneTablesWithID(ctx context.Context, db *sql.DB, id int64, to_prune ...database_sql.Table) error {
	return pruneTables(ctx, db, &id, to_prune...)
}

// pruneTables deletes the rows matching 'id', or every row if 'id' is nil, from 'to_prune' in a single transaction.
func pruneTables(ctx context.Context, db *sql.DB, id *int64, to_prune ...database_sql.Table) error {
	tx, err := db.BeginTx(ctx, nil)

	if err != nil {
		return fmt.Errorf("Failed create transaction, because %w", err)
	}

	defer tx.Rollback()

	for _, t := range to_prune {

		q := fmt.Sprintf("DELETE FROM %s", t.Name())
		var args []any
		if id != nil {
			column := "id"
			if t.Name() == tables.RTREE_TABLE_NAME {
				column = "wof_id"
			}
			placeholder := "?"
			if database_sql.Driver(db) == database_sql.POSTGRES_DRIVER {
				placeholder = "$1"
			}
			q += fmt.Sprintf(" WHERE %s = %s", column, placeholder)
			args = append(args, *id)
		}

		if _, err := tx.ExecContext(ctx, q, args...); err != nil {
			return fmt.Errorf("Failed to execute statement (%s), because %w", q, err)
		}
	}

	err = tx.Commit()

	if err != nil {
		return fmt.Errorf("Failed to commit transaction, because %w", err)
	}

	return nil
}

// PruneTablesWithIterator will remove records emitted by an iterator (defined by 'iterator_uri' and 'iterator_source') from 'to_prune'.
func PruneTablesWithIterator(ctx context.Context, iterator_uri string, iterator_source string, db *sql.DB, to_prune ...database_sql.Table) error {

	iter, err := iterate.NewIterator(ctx, iterator_uri)

	if err != nil {
		return fmt.Errorf("Failed to create iterator, %v", err)
	}

	defer iter.Close()

	for rec, err := range iter.Iterate(ctx, iterator_source) {

		if err != nil {
			return fmt.Errorf("Failed to iterate URIs, %v", err)
		}

		if err := rec.Body.Close(); err != nil {
			return fmt.Errorf("Failed to close %s, %w", rec.Path, err)
		}

		id, _, err := uri.ParseURI(rec.Path)

		if err != nil {
			return fmt.Errorf("Failed to parse %s, %w", rec.Path, err)
		}

		if err := PruneTablesWithID(ctx, db, id, to_prune...); err != nil {
			return fmt.Errorf("Failed to prune %d, %w", id, err)
		}
	}

	return nil
}
