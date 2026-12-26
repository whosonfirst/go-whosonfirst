package tables

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
)

// ANCESTORS_TABLE_NAME is the name of the ancestors table.
const ANCESTORS_TABLE_NAME string = "ancestors"

// AncestorsTable indexes the ancestors (from `wof:hierarchy`) of Who's On First records.
type AncestorsTable struct {
	// stmts caches prepared statements for the current transaction.
	stmts stmtCache
	// Table is embedded to declare the database_sql.Table interface; it is left nil.
	database_sql.Table
	// FeatureTable is embedded to declare the FeatureTable interface; it is left nil.
	FeatureTable
	// name is the table name.
	name string
}

// AncestorsRow is a row in the ancestors table.
type AncestorsRow struct {
	// Id is the Who's On First ID of the record.
	Id int64
	// AncestorID is the Who's On First ID of one of the record's ancestors.
	AncestorID int64
	// AncestorPlacetype is the placetype of the ancestor.
	AncestorPlacetype string
	// LastModified is the Unix timestamp when the record was last modified.
	LastModified int64
}

// NewAncestorsTableWithDatabase returns a new ancestors table and creates it in db if necessary.
func NewAncestorsTableWithDatabase(ctx context.Context, db *sql.DB) (database_sql.Table, error) {

	t, err := NewAncestorsTable(ctx)

	if err != nil {
		return nil, fmt.Errorf("Failed to create '%s' table, %w", ANCESTORS_TABLE_NAME, err)
	}

	err = t.InitializeTable(ctx, db)

	if err != nil {
		return nil, database_sql.InitializeTableError(t, err)
	}

	return t, nil
}

// NewAncestorsTable returns a new ancestors table without touching any database.
func NewAncestorsTable(ctx context.Context) (database_sql.Table, error) {

	t := AncestorsTable{
		name: ANCESTORS_TABLE_NAME,
	}

	return &t, nil
}

// Name returns the name of the ancestors table.
func (t *AncestorsTable) Name() string {
	return t.name
}

// Schema returns the ancestors table schema for the driver of db.
func (t *AncestorsTable) Schema(db *sql.DB) (string, error) {
	return LoadSchema(db, ANCESTORS_TABLE_NAME)

}

// InitializeTable creates the ancestors table in db if it does not already exist.
func (t *AncestorsTable) InitializeTable(ctx context.Context, db *sql.DB) error {
	return database_sql.CreateTableIfNecessary(ctx, db, t)
}

// IndexRecord indexes i, which must be a []byte GeoJSON record, by calling IndexFeature. It panics if i is not a []byte.
func (t *AncestorsTable) IndexRecord(ctx context.Context, db *sql.DB, tx *sql.Tx, i any) error {
	return t.IndexFeature(ctx, db, tx, i.([]byte))
}

// IndexFeature replaces the rows for the record f with one row per ancestor in its `wof:hierarchy`. Alt files are ignored.
func (t *AncestorsTable) IndexFeature(ctx context.Context, db *sql.DB, tx *sql.Tx, f []byte) error {

	if alt.IsAlt(f) {
		return nil
	}

	id, err := properties.Id(f)

	if err != nil {
		return MissingPropertyError(t, "id", err)
	}

	db_driver := database_sql.Driver(db)

	var delete_q string

	switch db_driver {
	case database_sql.POSTGRES_DRIVER:
		delete_q = fmt.Sprintf(`DELETE FROM %s WHERE id = $1`, t.Name())
	default:
		delete_q = fmt.Sprintf(`DELETE FROM %s WHERE id = ?`, t.Name())
	}

	stmt, err := t.stmts.prepare(tx, delete_q)

	if err != nil {
		return database_sql.PrepareStatementError(t, err)
	}

	_, err = stmt.Exec(id)

	if err != nil {
		return database_sql.ExecuteStatementError(t, err)
	}

	hierarchies := properties.Hierarchies(f)
	lastmod := properties.LastModified(f)

	for _, h := range hierarchies {

		for pt_key, ancestor_id := range h {

			ancestor_placetype := strings.Replace(pt_key, "_id", "", -1)

			var q string

			switch db_driver {
			case database_sql.POSTGRES_DRIVER:

				q = fmt.Sprintf(`INSERT INTO %s (
						id, ancestor_id, ancestor_placetype, lastmodified
					) VALUES (
			  	 		$1, $2, $3, $4
					) ON CONFLICT(id, ancestor_id) DO UPDATE SET
						ancestor_placetype = EXCLUDED.ancestor_placetype,
						lastmodified = EXCLUDED.lastmodified`, t.Name())

			default:

				q = fmt.Sprintf(`%s INTO %s (
						id, ancestor_id, ancestor_placetype, lastmodified
					) VALUES (
			  	 		?, ?, ?, ?
					)`, replaceVerb(db_driver), t.Name())
			}

			stmt, err := t.stmts.prepare(tx, q)

			if err != nil {
				return database_sql.PrepareStatementError(t, err)
			}

			_, err = stmt.Exec(id, ancestor_id, ancestor_placetype, lastmod)

			if err != nil {
				return database_sql.ExecuteStatementError(t, err)
			}

		}

	}

	return nil
}
