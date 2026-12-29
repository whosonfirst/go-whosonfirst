package merge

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

var fc_reader_uri string
var fc_writer_uri string
var fc_exporter_uri string
var fc_lookup_key string
var fc_lookup_iterator_uri string
var fc_lookup_sources multi.MultiString
var fc_includes query.QueryFlags
var fc_include_mode string
var fc_paths multi.MultiString
var fc_access_token_uri string
var fc_pr_owner string
var fc_gh_fork bool

// newFeatureCollectionFlagSet returns the flag.FlagSet for the "merge featurecollection" command.
func newFeatureCollectionFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("merge featurecollection")

	fs.StringVar(&fc_reader_uri, "reader-uri", "", "A valid whosonfirst/go-reader/v2.Reader URI.")
	fs.StringVar(&fc_writer_uri, "writer-uri", "", "A valid whosonfirst/go-writer/v3.Writer URI. If empty, defaults to -reader-uri. \"wof-pr://\" opens a pull request.")
	fs.StringVar(&fc_exporter_uri, "exporter-uri", "whosonfirst://", "A valid whosonfirst/go-whosonfirst/v5/export.Exporter URI.")
	fs.StringVar(&fc_lookup_key, "lookup-key", "", "Optional gjson path used instead of properties.wof:id to match source features to WOF records.")
	fs.StringVar(&fc_lookup_iterator_uri, "lookup-iterator-uri", "repo://", "A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI used when building the lookup map.")
	fs.Var(&fc_lookup_sources, "lookup-source", "One or more iterator sources used when building the lookup map.")

	valid_modes := strings.Join([]string{query.QUERYSET_MODE_ALL, query.QUERYSET_MODE_ANY}, ", ")
	desc_modes := fmt.Sprintf("Specify how include query filtering should be evaluated. Valid modes are: %s", valid_modes)

	fs.Var(&fc_includes, "include", "One or more {PATH}={REGEXP} parameters for filtering records when building the lookup map.")
	fs.StringVar(&fc_include_mode, "include-mode", query.QUERYSET_MODE_ALL, desc_modes)
	fs.Var(&fc_paths, "path", "One or more gjson paths to copy from each source GeoJSON feature to the matching WOF record.")

	wof_writer.AddPullRequestFlags(fs, &fc_access_token_uri, &fc_pr_owner, &fc_gh_fork)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Update one or more Who's On First records with matching features from one or more GeoJSON FeatureCollection files.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t%s merge featurecollection [options] path(N) path(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}
