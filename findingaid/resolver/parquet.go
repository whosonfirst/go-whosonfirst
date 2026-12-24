package resolver

import (
	"context"
	"fmt"
	"net/url"

	"github.com/parquet-go/parquet-go"
	sfom_parquet "github.com/sfomuseum/go-parquet"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/producer"
)

// ParquetResolver implements [Resolver] for a finding aid stored in a Parquet file
// produced by `github.com/whosonfirst/go-whosonfirst/v5/findingaid/producer.ParquetProducer`.
type ParquetResolver struct {
	// Resolver is the embedded interface; it is left nil and its methods are implemented by ParquetResolver.
	Resolver
	// reader reads the underlying Parquet file.
	reader sfom_parquet.ReadCloserAt
	// parquet_file is the opened Parquet file.
	parquet_file *parquet.File
}

func init() {
	ctx := context.Background()
	RegisterResolver(ctx, "parquet", NewParquetResolver)
}

// NewParquetResolver will return a new `Resolver` instance for resolving repository names
// and IDs stored in a Parquet database. 'uri' takes one of these forms:
//
//	parquet:///path/to/file.parquet
//	parquet://?uri={URI}
//
// Where {URI} is a local path or an http(s) URL. A URL with its own query string must be escaped.
//
// A remote file is read using HTTP range requests, fetching data as it is needed, if the server supports them.
// Otherwise it is downloaded in to memory and kept there until the resolver is closed.
func NewParquetResolver(ctx context.Context, uri string) (Resolver, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URL, %w", err)
	}

	path := u.Path
	q := u.Query()

	if q.Has("uri") {
		path = q.Get("uri")
	}

	reader, sz, err := sfom_parquet.OpenURI(path)

	if err != nil {
		return nil, fmt.Errorf("Failed to open %s, %w", path, err)
	}

	pf, err := parquet.OpenFile(reader, sz)

	if err != nil {
		reader.Close()
		return nil, err
	}

	f := &ParquetResolver{
		reader:       reader,
		parquet_file: pf,
	}

	return f, nil
}

// GetRepo returns the name of the repository associated with this ID in a Who's On First finding aid. It returns
// ErrNotFound if there is no record for 'id'.
func (r *ParquetResolver) GetRepo(ctx context.Context, id int64) (string, error) {

	records, err := sfom_parquet.FindRecordByIdWithParquetFileAll[*producer.ParquetRecord, int64](r.reader, r.parquet_file, id)

	if err != nil {
		return "", err
	}

	switch len(records) {
	case 0:
		return "", ErrNotFound
	case 1:
		return records[0].Repo, nil
	default:
		return "", fmt.Errorf("Multiple results")
	}
}

// Close closes the underlying Parquet reader.
func (r ParquetResolver) Close() error {

	return r.reader.Close()
}
