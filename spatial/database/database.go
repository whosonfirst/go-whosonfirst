package database

import (
	"context"

	"github.com/aaronland/go-roster/v2"
	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial"
	"github.com/whosonfirst/go-writer/v3"
)

// SpatialDatabase is an interface for databases of Who's On First records. It defines no methods
// of its own but wraps three other interfaces: `whosonfirst/go-reader/v2.Reader`, `whosonfirst/go-writer/v3.Writer`
// and `spatial.SpatialIndex`.
type SpatialDatabase interface {
	// Reader reads records from the database.
	reader.Reader
	// Writer writes records to the database.
	writer.Writer
	// SpatialIndex indexes records and performs spatial queries on them.
	spatial.SpatialIndex
}

// registry maps URI schemes to SpatialDatabase initialization functions.
var registry = roster.NewRegistry[SpatialDatabase]()

// SpatialDatabaseInitializationFunc is a function used to create a SpatialDatabase from a URI.
type SpatialDatabaseInitializationFunc = roster.Factory[SpatialDatabase]

// MustRegisterSpatialDatabase is like RegisterSpatialDatabase but panics if registration fails.
func MustRegisterSpatialDatabase(ctx context.Context, scheme string, fn SpatialDatabaseInitializationFunc) {

	err := RegisterSpatialDatabase(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterSpatialDatabase registers 'fn' as the function used to create SpatialDatabase instances for 'scheme'.
func RegisterSpatialDatabase(ctx context.Context, scheme string, fn SpatialDatabaseInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewSpatialDatabase returns a new SpatialDatabase for 'uri', using the initialization function registered for its scheme.
func NewSpatialDatabase(ctx context.Context, uri string) (SpatialDatabase, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered spatial_database schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}
