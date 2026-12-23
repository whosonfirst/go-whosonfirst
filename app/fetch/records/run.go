package records

import (
	"context"
	"flag"
	"fmt"
	"log/slog"

	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/fetch"
	"github.com/whosonfirst/go-writer/v3"
)

// Run fetches records using the default flag set, parsed from the command line.
func Run(ctx context.Context) error {
	fs := DefaultFlagSet()
	return RunWithFlagSet(ctx, fs)
}

// RunWithFlagSet derives a RunOptions from fs and calls RunWithOptions.
func RunWithFlagSet(ctx context.Context, fs *flag.FlagSet) error {

	opts, err := DeriveRunOptionsFromFlagSet(fs)

	if err != nil {
		return err
	}

	return RunWithOptions(ctx, opts)
}

// RunWithOptions fetches the records in opts.IDs (and, if set, those belonging to them) from the reader
// in opts, writes them to the writer in opts and prints the ID of each fetched record to STDOUT.
func RunWithOptions(ctx context.Context, opts *RunOptions) error {

	if opts.Verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	r, err := reader.NewReader(ctx, opts.ReaderURI)

	if err != nil {
		return fmt.Errorf("Failed to create reader, %w", err)
	}

	wr, err := writer.NewWriter(ctx, opts.WriterURI)

	if err != nil {
		return fmt.Errorf("Failed to create writer, %w", err)
	}

	fetcher_opts, err := fetch.DefaultOptions()

	if err != nil {
		return fmt.Errorf("Failed to create fetch options, %w", err)
	}

	fetcher_opts.Retries = opts.Retries
	fetcher_opts.MaxClients = opts.MaxClients

	fetcher, err := fetch.NewFetcher(ctx, r, wr, fetcher_opts)

	if err != nil {
		return fmt.Errorf("Failed to create fetcher, %w", err)
	}

	slog.Debug("Fetch items", "count", len(opts.IDs))

	fetched_ids, err := fetcher.FetchIDs(ctx, opts.IDs, opts.BelongsTo...)

	if err != nil {
		return fmt.Errorf("Failed to fetch IDs, %w", err)
	}

	for _, id := range fetched_ids {
		fmt.Println(id)
	}

	return nil
}
