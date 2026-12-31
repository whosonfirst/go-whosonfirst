package repo

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
)

// fix_types_iterator_uri is the value of the -iterator-uri flag.
var fix_types_iterator_uri string

// fix_types_exporter_uri is the value of the -exporter-uri flag.
var fix_types_exporter_uri string

// fix_types_writer_uri is the value of the -writer-uri flag.
var fix_types_writer_uri string

// fix_types_int_paths holds the values of the -int-path flags.
var fix_types_int_paths multi.MultiString

// fix_types_float_paths holds the values of the -float-path flags.
var fix_types_float_paths multi.MultiString

// fix_types_fix_ids is the value of the -fix-ids flag.
var fix_types_fix_ids bool

// fix_types_export is the value of the -export flag.
var fix_types_export bool

// fix_types_strict is the value of the -strict flag.
var fix_types_strict bool

// fix_types_verbose is the value of the -verbose flag.
var fix_types_verbose bool

// fix_types_access_token_uri is the value of the -gh-access-token-uri flag.
var fix_types_access_token_uri string

// fix_types_pr_owner is the value of the -gh-pr-owner flag.
var fix_types_pr_owner string

// fix_types_gh_fork is the value of the -gh-fork flag.
var fix_types_gh_fork bool

// newFixTypesFlagSet returns the flag.FlagSet for the "repo fix-types" command.
func newFixTypesFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("repo fix-types")

	fs.StringVar(&fix_types_iterator_uri, "iterator-uri", "repo://?_exclude_alt=true", "A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI.")
	fs.StringVar(&fix_types_exporter_uri, "exporter-uri", "whosonfirst://", "A valid whosonfirst/go-whosonfirst/v5/export.Exporter URI (only used when -export is true).")
	fs.StringVar(&fix_types_writer_uri, "writer-uri", "null://", "A valid whosonfirst/go-writer/v3.Writer URI. Defaults to \"null://\" for dry-run scanning. Supports a \"{source}\" template (for example \"repo://{source}\") to write back to each source repo. \"wof-pr://\" opens a pull request.")
	fs.Var(&fix_types_int_paths, "int-path", "One or more gjson paths whose string values should be coerced to int64. Defaults to id, properties.wof:id, properties.wof:parent_id.")
	fs.Var(&fix_types_float_paths, "float-path", "Zero or more gjson paths whose string values should be coerced to float64.")
	fs.BoolVar(&fix_types_fix_ids, "fix-ids", false, "Auto-assign -int-path id, -int-path properties.wof:id and -int-path properties.wof:parent_id.")
	fs.BoolVar(&fix_types_export, "export", false, "Run the exporter on modified records before writing.")
	fs.BoolVar(&fix_types_strict, "strict", false, "Stop and return an error if a matching string value cannot be parsed.")
	fs.BoolVar(&fix_types_verbose, "verbose", false, "Enable verbose (debug) logging.")

	wof_writer.AddPullRequestFlags(fs, &fix_types_access_token_uri, &fix_types_pr_owner, &fix_types_gh_fork)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Scan and optionally fix JSON type encoding issues in Who's On First records.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t%s repo fix-types [options] iterator-source(N) iterator-source(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}
