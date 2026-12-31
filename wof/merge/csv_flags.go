package merge

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
)

var csv_reader_uri string
var csv_writer_uri string
var csv_exporter_uri string
var csv_lookup_key string
var csv_str_fields multi.MultiString
var csv_int_fields multi.MultiString
var csv_int64_fields multi.MultiString
var csv_access_token_uri string
var csv_pr_owner string
var csv_gh_fork bool

// newCSVFlagSet returns the flag.FlagSet for the "merge csv" command.
func newCSVFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("merge csv")

	fs.StringVar(&csv_reader_uri, "reader-uri", "", "A valid whosonfirst/go-reader/v2.Reader URI.")
	fs.StringVar(&csv_writer_uri, "writer-uri", "", "A valid whosonfirst/go-writer/v3.Writer URI. If empty, defaults to -reader-uri. \"wof-pr://\" opens a pull request.")
	fs.StringVar(&csv_exporter_uri, "exporter-uri", "whosonfirst://", "A valid whosonfirst/go-whosonfirst/v5/export.Exporter URI.")
	fs.StringVar(&csv_lookup_key, "lookup-key", "wof:id", "The CSV column holding the Who's On First ID of the record to update.")
	fs.Var(&csv_str_fields, "string-field", "Zero or more CSV columns to assign as string properties.")
	fs.Var(&csv_int_fields, "int-field", "Zero or more CSV columns to assign as int properties.")
	fs.Var(&csv_int64_fields, "int64-field", "Zero or more CSV columns to assign as int64 properties.")

	wof_writer.AddPullRequestFlags(fs, &csv_access_token_uri, &csv_pr_owner, &csv_gh_fork)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Update one or more Who's On First records with matching rows from one or more CSV files.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t%s merge csv [options] path(N) path(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}
