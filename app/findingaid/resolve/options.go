package resolve

import (
	"flag"

	"github.com/sfomuseum/go-flags/flagset"
)

// RunOptions defines options for the finding aid resolve application.
type RunOptions struct {
	// ResolverURI is the findingaid/resolver.Resolver URI.
	ResolverURI string
	// Ids are the Who's On First IDs to resolve.
	Ids []int64
	// Verbose enables debug logging.
	Verbose bool
}

// RunOptionsFromFlagSet parses fs and returns a RunOptions derived from its values.
func RunOptionsFromFlagSet(fs *flag.FlagSet) (*RunOptions, error) {

	flagset.Parse(fs)

	opts := &RunOptions{
		ResolverURI: resolver_uri,
		Ids:         ids,
		Verbose:     verbose,
	}

	return opts, nil
}
