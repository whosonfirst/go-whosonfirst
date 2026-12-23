package resolve

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
)

// resolver_uri is the value of the -resolver-uri flag.
var resolver_uri string

// ids holds the values of the -id flag.
var ids multi.MultiInt64

// verbose is the value of the -verbose flag.
var verbose bool

// DefaultFlagSet returns a new flag set defining the flags used by the resolve application.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("resolve")

	fs.StringVar(&resolver_uri, "resolver-uri", "", "A registered whosonfirst/go-whosonfirst/v5/findingaid/resolver.Resolver URI.")
	fs.Var(&ids, "id", "One or more IDs to resolve")
	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Resolves Who's On First IDs through a finding aid.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	return fs
}
