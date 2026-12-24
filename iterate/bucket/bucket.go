package bucket

import (
	"context"
	"fmt"
	"iter"
	"log/slog"
	"net/url"
	"strings"
	"sync"

	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"gocloud.dev/blob"
)

// PREFIX is the scheme prefix for bucket iterator URIs (for example "bucket-file://" or "bucket-s3://");
// the remainder is the `gocloud.dev/blob` scheme of the underlying bucket.
const PREFIX string = "bucket-"

// register_mu guards register_map so that RegisterSchemes can safely be called multiple times.
// (A sync.OnceFunc is deliberately not used for this.)
var register_mu = new(sync.RWMutex)

// register_map tracks which bucket iterator schemes have already been registered.
var register_map = map[string]bool{}

// BucketIterator implements the `Iterator` interface for crawling records in a `gocloud.dev/blob.Bucket` bucket.
type BucketIterator struct {
	// bucket is the `gocloud.dev/blob.Bucket` instance where records are stored.
	bucket *blob.Bucket
	// iterator is the underlying `FSIterator` instance for crawling records.
	iterator iterate.Iterator
}

func init() {

	ctx := context.Background()
	err := RegisterSchemes(ctx)

	if err != nil {
		panic(err)
	}
}

// RegisterSchemes will explicitly register all the schemes associated with the `gocloud.dev/blob` interface.
func RegisterSchemes(ctx context.Context) error {

	register_mu.Lock()
	defer register_mu.Unlock()

	for _, scheme := range blob.DefaultURLMux().BucketSchemes() {

		scheme = PREFIX + scheme
		slog.Debug("Register bucket iterator scheme", "scheme", scheme)

		_, exists := register_map[scheme]

		if exists {
			continue
		}

		err := iterate.RegisterIterator(ctx, scheme, NewBucketIterator)

		if err != nil {
			return fmt.Errorf("Failed to register blob writer for '%s', %w", scheme, err)
		}

		register_map[scheme] = true
	}

	return nil
}

// NewBucketIterator returns a new `BucketIterator` where 'uri' takes the form of:
//
//	bucket-{SCHEME}://?{PARAMETERS}
//
// Where {SCHEME} is a registered `gocloud.dev/blob` driver and {PARAMETERS} may be:
//
//   - `?include=` Zero or more `aaronland/go-json-query` query strings containing rules that must match for a document to be considered for further processing.
//   - `?exclude=` Zero or more `aaronland/go-json-query`	query strings containing rules that if matched will prevent a document from being considered for further processing.
//   - `?include_mode=` A valid `aaronland/go-json-query` query mode string for testing inclusion rules.
//   - `?exclude_mode=` A valid `aaronland/go-json-query` query mode string for testing exclusion rules.
//
// {PARAMETERS}, other than the ones above and those starting with "_" (see `iterate.NewConcurrentIterator`),
// are also passed to `gocloud.dev/blob.OpenBucket` as part of the bucket URI.
func NewBucketIterator(ctx context.Context, uri string) (iterate.Iterator, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, err
	}

	u.Scheme = strings.Replace(u.Scheme, PREFIX, "", 1)

	iterator_uri := u.String()

	// The blob provider rejects parameters meant for the iterator
	q := u.Query()

	for k := range q {

		switch {
		case k == "include", k == "exclude", k == "include_mode", k == "exclude_mode", strings.HasPrefix(k, "_"):
			q.Del(k)
		}
	}

	u.RawQuery = q.Encode()

	bucket, err := blob.OpenBucket(ctx, u.String())

	if err != nil {
		return nil, err
	}

	fs_iter, err := iterate.NewFSIterator(ctx, iterator_uri, bucket)

	if err != nil {
		bucket.Close()
		return nil, err
	}

	it := &BucketIterator{
		iterator: fs_iter,
		bucket:   bucket,
	}

	return it, nil
}

// Iterate will return an `iter.Seq2[*Record, error]` for each record encountered in 'uris'.
func (it *BucketIterator) Iterate(ctx context.Context, uris ...string) iter.Seq2[*iterate.Record, error] {
	return it.iterator.Iterate(ctx, uris...)
}

// Seen returns the total number of records processed so far.
func (it *BucketIterator) Seen() int64 {
	return it.iterator.Seen()
}

// IsIterating returns a boolean value indicating whether 'it' is still processing documents.
func (it *BucketIterator) IsIterating() bool {
	return it.iterator.IsIterating()
}

// Close performs any implementation specific tasks before terminating the iterator.
func (it *BucketIterator) Close() error {

	err := it.iterator.Close()

	if err != nil {
		return err
	}

	return it.bucket.Close()
}
