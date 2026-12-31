package property

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
)

// rename_iterator_uri is the value of the -iterator-uri flag.
var rename_iterator_uri string

// rename_reader_uri is the value of the -reader-uri flag.
var rename_reader_uri string

// rename_exporter_uri is the value of the -exporter-uri flag.
var rename_exporter_uri string

// rename_writer_uri is the value of the -writer-uri flag.
var rename_writer_uri string

// rename_old_property is the value of the -old-property flag.
var rename_old_property string

// rename_new_property is the value of the -new-property flag.
var rename_new_property string

// rename_access_token_uri is the value of the -gh-access-token-uri flag.
var rename_access_token_uri string

// rename_pr_owner is the value of the -gh-pr-owner flag.
var rename_pr_owner string

// rename_gh_fork is the value of the -gh-fork flag.
var rename_gh_fork bool

// newRenameFlagSet returns the flag.FlagSet for the "property rename" command.
func newRenameFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("property rename")

	fs.StringVar(&rename_iterator_uri, "iterator-uri", "repo://", "A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI.")
	fs.StringVar(&rename_reader_uri, "reader-uri", "", "An optional whosonfirst/go-reader/v2.Reader URI. If set, records are named by ID or URI and read with this instead of -iterator-uri.")
	fs.StringVar(&rename_exporter_uri, "exporter-uri", "whosonfirst://", "A valid whosonfirst/go-whosonfirst/v5/export.Exporter URI.")
	fs.StringVar(&rename_writer_uri, "writer-uri", "null://", "A valid whosonfirst/go-writer/v3.Writer URI. \"wof-pr://\" opens a pull request.")
	fs.StringVar(&rename_old_property, "old-property", "", "The fully qualified gjson path of the property to rename.")
	fs.StringVar(&rename_new_property, "new-property", "", "The fully qualified gjson path of the new property name.")

	wof_writer.AddPullRequestFlags(fs, &rename_access_token_uri, &rename_pr_owner, &rename_gh_fork)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Rename a property in one or more Who's On First records.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t%s property rename [options] path(N) path(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}
