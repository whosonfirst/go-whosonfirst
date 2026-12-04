package derivatives

import (
	"context"
	"io"

	"github.com/whosonfirst/go-whosonfirst/v4/uri"
)

// NullProvider is a Provider that never returns a record.
type NullProvider struct {
	Provider
}

func init() {
	MustRegisterProvider(context.Background(), "null", NewNullProvider)
}

// NewNullProvider returns a NullProvider; 'uri' is ignored.
func NewNullProvider(ctx context.Context, uri string) (Provider, error) {
	s := &NullProvider{}
	return s, nil
}

// GetFeature always returns ErrNotFound.
func (s *NullProvider) GetFeature(ctx context.Context, id int64, uri_args *uri.URIArgs) (io.ReadSeekCloser, error) {
	return nil, ErrNotFound
}
