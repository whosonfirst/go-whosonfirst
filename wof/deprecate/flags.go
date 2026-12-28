package supersede

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
)

// superseded_by_id is the value of the -superseded-by-id flag; -1 means none.
var superseded_by_id int64

// superseded_by_reader_uri is the value of the -superseded-by-reader-uri flag.
var superseded_by_reader_uri string

// superseded_by_writer_uri is the value of the -superseded-by-writer-uri flag.
var superseded_by_writer_uri string

// reader_uri is the value of the -reader-uri flag.
var reader_uri string

// writer_uri is the value of the -writer-uri flag.
var writer_uri string

// access_token_uri is the value of the -gh-access-token-uri flag.
var access_token_uri string

// pr_owner is the value of the -gh-pr-owner flag.
var pr_owner string

// gh_fork is the value of the -gh-fork flag.
var gh_fork bool

// DefaultFlagSet returns the flag.FlagSet for the "deprecate" command.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("deprecated")

	fs.Int64Var(&superseded_by_id, "superseded-by-id", -1, "The ID to supersede each record with. If `-1` then this flag will be ignored.")

	fs.StringVar(&superseded_by_reader_uri, "superseded-by-reader-uri", "", "A valid whosonfirst/go-reader URI used to load records that are doing the superseding. Defaults to -reader-uri. Required if -superseded-by-id is not `-1`.")
	fs.StringVar(&superseded_by_writer_uri, "superseded-by-writer-uri", "", "A valid whosonfirst/go-writer URI used to update records that are doing the superseding. Defaults to -writer-uri. Required if -superseded-by-id is not `-1`.")

	fs.StringVar(&reader_uri, "reader-uri", "", "An optional whosonfirst/go-reader URI used to read the records being deprecated, which are then named by ID or URI rather than local path. \"wof-findingaid://\" reads from whosonfirst-data. Requires -writer-uri.")
	fs.StringVar(&writer_uri, "writer-uri", "", "An optional whosonfirst/go-writer URI used to write the records being deprecated. \"wof-pr://\" opens a pull request. The default is to update local files in place.")
	wof_writer.AddPullRequestFlags(fs, &access_token_uri, &pr_owner, &gh_fork)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Deprecate one or more Who's On First records.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options] path(N) path(N)\n", os.Args[0])
		fs.PrintDefaults()
	}

	return fs
}
