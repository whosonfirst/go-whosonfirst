// Package distribution defines an interface for building distributions of Who's On First data, and a registry
// of implementations identified by URI scheme.
package distribution

import (
	"context"

	"github.com/aaronland/go-roster/v2"
	wof_writer "github.com/whosonfirst/go-writer/v3"
)

// Distribution is built from the records of one or more sources. Callers write each source with its own writer,
// close it, and then call Commit. Abort should always be called once the Distribution is no longer needed, for
// example using defer. Implementations are not required to be safe for concurrent use.
type Distribution interface {
	// NewSourceWriter returns a go-writer.Writer which adds each GeoJSON feature written to it to the
	// distribution, as part of the source 'name'. Closing it completes the source.
	NewSourceWriter(ctx context.Context, name string) (wof_writer.Writer, error)
	// Commit completes the distribution. It should be called once every source writer has been closed.
	Commit(context.Context) error
	// Abort discards anything which is incomplete and releases any resources. Anything completed by closing
	// a source writer, or by Commit, is kept.
	Abort()
}

// registry maps URI schemes to Distribution initialization functions.
var registry = roster.NewRegistry[Distribution]()

// DistributionInitializationFunc is a function used to create a Distribution from a URI.
type DistributionInitializationFunc = roster.Factory[Distribution]

// RegisterDistribution registers 'fn' as the function used to create Distribution instances for 'scheme'.
func RegisterDistribution(ctx context.Context, scheme string, fn DistributionInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewDistribution returns a new Distribution for 'uri', using the initialization function registered for its scheme.
func NewDistribution(ctx context.Context, uri string) (Distribution, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered distribution schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}
