package export

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
)

// stdout is the value of the -stdout flag.
var stdout bool

// DefaultFlagSet returns the flag.FlagSet for the "export" command.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("export")
	fs.BoolVar(&stdout, "stdout", false, "Boolean flag signaling that updated records should be written to STDOUT. If false input files will be overwritten.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "\"Export-ify\" one or more Who's On First records.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s path(N) path(N)\n", os.Args[0])
		fs.PrintDefaults()
	}

	return fs
}
