package tables

import (
	"context"
	"database/sql"
	"fmt"

	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
)

// SUPERSEDES_TABLE_NAME is the name of the supersedes table.
const SUPERSEDES_TABLE_NAME string = "supersedes"

// SupersedesTable indexes the `wof:supersedes` and `wof:superseded_by` relationships of Who's On First records.
type SupersedesTable struct {
	// Table is embedded to declare the database_sql.Table interface; it is left nil.
	database_sql.Table
	// FeatureTable is embedded to declare the FeatureTable interface; it is left nil.
	FeatureTable
	// name is the table name.
	name string
}

// NewSupersedesTableWithDatabase returns a new supersedes table and creates it in db if necessary.
func NewSupersedesTableWithDatabase(ctx context.Context, db *sql.DB) (database_sql.Table, error) {

	t, err := NewSupersedesTable(ctx)

	if err != nil {
		return nil, err
	}

	err = t.InitializeTable(ctx, db)

	if err != nil {
		return nil, err
	}

	return t, nil
}

// NewSupersedesTable returns a new supersedes table without touching any database.
func NewSupersedesTable(ctx context.Context) (database_sql.Table, error) {

	t := SupersedesTable{
		name: SUPERSEDES_TABLE_NAME,
	}

	return &t, nil
}

// Name returns the name of the supersedes table.
func (t *SupersedesTable) Name() string {
	return t.name
}

// Schema returns the supersedes table schema for the driver of db.
func (t *SupersedesTable) Schema(db *sql.DB) (string, error) {
	return LoadSchema(db, SUPERSEDES_TABLE_NAME)
}

// InitializeTable creates the supersedes table in db if it does not already exist.
func (t *SupersedesTable) InitializeTable(ctx context.Context, db *sql.DB) error {
	return database_sql.CreateTableIfNecessary(ctx, db, t)
}

// IndexRecord indexes i, which must be a []byte GeoJSON record, by calling IndexFeature. It panics if i is not a []byte.
func (t *SupersedesTable) IndexRecord(ctx context.Context, db *sql.DB, tx *sql.Tx, i any) error {
	return t.IndexFeature(ctx, db, tx, i.([]byte))
}

// IndexFeature replaces the rows for record f with one row per ID in its supersedes and superseded-by lists. Alt files are ignored.
func (t *SupersedesTable) IndexFeature(ctx context.Context, db *sql.DB, tx *sql.Tx, f []byte) error {

	if alt.IsAlt(f) {
		return nil
	}

	id, err := properties.Id(f)

	if err != nil {
		return MissingPropertyError(t, "id", err)
	}

	lastmod := properties.LastModified(f)

	db_driver := database_sql.Driver(db)

	var delete_q string
	var insert_q string

	switch db_driver {
	case database_sql.POSTGRES_DRIVER:

		delete_q = fmt.Sprintf(`DELETE FROM %s WHERE id = $1`, t.Name())

		insert_q = fmt.Sprintf(`INSERT INTO %s (
				id, superseded_id, superseded_by_id, lastmodified
			) VALUES (
			  	 $1, $2, $3, $4
			) ON CONFLICT(id, superseded_id, superseded_by_id) DO UPDATE SET
				lastmodified = EXCLUDED.lastmodified`, t.Name())

	default:

		delete_q = fmt.Sprintf(`DELETE FROM %s WHERE id = ?`, t.Name())

		insert_q = fmt.Sprintf(`%s INTO %s (
				id, superseded_id, superseded_by_id, lastmodified
			) VALUES (
			  	 ?, ?, ?, ?
			)`, replaceVerb(db_driver), t.Name())
	}

	if _, err := tx.ExecContext(ctx, delete_q, id); err != nil {
		return database_sql.ExecuteStatementError(t, err)
	}

	stmt, err := tx.Prepare(insert_q)

	if err != nil {
		return database_sql.PrepareStatementError(t, err)
	}

	defer stmt.Close()

	superseded_by := properties.SupersededBy(f)

	for _, other_id := range superseded_by {

		_, err = stmt.Exec(id, id, other_id, lastmod)

		if err != nil {
			return database_sql.ExecuteStatementError(t, err)
		}

	}

	supersedes := properties.Supersedes(f)

	for _, other_id := range supersedes {

		_, err = stmt.Exec(id, other_id, id, lastmod)

		if err != nil {
			return database_sql.ExecuteStatementError(t, err)
		}

	}

	return nil
}
