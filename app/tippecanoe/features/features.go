package features

import (
	"context"
	"flag"
	"fmt"

	"github.com/aaronland/go-json-query"
	"github.com/sfomuseum/go-flags/flagset"
	iterwriter_app "github.com/whosonfirst/go-whosonfirst/v5/app/iterate/writer"
	iterwriter "github.com/whosonfirst/go-whosonfirst/v5/iterate/writer"
	"github.com/whosonfirst/go-whosonfirst/v5/tippecanoe"
	"github.com/whosonfirst/go-writer/v3"
)

// Run writes records using the default flag set, parsed from the command line.
func Run(ctx context.Context) error {
	fs := DefaultFlagSet()
	return RunWithFlagSet(ctx, fs)
}

// RunWithFlagSet parses fs, which must have been returned by DefaultFlagSet, updates its flags from
// WOF-prefixed environment variables and writes the records from each path argument (or, for git:// iterators,
// the repositories defined by the -git-* flags) to the -writer-uri writer.
func RunWithFlagSet(ctx context.Context, fs *flag.FlagSet) error {

	flagset.Parse(fs)

	err := flagset.SetFlagsFromEnvVars(fs, "WOF")

	if err != nil {
		return fmt.Errorf("Failed to assign flags from environment variables, %w", err)
	}

	return run(ctx, fs.Args())
}

// run writes the records from 'paths' using the current flag values.
func run(ctx context.Context, paths []string) error {

	sources, err := source_opts.Sources(paths)

	if err != nil {
		return err
	}

	cb := tippecanoe.IterwriterCallbackFuncBuilder(&tippecanoe.IterwriterCallbackFuncBuilderOptions{
		AsSPR:               as_spr,
		RequirePolygon:      require_polygons,
		IncludeAltGeoms:     source_opts.IncludeAltGeoms,
		AppendSPRProperties: spr_properties,
		Forgiving:           source_opts.Forgiving,
	})

	var query_set *query.QuerySet

	if len(source_opts.Queries) > 0 {

		query_set = &query.QuerySet{
			Queries: source_opts.Queries,
			Mode:    source_opts.QueryMode,
		}
	}

	// Queries are matched against the original record, before any SPR transformation
	cb = iterwriter.FilterCallback(query_set, source_opts.IncludeAltGeoms, cb)
	cb = iterwriter.PathCallback(cb)

	wr, err := writer.NewWriter(ctx, writer_uri)

	if err != nil {
		return fmt.Errorf("Failed to create writer for %s, %w", writer_uri, err)
	}

	opts := &iterwriter_app.RunOptions{
		Writer:        wr,
		IteratorURI:   source_opts.IteratorURI,
		IteratorPaths: sources,
		CallbackFunc:  cb,
		Verbose:       source_opts.Verbose,
	}

	err = iterwriter_app.RunWithOptions(ctx, opts)

	if err != nil {
		// RunWithOptions only closes the writer on success
		wr.Close(ctx)
		return fmt.Errorf("Failed to write records, %w", err)
	}

	return nil
}
