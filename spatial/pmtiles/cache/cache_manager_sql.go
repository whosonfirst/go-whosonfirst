package cache

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strings"

	database_sql "github.com/sfomuseum/go-database/sql"
)

func init() {
	MustRegisterCacheManager(context.Background(), "sql", NewSQLCacheManager)
}

// SQLFeaturesTable is the database_sql.Table used to store cached features.
type SQLFeaturesTable struct {
	// Table is embedded to satisfy the interface; it is never set.
	database_sql.Table
}

// Name returns the name of the table ("features").
func (t *SQLFeaturesTable) Name() string {
	return "features"
}

// Schema returns the CREATE TABLE statement for SQLite databases and an error for any other driver.
func (t *SQLFeaturesTable) Schema(db *sql.DB) (string, error) {
	switch database_sql.Driver(db) {
	case database_sql.SQLITE_DRIVER:
		return "CREATE TABLE features (id TEXT PRIMARY KEY, body TEXT)", nil
	default:
		return "", fmt.Errorf("Unsupported database driver %s", database_sql.Driver(db))
	}
}

// InitializeTable creates the table in db if it does not already exist.
func (t *SQLFeaturesTable) InitializeTable(ctx context.Context, db *sql.DB) error {
	return database_sql.CreateTableIfNecessary(ctx, db, t)
}

// IndexRecord does nothing and returns nil.
func (t *SQLFeaturesTable) IndexRecord(ctx context.Context, db *sql.DB, tx *sql.Tx, i any) error {
	return nil
}

// SQLCacheManager is a CacheManager that stores features in a SQL database.
type SQLCacheManager struct {
	// feature_collection is the database connection holding the "features" table.
	feature_collection *sql.DB
	// is_tmp is true if the database is a temporary file.
	is_tmp bool
	// tmp_path is the path of the temporary database file, if any.
	tmp_path string
}

// SQLCacheManagerOptions defines options for a SQLCacheManager. It is not currently used.
type SQLCacheManagerOptions struct {
	// FeatureCollection is the database connection used to store features.
	FeatureCollection *sql.DB
}

// NewSQLCacheManager returns a new SQLCacheManager for a URI of the form "sql://{driver}?dsn={dsn}". If the DSN
// contains "{tmp}" it is replaced with a temporary file which is removed when the manager is closed.
func NewSQLCacheManager(ctx context.Context, uri string) (CacheManager, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	engine := u.Host
	q := u.Query()

	dsn := q.Get("dsn")

	is_tmp := false
	tmp_path := ""

	// START OF wrap me in a function?

	if strings.Contains(dsn, "{tmp}") {

		f, err := os.CreateTemp("", ".db")

		if err != nil {
			return nil, fmt.Errorf("Failed to create temp file, %w", err)
		}

		tmp_path = f.Name()
		is_tmp = true

		dsn = strings.Replace(dsn, "{tmp}", tmp_path, 1)
	}

	// END OF wrap me in a function?

	conn, err := sql.Open(engine, dsn)

	if err != nil {
		return nil, fmt.Errorf("Failed to open database connection, %w", err)
	}

	features_table := new(SQLFeaturesTable)

	db_opts := database_sql.DefaultConfigureDatabaseOptions()

	db_opts.CreateTablesIfNecessary = true

	db_opts.Tables = []database_sql.Table{
		features_table,
	}

	err = database_sql.ConfigureDatabase(ctx, conn, db_opts)

	if err != nil {
		return nil, fmt.Errorf("Failed to configure database, %w", err)
	}

	switch engine {
	case "sqlite", "sqlite3":

		conn.SetMaxOpenConns(1)
	}

	m := &SQLCacheManager{
		feature_collection: conn,
		is_tmp:             is_tmp,
		tmp_path:           tmp_path,
	}

	return m, nil
}

// CacheFeature stores (inserting or replacing) the feature in the "features" table and returns the resulting FeatureCache.
func (m *SQLCacheManager) CacheFeature(ctx context.Context, body []byte) (*FeatureCache, error) {

	if m.feature_collection == nil {
		return nil, fmt.Errorf("No feature collection defined")
	}

	fc, err := NewFeatureCache(body)

	if err != nil {
		return nil, fmt.Errorf("Failed to create feature cache, %w", err)
	}

	q := "INSERT OR REPLACE INTO features (id, body) VALUES (?,?)"

	_, err = m.feature_collection.ExecContext(ctx, q, fc.Id, fc.Body)

	if err != nil {
		return nil, fmt.Errorf("Failed to store feature cache for %s, %w", fc.Id, err)
	}

	// slog.Info("SET", "id", fc.Id)
	return fc, nil
}

// GetFeatureCache retrieves the feature with the given ID from the "features" table, returning an error if it is not found.
// The Created property of the returned FeatureCache is not set.
func (m *SQLCacheManager) GetFeatureCache(ctx context.Context, id string) (*FeatureCache, error) {

	status := "MISS"

	defer func() {
		slog.Debug(status, "id", id)
	}()

	if m.feature_collection == nil {
		return nil, fmt.Errorf("No feature collection defined")
	}

	var body string

	q := "SELECT body FROM features WHERE id=?"

	row := m.feature_collection.QueryRowContext(ctx, q, id)
	err := row.Scan(&body)

	switch {
	case err == sql.ErrNoRows:
		slog.Error("POO", "id", id, "error", err)
		return nil, fmt.Errorf("Failed to retrieve feature, %w", err)
	case err != nil:
		return nil, fmt.Errorf("Failed to query ID, %w", err)
	default:
		//
	}

	status = "HIT"

	fc := FeatureCache{
		Id:   id,
		Body: body,
	}

	return &fc, nil
}

// Close closes the database connection and removes the temporary database file, if one was created. It always returns nil.
func (m *SQLCacheManager) Close() error {

	if m.feature_collection != nil {
		m.feature_collection.Close()
	}

	if m.is_tmp {
		os.Remove(m.tmp_path)
	}

	return nil
}
