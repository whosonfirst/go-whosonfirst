package findingaid

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/resolver"
)

// defaultResolverURI derives a repository name by reading the record itself from data.whosonfirst.org.
const defaultResolverURI string = "reader://?reader=https%3A%2F%2Fdata.whosonfirst.org&strategy=uri"

// runResolve prints a tab-separated "id, repo" line for each -id flag, stopping at the first ID which can't be resolved.
func runResolve(ctx context.Context, args []string) error {

	var resolver_uri string
	var ids multi.MultiInt64
	var verbose bool

	fs := flagset.NewFlagSet("findingaid resolve")
	fs.StringVar(&resolver_uri, "resolver-uri", defaultResolverURI, "A registered whosonfirst/go-whosonfirst/v5/findingaid/resolver.Resolver URI.")
	fs.Var(&ids, "id", "One or more IDs to resolve")
	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Resolves Who's On First IDs through a finding aid.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s findingaid resolve [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	setVerbose(verbose)

	r, err := resolver.NewResolver(ctx, resolver_uri)

	if err != nil {
		return fmt.Errorf("Failed to create new resolver, %w", err)
	}

	for _, id := range ids {

		slog.Debug("Get repo", "id", id)
		repo, err := r.GetRepo(ctx, id)

		if err != nil {
			return fmt.Errorf("Failed to derive repo for %d, %w", id, err)
		}

		fmt.Printf("%d\t%s\n", id, repo)
	}

	return nil
}
