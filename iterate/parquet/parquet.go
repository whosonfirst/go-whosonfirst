package parquet

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"iter"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	parquet_go "github.com/parquet-go/parquet-go"
	"github.com/whosonfirst/go-ioutil"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate/filters"
	parquet_wof "github.com/whosonfirst/go-whosonfirst/v5/parquet"
)

// DefaultHTTPTimeout is the default time limit for receiving the response headers when fetching a remote Parquet file.
const DefaultHTTPTimeout time.Duration = 30 * time.Second

func init() {
	iterate.MustRegisterIterator(context.Background(), "parquet", NewParquetIterator)
}

// ParquetIterator implements the `Iterator` interface for crawling records in Parquet files produced
// by the `whosonfirst/go-whosonfirst/v4/parquet.ParquetWriter` methods.
type ParquetIterator struct {
	iterate.Iterator
	// The count of documents that have been processed so far.
	seen int64
	// Boolean value indicating whether records are still being iterated.
	iterating *atomic.Bool
	// filters is a `filters.Filters` instance used to include or exclude specific records from being crawled.
	filters filters.Filters
	// http_client is used to fetch remote Parquet files.
	http_client *http.Client
	// max_bytes is the maximum size of a remote Parquet file. Zero or less means no limit.
	max_bytes int64
}

// NewParquetIterator returns a new `ParquetIterator` instance configured by 'uri' in the form of:
//
//	parquet://
//
// Where {PARAMETERS} may be:
//
//   - `?include=` Zero or more `aaronland/go-json-query` query strings containing rules that must match for a document to be considered for further processing.
//   - `?exclude=` Zero or more `aaronland/go-json-query`	query strings containing rules that if matched will prevent a document from being considered for further processing.
//   - `?include_mode=` A valid `aaronland/go-json-query` query mode string for testing inclusion rules.
//   - `?exclude_mode=` A valid `aaronland/go-json-query` query mode string for testing exclusion rules.
//   - `?timeout=` A Go duration string (for example "10s") limiting how long to wait for the response headers of a remote (http or https) Parquet file. Defaults to DefaultHTTPTimeout; "0" disables the limit. (The body is not subject to a time limit since files may be large.)
//   - `?max-bytes=` The maximum size in bytes of a remote Parquet file; larger files produce an error. Defaults to 0 (no limit).
func NewParquetIterator(ctx context.Context, uri string) (iterate.Iterator, error) {

	f, err := filters.NewQueryFiltersFromURI(ctx, uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to create filters from query, %w", err)
	}

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	q := u.Query()

	timeout := DefaultHTTPTimeout

	if q.Has("timeout") {

		d, err := time.ParseDuration(q.Get("timeout"))

		if err != nil || d < 0 {
			return nil, fmt.Errorf("Invalid timeout parameter '%s'", q.Get("timeout"))
		}

		timeout = d
	}

	var max_bytes int64

	if q.Has("max-bytes") {

		n, err := strconv.ParseInt(q.Get("max-bytes"), 10, 64)

		if err != nil || n < 0 {
			return nil, fmt.Errorf("Invalid max-bytes parameter '%s'", q.Get("max-bytes"))
		}

		max_bytes = n
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = timeout

	it := &ParquetIterator{
		filters:     f,
		seen:        int64(0),
		iterating:   new(atomic.Bool),
		http_client: &http.Client{Transport: transport},
		max_bytes:   max_bytes,
	}

	return it, nil
}

// Iterate will return an `iter.Seq2[*Record, error]` for each record encountered in 'uris'.
func (it *ParquetIterator) Iterate(ctx context.Context, uris ...string) iter.Seq2[*iterate.Record, error] {

	return func(yield func(rec *iterate.Record, err error) bool) {

		it.iterating.Swap(true)
		defer it.iterating.Swap(false)

		for _, uri := range uris {

			logger := slog.Default()
			logger = logger.With("uri", uri)

			logger.Debug("Read records from URI")

			u, err := url.Parse(uri)

			if err != nil {

				logger.Error("Failed to parse URI", "error", err)

				if !yield(nil, fmt.Errorf("Failed to parse URI '%s', %w", uri, err)) {
					return
				}

				continue
			}

			var r ReadCloserAt
			var sz int64

			switch u.Scheme {
			case "http", "https":

				rsp, err := it.http_client.Get(uri)

				if err != nil {

					logger.Error("Failed to retrieve URI", "error", err)

					if !yield(nil, fmt.Errorf("Failed to retrieve %s, %w", uri, err)) {
						return
					}

					continue
				}

				if rsp.StatusCode != http.StatusOK {

					rsp.Body.Close()
					logger.Error("Unexpected status code", "status", rsp.Status)

					if !yield(nil, fmt.Errorf("Failed to retrieve %s, unexpected status code: %s", uri, rsp.Status)) {
						return
					}

					continue
				}

				var body io.ReadCloser = rsp.Body

				if it.max_bytes > 0 {

					if rsp.ContentLength > it.max_bytes {

						rsp.Body.Close()

						if !yield(nil, fmt.Errorf("%s is too large (%d bytes, limit is %d)", uri, rsp.ContentLength, it.max_bytes)) {
							return
						}

						continue
					}

					body = http.MaxBytesReader(nil, rsp.Body, it.max_bytes)
				}

				r = NewCachedReaderAt(body)
				sz = rsp.ContentLength

			default:

				f, err := os.Open(uri)

				if err != nil {

					logger.Error("Failed to open URI for reading", "error", err)

					if !yield(nil, fmt.Errorf("Failed to open %s for reading, %w", uri, err)) {
						return
					}

					continue
				}

				info, err := f.Stat()

				if err != nil {

					logger.Error("Failed to stat URI", "error", err)
					f.Close()

					if !yield(nil, fmt.Errorf("Failed to stat %s, %w", uri, err)) {
						return
					}

					continue
				}

				r = f
				sz = info.Size()
			}

			rows, err := parquet_go.Read[*parquet_wof.Record](r, sz)

			if err != nil {

				logger.Error("Failed to create Parquet reader", "error", err)
				r.Close()

				if !yield(nil, fmt.Errorf("Failed to create Parquet reader for %s, %w", uri, err)) {
					return
				}

				continue
			}

			for i, p_rec := range rows {

				path := fmt.Sprintf("%s#%d", uri, i)
				atomic.AddInt64(&it.seen, 1)

				body, err := p_rec.AsGeoJSONBytes()

				if err != nil {

					logger.Error("Failed to derive GeoJSON from record", "record", i, "error", err)
					r.Close()

					if !yield(nil, fmt.Errorf("Failed to derive geojson from record %d for %s, %w", i, path, err)) {
						return
					}

					continue
				}

				br := bytes.NewReader(body)
				rsc, err := ioutil.NewReadSeekCloser(br)

				if err != nil {

					logger.Error("Failed to create ReadSeekCloser for record", "record", i, "error", err)
					r.Close()

					if !yield(nil, fmt.Errorf("Failed to create ReadSeekCloser for record %d of %s, %w", i, path, err)) {
						return
					}

					continue
				}

				if it.filters != nil {

					ok, err := iterate.ApplyFilters(ctx, rsc, it.filters)

					if err != nil {
						rsc.Close()
						if !yield(nil, fmt.Errorf("Failed to apply filters for '%s', %w", path, err)) {
							return
						}

						continue
					}

					if !ok {
						rsc.Close()
						continue
					}

				}

				rec := &iterate.Record{
					Path: path,
					Body: rsc,
				}

				if !yield(rec, nil) {
					r.Close()
					return
				}
			}

			r.Close()
			logger.Debug("Finished processing URI", "count seen (total)", it.Seen())
		}
	}
}

// Seen returns the total number of records processed so far.
func (it *ParquetIterator) Seen() int64 {
	return atomic.LoadInt64(&it.seen)
}

// IsIterating returns a boolean value indicating whether 'it' is still processing documents.
func (it *ParquetIterator) IsIterating() bool {
	return it.iterating.Load()
}

// Close performs any implementation specific tasks before terminating the iterator.
func (it *ParquetIterator) Close() error {
	return nil
}
