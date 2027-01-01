package repo

import (
	"flag"
	"fmt"
	"os"

	"github.com/aaronland/go-json-query"
	"github.com/sfomuseum/go-flags/flagset"
)

// migrate_iterator_uri is the value of the -iterator-uri flag.
var migrate_iterator_uri string

// migrate_exporter_uri is the value of the -exporter-uri flag.
var migrate_exporter_uri string

// migrate_dry_run is the value of the -dry-run flag.
var migrate_dry_run bool

// migrate_verbose is the value of the -verbose flag.
var migrate_verbose bool

// migrate_queries holds the values of the -query flags.
var migrate_queries query.QueryFlags

// migrate_query_mode is the value of the -query-mode flag.
var migrate_query_mode string

// migrate_deprecated is the value of the -deprecated flag.
var migrate_deprecated bool

// A local Who's On First data repository where records will be migrated to.
var target_repo string

// newMigrateFlagSet returns the flag.FlagSet for the "repo migrate" command.
func newMigrateFlagSet() *flag.FlagSet {

	migrate_queries = make(query.QueryFlags, 0)

	fs := flagset.NewFlagSet("repo migrate")

	fs.StringVar(&migrate_iterator_uri, "iterator-uri", "repo://", "A valid repo:// iterate.Iterator URI.")
	fs.StringVar(&target_repo, "target", "", "A local Who's On First data repository where records will be migrated to.")
	fs.StringVar(&migrate_exporter_uri, "exporter-uri", "whosonfirst://", "A valid whosonfirst/go-whosonfirst/v5/export.Exporter URI.")
	fs.BoolVar(&migrate_deprecated, "deprecated", false, "Only migrate records with a properties.edtf:deprecated property.")
	fs.BoolVar(&migrate_dry_run, "dry-run", true, "Preview records that would be migrated without writing to target or removing from source.")
	fs.BoolVar(&migrate_verbose, "verbose", false, "Enable verbose (debug) logging.")

	fs.Var(&migrate_queries, "query", "One or more {PATH}={REGEXP} parameters for filtering records to migrate.")
	fs.StringVar(&migrate_query_mode, "query-mode", query.QUERYSET_MODE_ALL, "Specify how query filters should be evaluated. Valid modes are: ALL, ANY.")

	fs.Usage = func() {

		out := os.Stderr
		fmt.Fprintf(out, "Migrate records from one or more source repo:// repositories to a target repo:// repository.\n")
		fmt.Fprintf(out, "Usage:\n\t%s repo migrate [options] source-repo(n) source-repo(n)\n", os.Args[0])
		fmt.Fprintf(out, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}
