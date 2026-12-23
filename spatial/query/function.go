package query

import (
	"context"

	"github.com/aaronland/go-roster/v2"
	"github.com/paulmach/orb"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// SpatialFunction is an interface for spatial functions.
type SpatialFunction interface {
	// Execute performs a specific spatial function.
	Execute(context.Context, database.SpatialDatabase, orb.Geometry, ...spatial.Filter) (spr.StandardPlacesResults, error)
}

// registry maps URI schemes to SpatialFunction initialization functions.
var registry = roster.NewRegistry[SpatialFunction]()

// SpatialFunctionInitializationFunc is a function used to create a SpatialFunction from a URI.
type SpatialFunctionInitializationFunc = roster.Factory[SpatialFunction]

// MustRegisterSpatialFunction is like RegisterSpatialFunction but panics if registration fails.
func MustRegisterSpatialFunction(ctx context.Context, scheme string, fn SpatialFunctionInitializationFunc) {

	err := RegisterSpatialFunction(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterSpatialFunction registers 'fn' as the function used to create SpatialFunction instances for 'scheme'.
func RegisterSpatialFunction(ctx context.Context, scheme string, fn SpatialFunctionInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewSpatialFunction returns a new SpatialFunction for 'uri', using the initialization function registered for its scheme.
func NewSpatialFunction(ctx context.Context, uri string) (SpatialFunction, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered spatial_function schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}
