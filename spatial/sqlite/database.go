package sqlite

// https://www.sqlite.org/rtree.html

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"sync"
	"time"

	_ "github.com/whosonfirst/go-whosonfirst/v5/database/sql"

	gocache "github.com/patrickmn/go-cache"
	"github.com/paulmach/orb"
	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/database/sql/tables"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
	"github.com/whosonfirst/go-writer/v3"
)

func init() {
	ctx := context.Background()
	database.RegisterSpatialDatabase(ctx, "sqlite", NewSQLiteSpatialDatabase)
	reader.RegisterReader(ctx, "sqlite", NewSQLiteSpatialDatabaseReader)
	writer.RegisterWriter(ctx, "sqlite", NewSQLiteSpatialDatabaseWriter)
}

// SQLiteSpatialDatabase is a struct that implements the `database.SpatialDatabase` for performing
// spatial queries on data stored in a SQLite databases from tables defined by the
// `whosonfirst/go-whosonfirst/v5/database/sql/tables` package.
type SQLiteSpatialDatabase struct {
	// SpatialDatabase is embedded to satisfy the interface; it is never set.
	database.SpatialDatabase
	// mu serializes indexing and removal against SPR retrieval.
	mu *sync.RWMutex
	// db is the underlying SQLite database.
	db *sql.DB
	// rtree_table is the table used for spatial (rtree) queries.
	rtree_table database_sql.Table
	// spr_table is the table of standard places results.
	spr_table database_sql.Table
	// geojson_table is the table of GeoJSON documents.
	geojson_table database_sql.Table
	// gocache caches SPR records by feature path.
	gocache *gocache.Cache
	// dsn is not currently set or used.
	dsn string
	// is_tmp is true if the database is a temporary file which is removed by Disconnect.
	is_tmp bool
	// tmp_path is the path of the temporary database file, if any.
	tmp_path string
}

// RTreeSpatialIndex is a struct representing an RTree based spatial index
type RTreeSpatialIndex struct {
	// geometry is the polygon, encoded as WKT (or JSON coordinates in older databases).
	geometry string
	// bounds is the bounding box of the polygon.
	bounds orb.Bound
	// Id is the feature ID and rtree row ID, joined by "#".
	Id string
	// FeatureId is the Who's On First ID of the feature.
	FeatureId string
	// IsAlt is a boolean flag indicating whether the feature associated with the index is an alternate geometry.
	IsAlt bool
	// AltLabel is the label for the feature (associated with the index) if it is an alternate geometry.
	AltLabel string
}

// Bounds returns the bounding box of the index entry.
func (sp RTreeSpatialIndex) Bounds() orb.Bound {
	return sp.bounds
}

// Path returns the feature ID, suffixed with "-alt-{label}" if the entry is an alternate geometry.
func (sp RTreeSpatialIndex) Path() string {

	if sp.IsAlt {
		return fmt.Sprintf("%s-alt-%s", sp.FeatureId, sp.AltLabel)
	}

	return sp.FeatureId
}

// SQLiteResults is a struct that implements the `spr.StandardPlacesResults`
// interface for rows matching a spatial query.
type SQLiteResults struct {
	// StandardPlacesResults is embedded to satisfy the interface; it is never set.
	spr.StandardPlacesResults `json:"-"`
	// Places is the list of `spr.StandardPlacesResult` instances returned for a spatial query.
	Places []spr.StandardPlacesResult `json:"places"`
}

// Results returns the list of `spr.StandardPlacesResult` instances for rows matching a spatial query.
func (r *SQLiteResults) Results() []spr.StandardPlacesResult {
	return r.Places
}

// NewSQLiteSpatialDatabaseReader returns a new SQLiteSpatialDatabase as a reader.Reader.
func NewSQLiteSpatialDatabaseReader(ctx context.Context, uri string) (reader.Reader, error) {
	return NewSQLiteSpatialDatabase(ctx, uri)
}

// NewSQLiteSpatialDatabaseWriter returns a new SQLiteSpatialDatabase as a writer.Writer.
func NewSQLiteSpatialDatabaseWriter(ctx context.Context, uri string) (writer.Writer, error) {
	return NewSQLiteSpatialDatabase(ctx, uri)
}

// NewSQLiteSpatialDatabase returns a new `database.SpatialDatabase` instance for performing spatial operations
// derived from 'uri', which is of the form "sqlite://{driver}?dsn={dsn}" with an optional "index_alt_files"
// boolean parameter. A DSN of "{tmp}" uses a temporary file which is removed by Disconnect.
func NewSQLiteSpatialDatabase(ctx context.Context, uri string) (database.SpatialDatabase, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	q := u.Query()
	dsn := q.Get("dsn")

	is_tmp := false
	tmp_path := ""

	if dsn == "{tmp}" {

		f, err := os.CreateTemp("", ".db")

		if err != nil {
			return nil, fmt.Errorf("Failed to create temp file, %w", err)
		}

		tmp_path = f.Name()
		is_tmp = true

		if err := f.Close(); err != nil {
			os.Remove(tmp_path)
			return nil, fmt.Errorf("Failed to close temp file, %w", err)
		}

		q.Del("dsn")
		q.Set("dsn", tmp_path)

		u.RawQuery = q.Encode()
		uri = u.String()
	}

	cleanup_tmp := func() {
		if is_tmp {
			os.Remove(tmp_path)
		}
	}

	db, err := database_sql.OpenWithURI(ctx, uri)

	if err != nil {
		cleanup_tmp()
		return nil, fmt.Errorf("Failed to create new database, %w", err)
	}

	spatial_db, err := NewSQLiteSpatialDatabaseWithDatabase(ctx, uri, db)

	if err != nil {
		db.Close()
		cleanup_tmp()
		return nil, err
	}

	if is_tmp {
		spatial_db.(*SQLiteSpatialDatabase).is_tmp = is_tmp
		spatial_db.(*SQLiteSpatialDatabase).tmp_path = tmp_path
	}

	return spatial_db, nil
}

// NewSQLiteSpatialDatabaseWithDatabase returns a new `database.SpatialDatabase` instance for performing spatial
// operations using the existing database 'db'. 'uri' is only consulted for its "index_alt_files" parameter.
// Tables are created if necessary.
func NewSQLiteSpatialDatabaseWithDatabase(ctx context.Context, uri string, db *sql.DB) (database.SpatialDatabase, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	index_alt_files := false

	q := u.Query()
	str_index_alt := q.Get("index_alt_files")

	if str_index_alt != "" {

		index_alt_files, err = strconv.ParseBool(str_index_alt)

		if err != nil {
			return nil, fmt.Errorf("Failed to parse 'index_alt_files' parameter, %w", err)
		}
	}

	rtree_table, err := tables.NewRTreeTableWithDatabaseAndOptions(ctx, db, &tables.RTreeTableOptions{
		IndexAltFiles: index_alt_files,
	})

	if err != nil {
		return nil, fmt.Errorf("Failed to create rtree table, %w", err)
	}

	spr_table, err := tables.NewSPRTableWithDatabaseAndOptions(ctx, db, &tables.SPRTableOptions{
		IndexAltFiles: index_alt_files,
	})

	if err != nil {
		return nil, fmt.Errorf("Failed to create spr table, %w", err)
	}

	// This is so we can satisfy the reader.Reader requirement
	// in the spatial.SpatialDatabase interface

	geojson_opts, err := tables.DefaultGeoJSONTableOptions()

	if err != nil {
		return nil, fmt.Errorf("Failed to create geojson table options, %w", err)
	}

	geojson_opts.IndexAltFiles = index_alt_files

	geojson_table, err := tables.NewGeoJSONTableWithDatabaseAndOptions(ctx, db, geojson_opts)

	if err != nil {
		return nil, fmt.Errorf("Failed to create geojson table, %w", err)
	}

	db_opts := database_sql.DefaultConfigureDatabaseOptions()

	db_opts.Tables = []database_sql.Table{
		rtree_table,
		spr_table,
		geojson_table,
	}

	db_opts.CreateTablesIfNecessary = true

	err = database_sql.ConfigureDatabase(ctx, db, db_opts)

	if err != nil {
		return nil, fmt.Errorf("Failed to configure database, %w", err)
	}

	expires := 5 * time.Minute
	cleanup := 30 * time.Minute

	gc := gocache.New(expires, cleanup)

	mu := new(sync.RWMutex)

	spatial_db := &SQLiteSpatialDatabase{
		db:            db,
		rtree_table:   rtree_table,
		spr_table:     spr_table,
		geojson_table: geojson_table,
		gocache:       gc,
		mu:            mu,
	}

	return spatial_db, nil
}
