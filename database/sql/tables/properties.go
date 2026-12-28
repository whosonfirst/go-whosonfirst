package tables

import (
	"context"
	"database/sql"
	"fmt"

	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
)

// PROPERTIES_TABLE_NAME is the name of the properties table.
const PROPERTIES_TABLE_NAME string = "properties"

// PropertiesTableOptions configures a PropertiesTable.
type PropertiesTableOptions struct {
	// IndexAltFiles enables indexing of alt geometry files.
	IndexAltFiles bool
}

// DefaultPropertiesTableOptions returns options that do not index alt files.
func DefaultPropertiesTableOptions() (*PropertiesTableOptions, error) {

	opts := PropertiesTableOptions{
		IndexAltFiles: false,
	}

	return &opts, nil
}

// PropertiesTable stores the properties of Who's On First records.
type PropertiesTable struct {
	// Table is embedded to declare the database_sql.Table interface; it is left nil.
	database_sql.Table
	// FeatureTable is embedded to declare the FeatureTable interface; it is left nil.
	FeatureTable
	// name is the table name.
	name string
	// options controls which records are indexed.
	options *PropertiesTableOptions
}

// PropertiesRow describes a row in the properties table.
type PropertiesRow struct {
	// Id is the Who's On First ID of the record.
	Id int64
	// Body is the JSON-encoded properties of the record.
	Body string
	// LastModified is the Unix timestamp when the record was last modified.
	LastModified int64
}

// NewPropertiesTableWithDatabase returns a new properties table with default options and creates it in db if necessary.
func NewPropertiesTableWithDatabase(ctx context.Context, db *sql.DB) (database_sql.Table, error) {

	opts, err := DefaultPropertiesTableOptions()

	if err != nil {
		return nil, err
	}

	return NewPropertiesTableWithDatabaseAndOptions(ctx, db, opts)
}

// NewPropertiesTableWithDatabaseAndOptions returns a new properties table configured by opts and creates it in db if necessary.
func NewPropertiesTableWithDatabaseAndOptions(ctx context.Context, db *sql.DB, opts *PropertiesTableOptions) (database_sql.Table, error) {

	t, err := NewPropertiesTableWithOptions(ctx, opts)

	if err != nil {
		return nil, err
	}

	err = t.InitializeTable(ctx, db)

	if err != nil {
		return nil, database_sql.InitializeTableError(t, err)
	}

	return t, nil
}

// NewPropertiesTable returns a new properties table with default options without touching any database.
func NewPropertiesTable(ctx context.Context) (database_sql.Table, error) {

	opts, err := DefaultPropertiesTableOptions()

	if err != nil {
		return nil, err
	}

	return NewPropertiesTableWithOptions(ctx, opts)
}

// NewPropertiesTableWithOptions returns a new properties table configured by opts without touching any database.
func NewPropertiesTableWithOptions(ctx context.Context, opts *PropertiesTableOptions) (database_sql.Table, error) {

	t := PropertiesTable{
		name:    PROPERTIES_TABLE_NAME,
		options: opts,
	}

	return &t, nil
}

// Name returns the name of the properties table.
func (t *PropertiesTable) Name() string {
	return t.name
}

// Schema returns the properties table schema for the driver of db.
func (t *PropertiesTable) Schema(db *sql.DB) (string, error) {
	return LoadSchema(db, PROPERTIES_TABLE_NAME)
}

// InitializeTable creates the properties table in db if it does not already exist.
func (t *PropertiesTable) InitializeTable(ctx context.Context, db *sql.DB) error {

	return database_sql.CreateTableIfNecessary(ctx, db, t)
}

// IndexRecord indexes i, which must be a []byte GeoJSON record, by calling IndexFeature. It panics if i is not a []byte.
func (t *PropertiesTable) IndexRecord(ctx context.Context, db *sql.DB, tx *sql.Tx, i any) error {
	return t.IndexFeature(ctx, db, tx, i.([]byte))
}

// IndexFeature inserts or replaces the row for the properties of record f, keyed by ID and alt label. Alt files are skipped unless IndexAltFiles is set.
func (t *PropertiesTable) IndexFeature(ctx context.Context, db *sql.DB, tx *sql.Tx, f []byte) error {

	is_alt := alt.IsAlt(f)

	if is_alt && !t.options.IndexAltFiles {
		return nil
	}

	id, err := properties.Id(f)

	if err != nil {
		return MissingPropertyError(t, "id", err)
	}

	alt_label, err := properties.AltLabel(f)

	if err != nil {
		return MissingPropertyError(t, "alt label", err)
	}

	lastmod := properties.LastModified(f)

	db_driver := database_sql.Driver(db)

	var insert_q string

	switch db_driver {
	case database_sql.POSTGRES_DRIVER:

		insert_q = fmt.Sprintf(`INSERT INTO %s (
			id, body, is_alt, alt_label, lastmodified
		) VALUES (
			$1, $2, $3, $4, $5
		) ON CONFLICT(id, alt_label) DO UPDATE SET
			body = EXCLUDED.body,
			is_alt = EXCLUDED.is_alt,
			lastmodified = EXCLUDED.lastmodified`, t.Name())

	default:

		insert_q = fmt.Sprintf(`%s INTO %s (
			id, body, is_alt, alt_label, lastmodified
		) VALUES (
			?, ?, ?, ?, ?
		)`, replaceVerb(db_driver), t.Name())
	}

	stmt, err := tx.Prepare(insert_q)

	if err != nil {
		return database_sql.PrepareStatementError(t, err)
	}

	defer stmt.Close()

	rsp_props := gjson.GetBytes(f, "properties")
	str_props := rsp_props.String()

	_, err = stmt.Exec(id, str_props, is_alt, alt_label, lastmod)

	if err != nil {
		return database_sql.ExecuteStatementError(t, err)
	}

	return nil
}
