package indexer

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"runtime"
	"sync"
	"time"

	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
)

// IndexerPostIndexFunc is a custom function to invoke after a record has been indexed.
type IndexerPostIndexFunc func(context.Context, *sql.DB, []database_sql.Table, any) error

// IndexerLoadRecordFunc is a custom function to be invoked for each record processed by the `IndexURIs` method.
type IndexerLoadRecordFunc func(context.Context, string, io.ReadSeeker, ...any) (any, error)

// Indexer is a struct that provides methods for indexing records in one or more SQL database tables.
type Indexer struct {
	// table_timings is intended to hold the time spent indexing each table; it is currently unused.
	table_timings map[string]time.Duration
	// mu serializes writes to the database.
	mu *sync.RWMutex
	// options are the settings the Indexer was created with.
	options *IndexerOptions
}

// defaultBatchSize is the IndexerOptions.BatchSize used when none is specified.
const defaultBatchSize = 500

// IndexerOptions defines configuration options for [NewIndexer].
type IndexerOptions struct {
	// DB is the `sql.DB` instance that records will be indexed in.
	DB *sql.DB
	// Tables is the list of `sfomuseum/go-database/sql.Table` instances that records will be indexed in.
	Tables []database_sql.Table
	// LoadRecordFunc is a required callback function invoked for each record processed by the `IndexURIs`
	// and `IndexIteratorRecord` methods. Records for which it returns nil are not indexed.
	LoadRecordFunc IndexerLoadRecordFunc
	// PostIndexFunc is an optional custom function to invoke after a record has been indexed.
	PostIndexFunc IndexerPostIndexFunc
	// Workers is the maximum number of Go routines (workers) to use when loading records.
	// When zero or negative, the number of CPUs is used.
	Workers int
	// BatchSize is the maximum number of records committed per SQL transaction in IndexURIs.
	// When zero or negative, defaultBatchSize (500) is used.
	BatchSize int
}

// NewIndexer returns an [Indexer] configured with 'opts'. Zero or negative values for Workers and BatchSize in
// 'opts' are replaced with their defaults. The error is always nil.
func NewIndexer(opts *IndexerOptions) (*Indexer, error) {

	if opts.Workers <= 0 {
		opts.Workers = runtime.NumCPU()
		slog.Debug("No worker count set, assigning automatically", "workers", opts.Workers)
	}

	if opts.BatchSize <= 0 {
		opts.BatchSize = defaultBatchSize
	}

	table_timings := make(map[string]time.Duration)
	mu := new(sync.RWMutex)

	i := Indexer{
		table_timings: table_timings,
		mu:            mu,
		options:       opts,
	}

	return &i, nil
}

// IndexURIs will index records returned by the `whosonfirst/go-whosonfirst-iterate` instance for 'uris'.
// Records are loaded concurrently across Workers goroutines and committed in batches on a single writer goroutine.
func (idx *Indexer) IndexURIs(ctx context.Context, iterator_uri string, uris ...string) error {

	iter, err := iterate.NewIterator(ctx, iterator_uri)

	if err != nil {
		return fmt.Errorf("Failed to create new iterator, %w", err)
	}

	defer iter.Close()

	iter_workers := idx.options.Workers
	batch_size := idx.options.BatchSize
	if batch_size <= 0 {
		batch_size = defaultBatchSize
	}

	iter_throttle := make(chan bool, iter_workers)
	for range iter_workers {
		iter_throttle <- true
	}

	iter_ctx, iter_cancel := context.WithCancel(ctx)
	defer iter_cancel()

	var err_once sync.Once
	var iter_err error
	recordErr := func(err error) {
		err_once.Do(func() {
			slog.Error("Received indexing error", "error", err)
			iter_err = err
			iter_cancel()
		})
	}

	records_ch := make(chan any, batch_size)
	writer_done := make(chan struct{})

	go func() {
		defer close(writer_done)

		batch := make([]any, 0, batch_size)

		flush := func() bool {
			if len(batch) == 0 {
				return true
			}

			if err := idx.indexBatch(iter_ctx, batch); err != nil {
				recordErr(err)
				batch = batch[:0]
				return false
			}

			batch = batch[:0]
			return true
		}

		for rec := range records_ch {
			if iter_ctx.Err() != nil {
				continue
			}

			batch = append(batch, rec)

			if len(batch) >= batch_size {
				flush()
			}
		}

		if iter_ctx.Err() == nil {
			flush()
		}
	}()

	iter_wg := new(sync.WaitGroup)

	for rec, err := range iter.Iterate(iter_ctx, uris...) {

		if err != nil {
			recordErr(err)
			break
		}

		if iter_ctx.Err() != nil {
			rec.Body.Close()
			break
		}

		select {
		case <-iter_throttle:
		case <-iter_ctx.Done():
			rec.Body.Close()
			continue
		}

		iter_wg.Go(func() {

			logger := slog.Default()
			logger = logger.With("path", rec.Path)

			logger.Debug("Process record")

			defer func() {
				rec.Body.Close()
				iter_throttle <- true
			}()

			record, err := idx.options.LoadRecordFunc(iter_ctx, rec.Path, rec.Body)

			if err != nil {
				logger.Error("Failed to load record", "error", err)
				recordErr(fmt.Errorf("Failed to load record func, %w", err))
				return
			}

			if record == nil {
				return
			}

			select {
			case records_ch <- record:
			case <-iter_ctx.Done():
			}
		})
	}

	iter_wg.Wait()
	close(records_ch)
	<-writer_done

	if iter_err != nil {
		return iter_err
	}

	// A cancelled run stops early and drops unflushed records, so it must not report success
	return ctx.Err()
}

// indexBatch indexes 'records' in every table within a single transaction and then, once committed,
// calls PostIndexFunc (if set) for each of them.
func (idx *Indexer) indexBatch(ctx context.Context, records []any) error {

	idx.mu.Lock()
	defer idx.mu.Unlock()

	tx, err := idx.options.DB.BeginTx(ctx, nil)

	if err != nil {
		return fmt.Errorf("Failed to begin transaction, %w", err)
	}

	for _, record := range records {
		for _, t := range idx.options.Tables {
			if err := t.IndexRecord(ctx, idx.options.DB, tx, record); err != nil {
				tx.Rollback()
				return fmt.Errorf("Failed to index record in table %s, %w", t.Name(), err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("Failed to commit batch transaction, %w", err)
	}

	if idx.options.PostIndexFunc != nil {
		for _, record := range records {
			if err := idx.options.PostIndexFunc(ctx, idx.options.DB, idx.options.Tables, record); err != nil {
				return fmt.Errorf("Post index func failed, %w", err)
			}
		}
	}

	slog.Debug("Indexed batch", "count", len(records))
	return nil
}

// IndexIteratorRecord will index 'rec' in the underlying database.
func (idx *Indexer) IndexIteratorRecord(ctx context.Context, rec *iterate.Record) error {

	logger := slog.Default()
	logger = logger.With("path", rec.Path)

	record, err := idx.options.LoadRecordFunc(ctx, rec.Path, rec.Body)

	if err != nil {
		return fmt.Errorf("Failed to load record func, %w", err)
	}

	if record == nil {
		return nil
	}

	idx.mu.Lock()
	defer idx.mu.Unlock()

	err = database_sql.IndexRecord(ctx, idx.options.DB, record, idx.options.Tables...)

	if err != nil {
		return fmt.Errorf("Failed to index record, %w", err)
	}

	if idx.options.PostIndexFunc != nil {

		err := idx.options.PostIndexFunc(ctx, idx.options.DB, idx.options.Tables, record)

		if err != nil {
			return fmt.Errorf("Post index func failed, %w", err)
		}
	}

	logger.Debug("Indexed database record")
	return nil
}
