package tables

import (
	"context"
	"database/sql"

	database_sql "github.com/sfomuseum/go-database/sql"
)

// FeatureTable is a database_sql.Table that can index Who's On First GeoJSON features.
type FeatureTable interface {
	// Table provides the basic table operations.
	database_sql.Table
	// IndexFeature indexes the GeoJSON record in the final argument using the supplied database and transaction.
	IndexFeature(context.Context, *sql.DB, *sql.Tx, []byte) error
}
