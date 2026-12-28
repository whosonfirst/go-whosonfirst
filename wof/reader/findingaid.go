package reader

import (
	"context"
	"fmt"
	"net/url"

	_ "github.com/whosonfirst/go-reader-github/v2"
	_ "github.com/whosonfirst/go-whosonfirst/v5/findingaid/reader"

	wof_reader "github.com/whosonfirst/go-reader/v2"
)

// FINDINGAID_READER_URI is a special reader URI that is replaced with a reader for data.whosonfirst.org using the finding aid.
const FINDINGAID_READER_URI string = "wof-findingaid://"

// ExpandReaderURI returns the reader URI that 'uri' stands for. URIs which are not special are returned unchanged.
func ExpandReaderURI(uri string) string {

	if uri == FINDINGAID_READER_URI {
		// HEAD is each repository's default branch
		return "findingaid://https/data.whosonfirst.org/findingaid?template=https://raw.githubusercontent.com/whosonfirst-data/{repo}/HEAD/data/"
	}

	return uri
}

// IteratorURI returns 'iterator_uri', or if 'reader_uri' is not empty a "reader://" iterator URI which reads records with it.
func IteratorURI(iterator_uri string, reader_uri string) string {

	if reader_uri == "" {
		return iterator_uri
	}

	q := url.Values{}
	q.Set("reader", ExpandReaderURI(reader_uri))

	return "reader://?" + q.Encode()
}

// NewExpandedReader returns a new whosonfirst/go-reader/v2.Reader for 'uri' after passing it through ExpandReaderURI.
func NewExpandedReader(ctx context.Context, uri string) (wof_reader.Reader, error) {

	r, err := wof_reader.NewReader(ctx, ExpandReaderURI(uri))

	if err != nil {
		return nil, fmt.Errorf("Failed to create reader, %w", err)
	}

	return r, nil
}
