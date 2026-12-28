package supersede

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
)

// superseding_reader_uri is the value of the -superseding-reader-uri flag.
var superseding_reader_uri string

// superseding_writer_uri is the value of the -superseding-writer-uri flag.
var superseding_writer_uri string

// parent_reader_uri is the value of the -parent-reader-uri flag.
var parent_reader_uri string

// superseding_id is the value of the -superseding-id flag.
var superseding_id int64

// parent_id is the value of the -parent-id flag.
var parent_id int64

// is_deprecated is the value of the -deprecated flag.
var is_deprecated bool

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

// DefaultFlagSet returns the flag.FlagSet for the "supersede" command.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("supersede")
	fs.Int64Var(&parent_id, "parent-id", -1, "The parent ID to assign to the new record.")
	fs.Int64Var(&superseding_id, "superseding-id", -1, "The ID to supersede each record with. If `-1` then each record will be cloned and the new ID of the clone will be used as the superseding_id.")

	fs.StringVar(&superseding_reader_uri, "superseding-reader-uri", "", "A valid whosonfirst/go-reader URI used to load records that are doing the superseding. Defaults to -reader-uri. Required if -superseding-id is not `-1`.")
	fs.StringVar(&superseding_writer_uri, "superseding-writer-uri", "", "A valid whosonfirst/go-writer URI used to write new or updated records that are doing the superseding. Defaults to -writer-uri. Required.")
	fs.StringVar(&parent_reader_uri, "parent-reader-uri", "", "A valid whosonfirst/go-reader URI used to load parent records if -superseding-id is `-1`. Defaults to -reader-uri. Required if -parent-id is not `-1`.")

	fs.StringVar(&reader_uri, "reader-uri", "", "An optional whosonfirst/go-reader URI used to read the records being superseded, which are then named by ID or URI rather than local path. \"wof-findingaid://\" reads from whosonfirst-data. Requires -writer-uri.")
	fs.StringVar(&writer_uri, "writer-uri", "", "An optional whosonfirst/go-writer URI used to write the records being superseded. \"wof-pr://\" opens a pull request. The default is to update local files in place.")
	wof_writer.AddPullRequestFlags(fs, &access_token_uri, &pr_owner, &gh_fork)

	fs.BoolVar(&is_deprecated, "deprecated", false, "Each record being superseded should also be marked as deprecated.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Supersede one or more Who's On First record and update the records superseding them.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options] path(N) path(N)\n", os.Args[0])
		fs.PrintDefaults()
	}

	return fs
}
