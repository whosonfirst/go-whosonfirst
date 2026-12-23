package derivatives

import (
	"context"
	"io"
	"net/url"

	_ "github.com/whosonfirst/go-reader-github/v2"
	_ "github.com/whosonfirst/go-whosonfirst/v5/findingaid/reader"

	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// ReaderProvider is a Provider that retrieves records using a go-reader Reader.
type ReaderProvider struct {
	// Provider is the embedded interface; it is not set.
	Provider
	// reader is the Reader that records are read from.
	reader reader.Reader
}

func init() {
	MustRegisterProvider(context.Background(), "reader", NewReaderProvider)
}

// NewReaderProvider returns a ReaderProvider for 'uri'. The "reader-uri" query parameter is the URI used to create the
// underlying reader.Reader.
func NewReaderProvider(ctx context.Context, uri string) (Provider, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, err
	}

	q := u.Query()

	reader_uri := q.Get("reader-uri")

	r, err := reader.NewReader(ctx, reader_uri)

	if err != nil {
		return nil, err
	}

	s := &ReaderProvider{
		reader: r,
	}
	return s, nil
}

// GetFeature reads the record with ID 'id' from the underlying reader, using the relative path derived from 'id' and 'uri_args'.
func (s *ReaderProvider) GetFeature(ctx context.Context, id int64, uri_args *uri.URIArgs) (io.ReadSeekCloser, error) {

	rel_path, err := uri.Id2RelPath(id, uri_args)

	if err != nil {
		return nil, err
	}

	return s.reader.Read(ctx, rel_path)
}
