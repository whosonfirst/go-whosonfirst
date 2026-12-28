package tables

import (
	"context"
	"database/sql"
	"fmt"

	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
)

// GEOJSON_TABLE_NAME is the name of the geojson table.
const GEOJSON_TABLE_NAME string = "geojson"

// GeoJSONTableOptions configures a GeoJSONTable.
type GeoJSONTableOptions struct {
	// IndexAltFiles enables indexing of alt geometry files.
	IndexAltFiles bool
	// AllowMissingSourceGeom permits records with no source property, which is then stored as "unknown".
	AllowMissingSourceGeom bool
}

// DefaultGeoJSONTableOptions returns options that do not index alt files and allow missing source properties.
func DefaultGeoJSONTableOptions() (*GeoJSONTableOptions, error) {

	opts := GeoJSONTableOptions{
		IndexAltFiles:          false,
		AllowMissingSourceGeom: true,
	}

	return &opts, nil
}

// GeoJSONTable stores the complete GeoJSON body of Who's On First records.
type GeoJSONTable struct {
	// stmts caches prepared statements for the current transaction.
	stmts stmtCache
	// Table is embedded to declare the database_sql.Table interface; it is left nil.
	database_sql.Table
	// FeatureTable is embedded to declare the FeatureTable interface; it is left nil.
	FeatureTable
	// name is the table name.
	name string
	// options controls which records are indexed and how.
	options *GeoJSONTableOptions
}

// GeoJSONRow is a row in the geojson table.
type GeoJSONRow struct {
	// Id is the Who's On First ID of the record.
	Id int64
	// Body is the complete GeoJSON record.
	Body string
	// LastModified is the Unix timestamp when the record was last modified.
	LastModified int64
}

// NewGeoJSONTableWithDatabase returns a new geojson table with default options and creates it in db if necessary.
func NewGeoJSONTableWithDatabase(ctx context.Context, db *sql.DB) (database_sql.Table, error) {

	opts, err := DefaultGeoJSONTableOptions()

	if err != nil {
		return nil, err
	}

	return NewGeoJSONTableWithDatabaseAndOptions(ctx, db, opts)
}

// NewGeoJSONTableWithDatabaseAndOptions returns a new geojson table configured by opts and creates it in db if necessary.
func NewGeoJSONTableWithDatabaseAndOptions(ctx context.Context, db *sql.DB, opts *GeoJSONTableOptions) (database_sql.Table, error) {

	t, err := NewGeoJSONTableWithOptions(ctx, opts)

	if err != nil {
		return nil, err
	}

	err = t.InitializeTable(ctx, db)

	if err != nil {
		return nil, err
	}

	return t, nil
}

// NewGeoJSONTable returns a new geojson table with default options without touching any database.
func NewGeoJSONTable(ctx context.Context) (database_sql.Table, error) {

	opts, err := DefaultGeoJSONTableOptions()

	if err != nil {
		return nil, err
	}

	return NewGeoJSONTableWithOptions(ctx, opts)
}

// NewGeoJSONTableWithOptions returns a new geojson table configured by opts without touching any database.
func NewGeoJSONTableWithOptions(ctx context.Context, opts *GeoJSONTableOptions) (database_sql.Table, error) {

	t := GeoJSONTable{
		name:    GEOJSON_TABLE_NAME,
		options: opts,
	}

	return &t, nil
}

// Name returns the name of the geojson table.
func (t *GeoJSONTable) Name() string {
	return t.name
}

// Schema returns the geojson table schema for the driver of db.
func (t *GeoJSONTable) Schema(db *sql.DB) (string, error) {
	return LoadSchema(db, GEOJSON_TABLE_NAME)
}

// InitializeTable creates the geojson table in db if it does not already exist.
func (t *GeoJSONTable) InitializeTable(ctx context.Context, db *sql.DB) error {
	return database_sql.CreateTableIfNecessary(ctx, db, t)
}

// IndexRecord indexes i, which must be a []byte GeoJSON record, by calling IndexFeature. It panics if i is not a []byte.
func (t *GeoJSONTable) IndexRecord(ctx context.Context, db *sql.DB, tx *sql.Tx, i any) error {
	return t.IndexFeature(ctx, db, tx, i.([]byte))
}

// IndexFeature inserts or replaces the row for the record f, keyed by ID and alt label. Alt files are skipped unless IndexAltFiles is set.
func (t *GeoJSONTable) IndexFeature(ctx context.Context, db *sql.DB, tx *sql.Tx, f []byte) error {

	is_alt := alt.IsAlt(f)

	if is_alt && !t.options.IndexAltFiles {
		return nil
	}

	id, err := properties.Id(f)

	if err != nil {
		return MissingPropertyError(t, "id", err)
	}

	source, err := properties.Source(f)

	if err != nil {

		if !t.options.AllowMissingSourceGeom {
			return MissingPropertyError(t, "source", err)
		}

		source = "unknown"
	}

	alt_label, err := properties.AltLabel(f)

	if err != nil {
		return MissingPropertyError(t, "alt label", err)
	}

	lastmod := properties.LastModified(f)

	str_body := string(f)

	var q string

	args := []any{
		id,
		str_body,
		source,
		is_alt,
		alt_label,
		lastmod,
	}

	db_driver := database_sql.Driver(db)

	switch db_driver {
	case database_sql.POSTGRES_DRIVER:

		q = fmt.Sprintf(`INSERT INTO %s (
			id, body, source, is_alt, alt_label, lastmodified
		) VALUES (
			$1, $2, $3, $4, $5, $6
		) ON CONFLICT (id, alt_label) DO UPDATE SET
			body = EXCLUDED.body,
			source = EXCLUDED.source,
			is_alt = EXCLUDED.is_alt,
			lastmodified = EXCLUDED.lastmodified`, t.Name())

	default:

		q = fmt.Sprintf(`%s INTO %s (
			id, body, source, is_alt, alt_label, lastmodified
		) VALUES (
			?, ?, ?, ?, ?, ?
		)`, replaceVerb(db_driver), t.Name())

	}

	stmt, err := t.stmts.prepare(tx, q)

	if err != nil {
		return database_sql.PrepareStatementError(t, err)
	}

	_, err = stmt.Exec(args...)

	if err != nil {
		return database_sql.ExecuteStatementError(t, err)
	}

	return nil
}
