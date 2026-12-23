package fetch

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/whosonfirst/go-ioutil"
	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
	"github.com/whosonfirst/go-writer/v3"
)

// Options is a struct containing configuration options for fetching Who's On First records.
type Options struct {
	// Timings is a boolean flag to indicate whether the time taken to process each ID should be logged (at debug level).
	Timings bool
	// MaxClients is the maximum number of records read and written concurrently. It must be greater than zero.
	MaxClients int
	// Retries is the number of times to retry a failed attempt to read a Who's On First record.
	Retries int
	// Strict, if true, causes FetchIDs to return an error when any given record can not be fetched. Otherwise errors are only logged.
	Strict bool
}

// DefaultOptions returns an `Options` instance with timings and retries disabled, the maximum number of simultaneous
// clients set to 10 and strict mode enabled. The error is always nil.
func DefaultOptions() (*Options, error) {

	o := Options{
		Timings:    false,
		MaxClients: 10,
		Retries:    0,
		Strict:     true,
	}

	return &o, nil
}

// inflight tracks a record that is being fetched so that other callers can wait for its result.
type inflight struct {
	// done is closed when the record has been copied or the attempt has failed.
	done chan struct{}
	// err is the error from copying the record, if any. It may only be read once done is closed.
	err error
	// cancelled reports whether the attempt failed and its context was done. It may only be read once done is closed.
	cancelled bool
}

// Fetcher is a struct for retrieving Who's On First documents.
type Fetcher struct {
	// reader is the source of records.
	reader reader.Reader
	// writer is the destination for records.
	writer writer.Writer
	// processing maps the IDs currently being fetched to their *inflight state.
	processing *sync.Map
	// processed holds the IDs that have been successfully copied.
	processed *sync.Map
	// throttle holds the tokens that limit the number of concurrent copies.
	throttle chan bool
	// options is the Fetcher's configuration.
	options *Options
}

// NewFetcher returns a new `Fetcher` instance configured to read Who's On First documents using 'rdr' and to store
// them using 'wr'. Additional configuration options are defined by 'opts'. The error is always nil.
func NewFetcher(ctx context.Context, rdr reader.Reader, wr writer.Writer, opts *Options) (*Fetcher, error) {

	processing := new(sync.Map)
	processed := new(sync.Map)

	max_fetch := opts.MaxClients
	throttle := make(chan bool, max_fetch)

	for range max_fetch {
		throttle <- true
	}

	f := Fetcher{
		reader:     rdr,
		writer:     wr,
		options:    opts,
		processing: processing,
		processed:  processed,
		throttle:   throttle,
	}

	return &f, nil
}

// FetchIDs retrieves Who's On First documents matching 'ids'. If 'belongs_to' is non-empty it is assumed to be
// a list of valid Who's On First placetypes and used to determine additional ancestor records listed in each
// record's hierarchies that will subsequently be fetched; the single value "all" selects every ID in the record's
// wof:belongsto property. Negative IDs are skipped. It returns, in no particular order, all the IDs successfully
// processed by f so far, including those from earlier calls.
func (f *Fetcher) FetchIDs(ctx context.Context, ids []int64, belongs_to ...string) ([]int64, error) {

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make(chan error, len(ids))

	for _, id := range ids {
		slog.Debug("Schedule ID for fetching", "id", id)

		go func() {
			results <- f.fetchID(ctx, id, belongs_to...)
		}()
	}

	var fetch_err error

	for remaining := len(ids); remaining > 0; remaining-- {

		err := <-results

		if err == nil {
			continue
		}

		slog.Error("Failed to fetch ID", "error", err)

		// Keep draining results so that no fetches are still running when we return
		if f.options.Strict && fetch_err == nil {
			fetch_err = fmt.Errorf("Failed to fetch ID (%d remaining), %w", remaining-1, err)
			cancel()
		}
	}

	if fetch_err != nil {
		return nil, fetch_err
	}

	processed := make([]int64, 0)

	f.processed.Range(func(k any, v any) bool {
		id := k.(int64)
		processed = append(processed, id)
		slog.Debug("Record processed", "id", id, "total", len(processed))
		return true
	})

	return processed, nil
}

// FetchID will retrieve the Who's On First record for 'id'. 'fetch_belongsto' determines which ancestor records are
// also fetched, as described in FetchIDs. This method is designed to be run in a Go routine: any error is sent to
// 'err_ch' and then 'done_ch' is always signalled. Nothing is fetched if 'ctx' is already done.
func (f *Fetcher) FetchID(ctx context.Context, id int64, fetch_belongsto []string, done_ch chan bool, err_ch chan error) {

	defer func() {
		done_ch <- true
	}()

	select {

	case <-ctx.Done():
		return
	default:
		// pass
	}

	err := f.fetchID(ctx, id, fetch_belongsto...)

	if err != nil {
		err_ch <- err
	}
}

// fetchID will retrieve the Who's On First record for 'id', waiting for any fetch of it already in progress, and then
// the ancestors selected by 'belongs_to' as described in FetchIDs.
func (f *Fetcher) fetchID(ctx context.Context, id int64, belongs_to ...string) error {

	logger := slog.Default()
	logger = logger.With("id", id)

	if id < 0 {
		return nil
	}

	var current *inflight

	for {

		_, ok := f.processed.Load(id)

		if ok {
			logger.Debug("ID has already been processed, skipping")
			return nil
		}

		v, loaded := f.processing.LoadOrStore(id, &inflight{done: make(chan struct{})})
		current = v.(*inflight)

		if !loaded {
			break
		}

		logger.Debug("ID is being processed, waiting")

		select {
		case <-current.done:
		case <-ctx.Done():
			return ctx.Err()
		}

		// Try again if whoever was fetching this ID gave up but we haven't
		if current.cancelled && ctx.Err() == nil {
			continue
		}

		return current.err
	}

	if f.options.Timings {

		t1 := time.Now()

		defer func() {
			logger.Debug("Time to process ID", "time", time.Since(t1))
		}()
	}

	body, err := f.copyRecord(ctx, id)

	current.err = err
	current.cancelled = err != nil && ctx.Err() != nil
	f.processing.Delete(id)
	close(current.done)

	if err != nil {
		return err
	}

	count_belongs_to := len(belongs_to)

	if count_belongs_to > 0 {

		ids := make([]int64, 0)

		if count_belongs_to == 1 && belongs_to[0] == "all" {

			ids = properties.BelongsTo(body)

		} else {

			hiers := properties.Hierarchies(body)

			for _, h := range hiers {

				for pt, other_id := range h {

					possible := !slices.Contains(ids, other_id)

					if possible == false {
						continue
					}

					pt = strings.Replace(pt, "_id", "", -1)

					if slices.Contains(belongs_to, pt) {
						ids = append(ids, other_id)
					}

				}
			}
		}

		if len(ids) > 0 {

			logger.Debug("Fetch ancecestors", "count", len(ids))
			_, err = f.FetchIDs(ctx, ids)

			if err != nil {
				return fmt.Errorf("Failed to fetch ancestors for %d, %w", id, err)
			}
		}
	}

	return nil
}

// copyRecord reads the record for 'id', writes it and returns its body. It holds a throttle token
// only for its own duration so that fetching ancestors can't deadlock waiting for one. The body is nil if 'id' has
// already been processed.
func (f *Fetcher) copyRecord(ctx context.Context, id int64) ([]byte, error) {

	logger := slog.Default()
	logger = logger.With("id", id)

	// Another caller may have finished with this ID since we last checked
	if _, ok := f.processed.Load(id); ok {
		return nil, nil
	}

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	select {
	case <-f.throttle:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	defer func() {
		f.throttle <- true
	}()

	logger.Debug("Processing ID")

	path, err := uri.Id2RelPath(id)

	if err != nil {
		logger.Error("Failed to derive path", "error", err)
		return nil, fmt.Errorf("Failed to derive path for ID, %w", err)
	}

	var infile io.ReadCloser
	var read_err error

	attempts := f.options.Retries + 1

	for attempts > 0 {

		infile, read_err = f.reader.Read(ctx, path)

		attempts = attempts - 1

		if read_err == nil {
			break
		}
	}

	if read_err != nil {
		logger.Error("Failed to open record for reading", "error", read_err)
		return nil, fmt.Errorf("Failed to open record for reading for ID, %w", read_err)
	}

	defer func() {
		infile.Close()
	}()

	body, err := io.ReadAll(infile)

	if err != nil {
		logger.Error("Failed to read body", "error", err)
		return nil, fmt.Errorf("Failed to read body, %w", err)
	}

	br := bytes.NewReader(body)
	fh, err := ioutil.NewReadSeekCloser(br)

	if err != nil {
		return nil, fmt.Errorf("Failed to create ReadSeekCloser, %w", err)
	}

	_, write_err := f.writer.Write(ctx, path, fh)

	if write_err != nil {
		logger.Error("Failed to write record", "path", path, "error", err)
		return nil, fmt.Errorf("Failed to write record, %w", write_err)
	}

	f.processed.Store(id, true)

	return body, nil
}
