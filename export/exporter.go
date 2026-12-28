package export

import (
	"context"

	"github.com/aaronland/go-roster/v2"
)

// Exporter is the interface for customizing the export of Who's On First records.
type Exporter interface {
	// Export will perform all the steps necessary to "export" (as in create or update) a Who's On First feature record taking care to ensure correct formatting, default values and validation. It returns a boolean value indicating whether the feature was changed during the export process.
	Export(context.Context, []byte) (bool, []byte, error)
}

// registry maps URI schemes to Exporter initialization functions.
var registry = roster.NewRegistry[Exporter]()

// ExporterInitializationFunc is a function used to create an Exporter from a URI.
type ExporterInitializationFunc = roster.Factory[Exporter]

// MustRegisterExporter is like RegisterExporter but panics if registration fails.
func MustRegisterExporter(ctx context.Context, scheme string, fn ExporterInitializationFunc) {

	err := RegisterExporter(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterExporter registers 'fn' as the function used to create Exporter instances for 'scheme'.
func RegisterExporter(ctx context.Context, scheme string, fn ExporterInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewExporter returns a new Exporter for 'uri', using the initialization function registered for its scheme.
func NewExporter(ctx context.Context, uri string) (Exporter, error) {
	return registry.New(ctx, uri)
}

// ExporterSchemes returns the list of registered exporter schemes.
func ExporterSchemes() []string {
	return registry.Schemes(context.Background())
}
