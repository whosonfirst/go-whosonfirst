package rebuild

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
)

// iterator_uri is the value of the -iterator-uri flag.
var iterator_uri string

// exporter_uri is the value of the -exporter-uri flag.
var exporter_uri string

// writer_uri is the value of the -writer-uri flag.
var writer_uri string

// parent_reader_uri is the value of the -parent-reader-uri flag.
var parent_reader_uri string

// verbose is the value of the -verbose flag.
var verbose bool

// parent_ids holds the values of the -parent-id flags.
var parent_ids multi.MultiInt64

// reader_uri is the value of the -reader-uri flag.
var reader_uri string

// access_token_uri is the value of the -gh-access-token-uri flag.
var access_token_uri string

// pr_owner is the value of the -gh-pr-owner flag.
var pr_owner string

// gh_fork is the value of the -gh-fork flag.
var gh_fork bool

// assign_parent is the value of the -assign-parent flag.
var assign_parent bool

// DefaultFlagSet returns the flag.FlagSet for the "rebuild-hierarchy" command.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("remove")

	fs.StringVar(&iterator_uri, "iterator-uri", "repo://", "A valid whosonfirst/go-whosonfirst-iterate/v3.Iterator URI.")
	fs.StringVar(&exporter_uri, "exporter-uri", "whosonfirst://", "A valid whosonfirst/go-whosonfirst-export/v3.Exporter URI.")
	fs.StringVar(&writer_uri, "writer-uri", "null://", "A valid whosonfirst/go-writer/v3.Writer URI. \"wof-pr://\" opens a pull request.")
	fs.StringVar(&reader_uri, "reader-uri", "", "An optional whosonfirst/go-reader URI. If set, records are named by ID or URI and read with this instead of -iterator-uri. \"wof-findingaid://\" reads from whosonfirst-data.")
	fs.BoolVar(&assign_parent, "assign-parent", false, "Also set wof:parent_id, and wof:country if the parent has one, from the single -parent-id flag.")
	wof_writer.AddPullRequestFlags(fs, &access_token_uri, &pr_owner, &gh_fork)
	fs.StringVar(&parent_reader_uri, "parent-reader-uri", "https://data.whosonfirst.org", "A valid whosonfirst/go-reader/v2.Reader URI.")
	fs.Var(&parent_ids, "parent-id", "One or more explicit parent IDs to use for deriving hierarchies. The default is to use each record's wof:parent_id value.")
	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Rebuild the wof:hierarchy property one or more Who's On First records.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t%s [options] path(N) path(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}
