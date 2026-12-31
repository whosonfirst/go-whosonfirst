package clone

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
)

// reader_uri is the value of the -reader-uri flag.
var reader_uri string

// writer_uri is the value of the -writer-uri flag.
var writer_uri string

// exporter_uri is the value of the -exporter-uri flag.
var exporter_uri string

// src_id is the value of the -id flag.
var src_id int64

// supersedes is the value of the -supersedes flag.
var supersedes bool

// superseded is the value of the -superseded flag.
var superseded bool

// str_properties holds the values of the -string-property flags.
var str_properties multi.KeyValueString

// int_properties holds the values of the -int-property flags.
var int_properties multi.KeyValueInt64

// float_properties holds the values of the -float-property flags.
var float_properties multi.KeyValueFloat64

// access_token_uri is the value of the -gh-access-token-uri flag.
var access_token_uri string

// pr_owner is the value of the -gh-pr-owner flag.
var pr_owner string

// gh_fork is the value of the -gh-fork flag.
var gh_fork bool

// DefaultFlagSet returns the flag.FlagSet for the "clone" command.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("clone")

	fs.StringVar(&reader_uri, "reader-uri", "", "A valid whosonfirst/go-reader/v2.Reader URI. If empty, defaults to \"fs://{CWD}/data\".")
	fs.StringVar(&writer_uri, "writer-uri", "", "A valid whosonfirst/go-writer/v3.Writer URI. If empty, defaults to -reader-uri. \"wof-pr://\" opens a pull request.")
	fs.StringVar(&exporter_uri, "exporter-uri", "whosonfirst://", "A valid whosonfirst/go-whosonfirst/v5/export.Exporter URI.")

	fs.Var(&str_properties, "string-property", "One or more {KEY}={VALUE} string properties to assign to the new record.")
	fs.Var(&int_properties, "int-property", "One or more {KEY}={VALUE} int64 properties to assign to the new record.")
	fs.Var(&float_properties, "float-property", "One or more {KEY}={VALUE} float64 properties to assign to the new record.")

	fs.Int64Var(&src_id, "id", 0, "The Who's On First ID of the record to clone.")
	fs.BoolVar(&supersedes, "supersedes", false, "The new record supersedes the cloned record.")
	fs.BoolVar(&superseded, "superseded", false, "The new record is superseded by the cloned record.")

	wof_writer.AddPullRequestFlags(fs, &access_token_uri, &pr_owner, &gh_fork)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Clone and optionally supersede a Who's On First record.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t%s clone [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}
