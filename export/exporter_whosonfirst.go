package export

import (
	"context"
	"fmt"
	"net/url"
)

// WhosOnFirstExporter is an Exporter that exports records using the standard Who's On First [Export] function.
type WhosOnFirstExporter struct {
	// Exporter is the embedded interface; it is not set.
	Exporter
}

func init() {

	ctx := context.Background()

	err := RegisterExporter(ctx, "whosonfirst", NewWhosOnFirstExporter)

	if err != nil {
		panic(err)
	}
}

// NewWhosOnFirstExporter returns a new WhosOnFirstExporter. It returns an error if uri can't be parsed;
// no other part of the URI is used.
func NewWhosOnFirstExporter(ctx context.Context, uri string) (Exporter, error) {

	_, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	ex := WhosOnFirstExporter{}
	return &ex, nil
}

// Export calls the package level [Export] function on feature.
func (ex *WhosOnFirstExporter) Export(ctx context.Context, feature []byte) (bool, []byte, error) {
	return Export(ctx, feature)
}
