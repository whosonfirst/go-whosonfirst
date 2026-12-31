package parent

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/aaronland/go-json-query"
	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
)

// propagate_parent_reader_uri is the value of the -parent-reader flag.
var propagate_parent_reader_uri string

// propagate_parent_id is the value of the -parent-id flag.
var propagate_parent_id int64

// propagate_iterator_uri is the value of the -iterator-uri flag.
var propagate_iterator_uri string

// propagate_reader_uri is the value of the -reader-uri flag.
var propagate_reader_uri string

// propagate_writer_uris holds the values of the -writer-uri flags.
var propagate_writer_uris multi.MultiString

// propagate_exporter_uri is the value of the -exporter-uri flag.
var propagate_exporter_uri string

// propagate_copy_geometry is the value of the -geometry flag.
var propagate_copy_geometry bool

// propagate_copy_controlled is the value of the -controlled flag.
var propagate_copy_controlled bool

// propagate_descendants is the value of the -descendants flag.
var propagate_descendants bool

// propagate_copy_descendant_geometry is the value of the -descendant-geometry flag.
var propagate_copy_descendant_geometry bool

// propagate_copy_descendant_controlled is the value of the -descendant-controlled flag.
var propagate_copy_descendant_controlled bool

// propagate_verbose is the value of the -verbose flag.
var propagate_verbose bool

// propagate_access_token_uri is the value of the -gh-access-token-uri flag.
var propagate_access_token_uri string

// propagate_pr_owner is the value of the -gh-pr-owner flag.
var propagate_pr_owner string

// propagate_gh_fork is the value of the -gh-fork flag.
var propagate_gh_fork bool

// propagate_queries holds the values of the -query flags.
var propagate_queries query.QueryFlags

// propagate_query_mode is the value of the -query-mode flag.
var propagate_query_mode string

// propagate_descendant_queries holds the values of the -descendant-query flags.
var propagate_descendant_queries query.QueryFlags

// propagate_descendant_query_mode is the value of the -descendant-query-mode flag.
var propagate_descendant_query_mode string

// newPropagateFlagSet returns the flag.FlagSet for the "parent propagate" command.
func newPropagateFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("parent propagate")

	fs.StringVar(&propagate_parent_reader_uri, "parent-reader", "https://data.whosonfirst.org", "A valid whosonfirst/go-reader/v2.Reader URI used to load the parent record.")
	fs.Int64Var(&propagate_parent_id, "parent-id", 0, "The Who's On First ID of the parent record to propagate from.")
	fs.StringVar(&propagate_iterator_uri, "iterator-uri", "repo://", "A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI.")
	fs.StringVar(&propagate_reader_uri, "reader-uri", "", "An optional whosonfirst/go-reader/v2.Reader URI. If set, records are named by ID or URI and read with this instead of -iterator-uri.")
	fs.Var(&propagate_writer_uris, "writer-uri", "One or more whosonfirst/go-writer/v3.Writer URIs (defaults to \"null://\"). Supports a single URI, a \"{repo}\" template (for example \"repo:///path/to/{repo}\"), or repeatable \"{repo}={URI}\" pairs. Multi-repo routing assumes local-only writers for now.")
	fs.StringVar(&propagate_exporter_uri, "exporter-uri", "whosonfirst://", "A valid whosonfirst/go-whosonfirst/v5/export.Exporter URI.")
	fs.BoolVar(&propagate_copy_geometry, "geometry", false, "Propagate the parent record's geometry to the direct target records (not to deeper descendants).")
	fs.BoolVar(&propagate_copy_controlled, "controlled", false, "Propagate the parent record's wof:controlled property to the direct target records (not to deeper descendants).")
	fs.BoolVar(&propagate_descendants, "descendants", true, "Continue propagating hierarchy and country updates down to descendant records.")
	fs.BoolVar(&propagate_copy_descendant_geometry, "descendant-geometry", false, "Also propagate the parent record's geometry to descendant records (warning: overwrites each descendant's own shape).")
	fs.BoolVar(&propagate_copy_descendant_controlled, "descendant-controlled", false, "Also propagate the parent record's wof:controlled property to descendant records.")
	fs.BoolVar(&propagate_verbose, "verbose", false, "Enable verbose (debug) logging.")

	valid_modes := strings.Join([]string{query.QUERYSET_MODE_ALL, query.QUERYSET_MODE_ANY}, ", ")
	desc_modes := fmt.Sprintf("Specify how query filtering should be evaluated. Valid modes are: %s", valid_modes)
	desc_descendant_modes := fmt.Sprintf("Specify how descendant query filtering should be evaluated. Valid modes are: %s", valid_modes)

	fs.Var(&propagate_queries, "query", "One or more {PATH}={REGEXP} parameters for filtering direct target records (does not filter descendants).")
	fs.StringVar(&propagate_query_mode, "query-mode", query.QUERYSET_MODE_ALL, desc_modes)

	fs.Var(&propagate_descendant_queries, "descendant-query", "One or more {PATH}={REGEXP} parameters for filtering descendant records (warning: skipping an intermediate descendant also stops propagation to its children).")
	fs.StringVar(&propagate_descendant_query_mode, "descendant-query-mode", query.QUERYSET_MODE_ALL, desc_descendant_modes)

	wof_writer.AddPullRequestFlags(fs, &propagate_access_token_uri, &propagate_pr_owner, &propagate_gh_fork)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Propagate parent ID, hierarchy, country and optionally geometry and wof:controlled to one or more Who's On First records and their descendants.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t%s parent propagate [options] iterator-source(N) iterator-source(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}
