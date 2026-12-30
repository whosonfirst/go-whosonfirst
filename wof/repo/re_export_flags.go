package repo

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
)

// re_export_iterator_uri is the value of the -iterator-uri flag.
var re_export_iterator_uri string

// re_export_exporter_uri is the value of the -exporter-uri flag.
var re_export_exporter_uri string

// re_export_writer_uri is the value of the -writer-uri flag.
var re_export_writer_uri string

// re_export_skip_alt is the value of the -skip-alt flag.
var re_export_skip_alt bool

// re_export_only_if_changed is the value of the -only-if-changed flag.
var re_export_only_if_changed bool

// re_export_verbose is the value of the -verbose flag.
var re_export_verbose bool

// re_export_access_token_uri is the value of the -gh-access-token-uri flag.
var re_export_access_token_uri string

// re_export_pr_owner is the value of the -gh-pr-owner flag.
var re_export_pr_owner string

// re_export_gh_fork is the value of the -gh-fork flag.
var re_export_gh_fork bool

// newReExportFlagSet returns the flag.FlagSet for the "repo re-export" command.
func newReExportFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("repo re-export")

	fs.StringVar(&re_export_iterator_uri, "iterator-uri", "repo://", "A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI.")
	fs.StringVar(&re_export_exporter_uri, "exporter-uri", "whosonfirst://", "A valid whosonfirst/go-whosonfirst/v5/export.Exporter URI.")
	fs.StringVar(&re_export_writer_uri, "writer-uri", "null://", "A valid whosonfirst/go-writer/v3.Writer URI. \"wof-pr://\" opens a pull request.")
	fs.BoolVar(&re_export_skip_alt, "skip-alt", true, "Skip alternate geometry records.")
	fs.BoolVar(&re_export_only_if_changed, "only-if-changed", true, "Only write records whose contents change after export.")
	fs.BoolVar(&re_export_verbose, "verbose", false, "Enable verbose (debug) logging.")

	wof_writer.AddPullRequestFlags(fs, &re_export_access_token_uri, &re_export_pr_owner, &re_export_gh_fork)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Re-export every Who's On First record yielded by an iterator.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t%s repo re-export [options] iterator-source(N) iterator-source(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}
