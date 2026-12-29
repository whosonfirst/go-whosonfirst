package cessate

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

// date is the value of the -date flag.
var date string

// ids holds the values of the -id flags.
var ids multi.MultiInt64

// superseded_by holds the values of the -superseded-by flags.
var superseded_by multi.MultiInt64

// supersede_with_copy is the value of the -supersede-with-copy flag.
var supersede_with_copy bool

// access_token_uri is the value of the -gh-access-token-uri flag.
var access_token_uri string

// pr_owner is the value of the -gh-pr-owner flag.
var pr_owner string

// gh_fork is the value of the -gh-fork flag.
var gh_fork bool

// DefaultFlagSet returns the flag.FlagSet for the "cessate" command.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("cessate")

	fs.StringVar(&reader_uri, "reader-uri", "", "A valid whosonfirst/go-reader/v2.Reader URI. If empty, defaults to \"fs://{CWD}/data\".")
	fs.StringVar(&writer_uri, "writer-uri", "", "A valid whosonfirst/go-writer/v3.Writer URI. If empty, defaults to -reader-uri. \"wof-pr://\" opens a pull request.")
	fs.StringVar(&exporter_uri, "exporter-uri", "whosonfirst://", "A valid whosonfirst/go-whosonfirst/v5/export.Exporter URI.")
	fs.StringVar(&date, "date", "", "A valid EDTF cessation date. If empty, the current date is used.")
	fs.Var(&ids, "id", "One or more Who's On First IDs to cessate.")
	fs.Var(&superseded_by, "superseded-by", "Zero or more Who's On First IDs that supersede the cessated records.")
	fs.BoolVar(&supersede_with_copy, "supersede-with-copy", false, "Supersede each cessated record with a new copy of itself.")

	wof_writer.AddPullRequestFlags(fs, &access_token_uri, &pr_owner, &gh_fork)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "\"Cessate\" one or more Who's On First records.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t%s cessate [options] [id(N) id(N)]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}
