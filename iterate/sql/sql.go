package sql

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	_ "github.com/whosonfirst/go-whosonfirst/v5/database/sql"

	sfom_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-ioutil"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate/filters"
)

func init() {
	iterate.MustRegisterIterator(context.Background(), "sql", NewSQLIterator)
}

// SQLIterator implements the `Iterator` interface for crawling records in `database/sql` databases with a "geojson" table as defined by the `whosonfirst/go-whosonfirst/v5/database/sql` package.
type SQLIterator struct {
	// Iterator is the embedded interface; it is left nil and its methods are implemented by SQLIterator.
	iterate.Iterator
	// engine is the `database/sql` engine (driver) to use for database connections.
	engine string
	// filters is a `filters.Filters` instance used to include or exclude specific records from being crawled.
	filters filters.Filters
	// throttle is a channel used to control the maximum number of database rows that will be processed simultaneously.
	throttle chan bool
	// seen is the count of documents that have been processed.
	seen int64
	// iterating is a boolean value indicating whether records are still being iterated.
	iterating *atomic.Bool
}

// NewSQLIterator constructs a [SQLIterator] from a URI of the form:
//
//	sql://{ENGINE}?{PARAMETERS}
//
// Where {ENGINE} is a registered `database/sql` driver and {PARAMETERS} may be:
//
//   - `?include=` Zero or more `aaronland/go-json-query` query strings containing rules that must match for a document to be considered for further processing.
//   - `?exclude=` Zero or more `aaronland/go-json-query`	query strings containing rules that if matched will prevent a document from being considered for further processing.
//   - `?include_mode=` A valid `aaronland/go-json-query` query mode string for testing inclusion rules.
//   - `?exclude_mode=` A valid `aaronland/go-json-query` query mode string for testing exclusion rules.
//   - `?processes=` An optional number assigning the maximum number of database rows that will be processed simultaneously. (Default is defined by `runtime.NumCPU()`.)
func NewSQLIterator(ctx context.Context, uri string) (iterate.Iterator, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	q := u.Query()

	max_procs := runtime.NumCPU()

	if q.Get("processes") != "" {

		procs, err := strconv.ParseInt(q.Get("processes"), 10, 64)

		if err != nil {
			return nil, fmt.Errorf("Failed to parse 'processes' parameter, %w", err)
		}

		max_procs = int(procs)
		if max_procs <= 0 {
			return nil, fmt.Errorf("processes must be positive")
		}
	}

	throttle_ch := make(chan bool, max_procs)

	for i := 0; i < max_procs; i++ {
		throttle_ch <- true
	}

	f, err := filters.NewQueryFiltersFromQuery(ctx, q)

	if err != nil {
		return nil, fmt.Errorf("Failed to create query filters, %w", err)
	}

	it := &SQLIterator{
		engine:    u.Host,
		filters:   f,
		throttle:  throttle_ch,
		seen:      int64(0),
		iterating: new(atomic.Bool),
	}

	return it, nil
}

// Iterate will return an `iter.Seq2[*Record, error]` for each record in the "geojson" table of each database in 'uris',
// which are database DSNs. The `Path` of every record is `iterate.STDIN` and records are not yielded in any particular order.
func (it *SQLIterator) Iterate(ctx context.Context, uris ...string) iter.Seq2[*iterate.Record, error] {

	return func(yield func(rec *iterate.Record, err error) bool) {

		it.iterating.Swap(true)
		defer it.iterating.Swap(false)

		for _, uri := range uris {
			if !it.iterateDatabase(ctx, uri, yield) {
				return
			}
		}
	}
}

// iterateDatabase yields the records of the database whose DSN is 'uri'. It returns false if iteration
// should stop.
func (it *SQLIterator) iterateDatabase(ctx context.Context, uri string, yield func(*iterate.Record, error) bool) bool {

	db_q := url.Values{
		"dsn": {uri},
	}

	db_uri := url.URL{
		Scheme:   "sql",
		Host:     it.engine,
		RawQuery: db_q.Encode(),
	}

	conn, err := sfom_sql.OpenWithURI(ctx, db_uri.String())

	if err != nil {
		yield(nil, err)
		return false
	}

	defer conn.Close()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	rows, err := conn.QueryContext(ctx, "SELECT id, body FROM geojson")

	if err != nil {
		return yield(nil, fmt.Errorf("Failed to query 'geojson' table with '%s', %w", uri, err))
	}

	defer rows.Close()

	type result struct {
		rec *iterate.Record
		err error
	}

	results := make(chan result)

	send := func(rec *iterate.Record, err error) {
		select {
		case results <- result{rec, err}:
		case <-ctx.Done():
			if rec != nil {
				rec.Body.Close()
			}
		}
	}

	go func() {
		defer close(results)
		var workers sync.WaitGroup
		defer workers.Wait()

		for rows.Next() {
			var id int64
			var body string
			if err := rows.Scan(&id, &body); err != nil {
				send(nil, fmt.Errorf("Failed to scan row with '%s', %w", uri, err))
				continue
			}
			select {
			case <-ctx.Done():
				return
			case <-it.throttle:
			}
			atomic.AddInt64(&it.seen, 1)
			workers.Go(func() {
				defer func() { it.throttle <- true }()
				rsc, err := ioutil.NewReadSeekCloser(strings.NewReader(body))
				if err != nil {
					send(nil, fmt.Errorf("Failed to create reader for record %d, %w", id, err))
					return
				}
				if it.filters != nil {
					ok, err := iterate.ApplyFilters(ctx, rsc, it.filters)
					if err != nil || !ok {
						rsc.Close()
						if err != nil {
							send(nil, fmt.Errorf("Failed to filter record %d, %w", id, err))
						}
						return
					}
				}
				send(iterate.NewRecord(iterate.STDIN, rsc), nil)
			})
		}
	}()

	for res := range results {
		if !yield(res.rec, res.err) {
			cancel()
			for pending := range results {
				if pending.rec != nil {
					pending.rec.Body.Close()
				}
			}
			return false
		}
	}
	if err := rows.Err(); err != nil {
		yield(nil, err)
		return false
	}
	return true
}

// Seen returns the total number of records processed so far.
func (it *SQLIterator) Seen() int64 {
	return atomic.LoadInt64(&it.seen)
}

// IsIterating returns a boolean value indicating whether 'it' is still processing documents.
func (it *SQLIterator) IsIterating() bool {
	return it.iterating.Load()
}

// Close performs any implementation specific tasks before terminating the iterator.
func (it *SQLIterator) Close() error {
	return nil
}
