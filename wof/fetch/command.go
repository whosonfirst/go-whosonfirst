package fetch

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/mitchellh/go-wordwrap"
	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/fetch"
	_ "github.com/whosonfirst/go-whosonfirst/v5/findingaid/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	"github.com/whosonfirst/go-writer/v3"
)

// default_reader_uri is the default value of the -reader-uri flag.
const default_reader_uri = "findingaid://https/data.whosonfirst.org/findingaid?template=https://raw.githubusercontent.com/whosonfirst-data/{repo}/master/data/"

// FetchCommand is the wof.Command that retrieves Who's On First records.
type FetchCommand struct{}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "fetch", NewFetchCommand)
}

// NewFetchCommand returns a new FetchCommand; 'cmd' is ignored.
func NewFetchCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &FetchCommand{}
	return c, nil
}

// Run fetches the records identified by the IDs or URIs in 'args' (and, if requested, their ancestors),
// writes them to the -writer-uri writer and prints the ID of each fetched record to STDOUT. Flags may also
// be set with OFFLINE-prefixed environment variables, which take precedence.
func (c *FetchCommand) Run(ctx context.Context, args []string) error {

	var belongs_to multi.MultiString

	fs := flagset.NewFlagSet("fetch")

	reader_uri := fs.String("reader-uri", default_reader_uri, "A valid whosonfirst/go-reader URI.")
	writer_uri := fs.String("writer-uri", "stdout://", "A valid whosonfirst/go-writer URI.")
	retries := fs.Int("retries", 3, "The maximum number of attempts to try fetching a record.")
	max_clients := fs.Int("max-clients", 10, "The maximum number of concurrent requests for multiple Who's On First records.")
	verbose := fs.Bool("verbose", false, "Enable verbose (debug) logging.")

	fs.Var(&belongs_to, "belongs-to", "One or more placetypes that a given ID may belong to to also fetch. You may also pass 'all' as a short-hand to fetch the entire hierarchy for a place.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Fetch one or more Who's on First records and, optionally, their ancestors.\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n  %s fetch [options] [path1 path2 ... pathN]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		fs.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nNotes:\n\n")
		fmt.Fprint(os.Stderr, wordwrap.WrapString("pathN may be any valid Who's On First ID or URI that can be parsed by the go-whosonfirst-uri package.\n\n", 80))
	}

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	err = flagset.SetFlagsFromEnvVars(fs, "OFFLINE")

	if err != nil {
		return fmt.Errorf("Failed to set flags from environment variables, %w", err)
	}

	if *verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	ids := make([]int64, 0)

	for _, raw := range fs.Args() {

		id, _, err := uri.ParseURI(raw)

		if err != nil {
			return fmt.Errorf("Unable to parse URI '%s', %w", raw, err)
		}

		ids = append(ids, id)
	}

	r, err := reader.NewReader(ctx, *reader_uri)

	if err != nil {
		return fmt.Errorf("Failed to create reader, %w", err)
	}

	wr, err := writer.NewWriter(ctx, *writer_uri)

	if err != nil {
		return fmt.Errorf("Failed to create writer, %w", err)
	}

	fetcher_opts, err := fetch.DefaultOptions()

	if err != nil {
		return fmt.Errorf("Failed to create fetch options, %w", err)
	}

	fetcher_opts.Retries = *retries
	fetcher_opts.MaxClients = *max_clients

	fetcher, err := fetch.NewFetcher(ctx, r, wr, fetcher_opts)

	if err != nil {
		return fmt.Errorf("Failed to create fetcher, %w", err)
	}

	slog.Debug("Fetch items", "count", len(ids))

	fetched_ids, err := fetcher.FetchIDs(ctx, ids, belongs_to...)

	if err != nil {
		return fmt.Errorf("Failed to fetch IDs, %w", err)
	}

	for _, id := range fetched_ids {
		fmt.Println(id)
	}

	return nil
}
