package resolve

import (
	"context"
	"flag"
	"fmt"
	"log/slog"

	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/resolver"
)

// Run resolves IDs to repositories using the default flag set, parsed from the command line.
func Run(ctx context.Context) error {
	fs := DefaultFlagSet()
	return RunWithFlagSet(ctx, fs)
}

// RunWithFlagSet derives a RunOptions from fs and calls RunWithOptions.
func RunWithFlagSet(ctx context.Context, fs *flag.FlagSet) error {

	opts, err := RunOptionsFromFlagSet(fs)

	if err != nil {
		return fmt.Errorf("Failed to derive run options, %w", err)
	}

	return RunWithOptions(ctx, opts)
}

// RunWithOptions creates a resolver from opts.ResolverURI and prints a tab-separated "id, repo" line to STDOUT
// for each ID in opts.Ids. It returns an error on the first ID that can't be resolved.
func RunWithOptions(ctx context.Context, opts *RunOptions) error {

	if opts.Verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	r, err := resolver.NewResolver(ctx, opts.ResolverURI)

	if err != nil {
		return fmt.Errorf("Failed to create new resolver, %w", err)
	}

	for _, id := range opts.Ids {

		slog.Debug("Get repo", "id", id)
		repo, err := r.GetRepo(ctx, id)

		if err != nil {
			return fmt.Errorf("Failed to derive repo for %d, %w", id, err)
		}

		fmt.Printf("%d\t%s\n", id, repo)
	}

	return nil
}
