package tables

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/paulmach/orb/encoding/wkt"
	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/geometry"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
)

// GEOMETRIES_TABLE_NAME is the name of the geometries table.
const GEOMETRIES_TABLE_NAME string = "geometries"

// GeometriesTableOptions configures a GeometriesTable.
type GeometriesTableOptions struct {
	// IndexAltFiles enables indexing of alt geometry files.
	IndexAltFiles bool
}

// DefaultGeometriesTableOptions returns options that do not index alt files.
func DefaultGeometriesTableOptions() (*GeometriesTableOptions, error) {

	opts := GeometriesTableOptions{
		IndexAltFiles: false,
	}

	return &opts, nil
}

// GeometriesTable stores the geometries of Who's On First records as spatial (SpatiaLite or PostGIS) geometry columns.
type GeometriesTable struct {
	// Table is embedded to declare the database_sql.Table interface; it is left nil.
	database_sql.Table
	// FeatureTable is embedded to declare the FeatureTable interface; it is left nil.
	FeatureTable
	// name is the table name.
	name string
	// options controls which records are indexed.
	options *GeometriesTableOptions
}

// GeometriesRow describes a row in the geometries table.
type GeometriesRow struct {
	// Id is the Who's On First ID of the record.
	Id int64
	// Body is the geometry of the record.
	Body string
	// LastModified is the Unix timestamp when the record was last modified.
	LastModified int64
}

// NewGeometriesTable returns a new geometries table with default options without touching any database.
func NewGeometriesTable(ctx context.Context) (database_sql.Table, error) {

	opts, err := DefaultGeometriesTableOptions()

	if err != nil {
		return nil, err
	}

	return NewGeometriesTableWithOptions(ctx, opts)
}

// NewGeometriesTableWithOptions returns a new geometries table configured by opts without touching any database.
func NewGeometriesTableWithOptions(ctx context.Context, opts *GeometriesTableOptions) (database_sql.Table, error) {

	t := GeometriesTable{
		name:    GEOMETRIES_TABLE_NAME,
		options: opts,
	}

	return &t, nil
}

// NewGeometriesTableWithDatabase returns a new geometries table with default options and creates it in db if necessary.
func NewGeometriesTableWithDatabase(ctx context.Context, db *sql.DB) (database_sql.Table, error) {

	opts, err := DefaultGeometriesTableOptions()

	if err != nil {
		return nil, err
	}

	return NewGeometriesTableWithDatabaseAndOptions(ctx, db, opts)
}

// NewGeometriesTableWithDatabaseAndOptions returns a new geometries table configured by opts and creates it in db if necessary.
func NewGeometriesTableWithDatabaseAndOptions(ctx context.Context, db *sql.DB, opts *GeometriesTableOptions) (database_sql.Table, error) {

	t, err := NewGeometriesTableWithOptions(ctx, opts)

	if err != nil {
		return nil, err
	}

	err = t.InitializeTable(ctx, db)

	if err != nil {
		return nil, err
	}

	return t, nil
}

// Name returns the name of the geometries table.
func (t *GeometriesTable) Name() string {
	return t.name
}

// Schema returns the geometries table schema for the driver of db.
func (t *GeometriesTable) Schema(db *sql.DB) (string, error) {

	// really this should probably be the SPR table + geom but
	// let's just get this working first and then make it fancy
	// (20180109/thisisaaronland)

	// https://www.gaia-gis.it/spatialite-1.0a/SpatiaLite-tutorial.html
	// http://www.gaia-gis.it/gaia-sins/spatialite-sql-4.3.0.html

	// Note the InitSpatialMetaData() command because this:
	// https://stackoverflow.com/questions/17761089/cannot-create-column-with-spatialite-unexpected-metadata-layout

	return LoadSchema(db, GEOMETRIES_TABLE_NAME)
}

// InitializeTable creates the geometries table in db if it does not already exist.
func (t *GeometriesTable) InitializeTable(ctx context.Context, db *sql.DB) error {

	return database_sql.CreateTableIfNecessary(ctx, db, t)
}

// IndexRecord indexes i, which must be a []byte GeoJSON record, by calling IndexFeature. It panics if i is not a []byte.
func (t *GeometriesTable) IndexRecord(ctx context.Context, db *sql.DB, tx *sql.Tx, i any) error {
	return t.IndexFeature(ctx, db, tx, i.([]byte))
}

// IndexFeature inserts or replaces the row for the geometry of record f, keyed by ID and alt label. Alt files are skipped unless IndexAltFiles is set.
func (t *GeometriesTable) IndexFeature(ctx context.Context, db *sql.DB, tx *sql.Tx, f []byte) error {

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

	geojson_geom, err := geometry.Geometry(f)

	if err != nil {
		return MissingPropertyError(t, "geometry", err)
	}

	orb_geom := geojson_geom.Geometry()

	str_wkt := wkt.MarshalString(orb_geom)

	var insert_q string

	switch db_driver {
	case database_sql.POSTGRES_DRIVER:

		insert_q = fmt.Sprintf(`INSERT INTO %s (
			id, is_alt, alt_label, type, geometry, lastmodified
		) VALUES (
			$1, $2, $3, $4, ST_GeomFromText('%s', 4326), $5
		) ON CONFLICT(id, alt_label) DO UPDATE SET
			is_alt = EXCLUDED.is_alt,
			type = EXCLUDED.type,
			geometry = EXCLUDED.geometry,
			lastmodified = EXCLUDED.lastmodified`, t.Name(), str_wkt)

	case database_sql.MYSQL_DRIVER:

		insert_q = fmt.Sprintf(`REPLACE INTO %s (
			id, is_alt, alt_label, type, geometry, lastmodified
		) VALUES (
			?, ?, ?, ?, ST_GeomFromText('%s', 4326), ?
		)`, t.Name(), str_wkt)

	default:

		insert_q = fmt.Sprintf(`INSERT OR REPLACE INTO %s (
			id, is_alt, alt_label, type, geom, lastmodified
		) VALUES (
			?, ?, ?, ?, GeomFromText('%s', 4326), ?
		)`, t.Name(), str_wkt)
	}

	stmt, err := tx.Prepare(insert_q)

	if err != nil {
		return database_sql.PrepareStatementError(t, err)
	}

	defer stmt.Close()

	geom_type := "common"

	_, err = stmt.Exec(id, is_alt, alt_label, geom_type, lastmod)

	if err != nil {
		return database_sql.ExecuteStatementError(t, err)
	}

	return nil
}
