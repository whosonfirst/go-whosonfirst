package iterwriter

import (
	"flag"
	"fmt"
	"os"
	"strings"

	_ "github.com/whosonfirst/go-whosonfirst/v5/parquet"
	_ "github.com/whosonfirst/go-writer-featurecollection/v3"
	_ "github.com/whosonfirst/go-writer-jsonl/v3"

	"github.com/aaronland/go-json-query"
	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-writer/v3"
)

// iterator_uri is the value of the -iterator-uri flag.
var iterator_uri string

// writer_uri is the value of the -writer-uri flag.
var writer_uri string

// git_org is the value of the -git-org flag.
var git_org string

// git_repos holds the values of the -git-repo flags.
var git_repos multi.MultiString

// git_prefixes holds the values of the -git-prefix flags.
var git_prefixes multi.MultiString

// git_exclude holds the values of the -git-exclude flags.
var git_exclude multi.MultiString

// queries holds the values of the -query flags.
var queries query.QueryFlags

// query_mode is the value of the -query-mode flag.
var query_mode string

// include_alt_geoms is the value of the -include-alt-geoms flag.
var include_alt_geoms bool

// forgiving is the value of the -forgiving flag.
var forgiving bool

// verbose is the value of the -verbose flag.
var verbose bool

// DefaultFlagSet returns the flag.FlagSet for the "iter-writer" command. Calling it resets the values of
// any previously parsed flags.
func DefaultFlagSet() *flag.FlagSet {

	iter_schemes := strings.Join(iterate.IteratorSchemes(), ", ")
	writer_schemes := strings.Join(writer.Schemes(), ", ")

	// Repeatable flags append to their values so they need to be reset explicitly
	git_repos = nil
	git_prefixes = nil
	git_exclude = nil
	queries = nil

	fs := flagset.NewFlagSet("iter-writer")

	fs.StringVar(&iterator_uri, "iterator-uri", "repo://", "A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI. Available options are: "+iter_schemes)
	fs.StringVar(&writer_uri, "writer-uri", "", "A valid whosonfirst/go-writer/v3.Writer URI (required). Any \"{repo}\" string is replaced by the name of each source, creating one writer per source. Available options are: "+writer_schemes)

	fs.StringVar(&git_org, "git-org", "whosonfirst-data", "If -iterator-uri is git:// and there are no path arguments, the GitHub organization whose repositories will be cloned.")
	fs.Var(&git_repos, "git-repo", "Zero or more repositories in -git-org to clone. If empty then repositories are selected using the -git-prefix and -git-exclude flags.")
	fs.Var(&git_prefixes, "git-prefix", "Zero or more repository name prefixes to include. Default is whosonfirst-data-admin.")
	fs.Var(&git_exclude, "git-exclude", "Zero or more repository name prefixes to exclude. Default is whosonfirst-data-admin-alt.")

	valid_modes := strings.Join([]string{query.QUERYSET_MODE_ALL, query.QUERYSET_MODE_ANY}, ", ")
	desc_modes := fmt.Sprintf("Specify how query filtering should be evaluated. Valid modes are: %s", valid_modes)

	fs.Var(&queries, "query", "One or more {PATH}={REGEXP} parameters for filtering records.")
	fs.StringVar(&query_mode, "query-mode", query.QUERYSET_MODE_ALL, desc_modes)

	fs.BoolVar(&include_alt_geoms, "include-alt-geoms", true, "Write alternate geometry records.")
	fs.BoolVar(&forgiving, "forgiving", false, "Do not stop processing when records can not be written.")
	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Copy Who's On First records from an iterator to a writer.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s iter-writer [options] path(N) path(N)\n", os.Args[0])
		fs.PrintDefaults()
	}

	return fs
}
