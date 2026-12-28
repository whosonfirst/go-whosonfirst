package repip

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy/strategy"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
)

// strategy_uri is the value of the -strategy flag.
var strategy_uri string

// spatial_database_uri is the value of the -spatial-database-uri flag.
var spatial_database_uri string

// placetype is the value of the -placetype flag.
var placetype string

// stdout is the value of the -stdout flag.
var stdout bool

// exportify is the value of the -export flag.
var exportify bool

// reader_uri is the value of the -reader-uri flag.
var reader_uri string

// writer_uri is the value of the -writer-uri flag.
var writer_uri string

// access_token_uri is the value of the -gh-access-token-uri flag.
var access_token_uri string

// pr_owner is the value of the -gh-pr-owner flag.
var pr_owner string

// gh_fork is the value of the -gh-fork flag.
var gh_fork bool

// DefaultFlagSet returns the flag.FlagSet for the "repip" command.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("repip")

	schemes := strategy.StrategySchemes()
	joined_schemes := strings.Join(schemes, ", ")
	strategy_desc := fmt.Sprintf("A hierarchy strategy URI, used to choose the parent and hierarchies of each record. Valid schemes are: %s", joined_schemes)

	fs.StringVar(&strategy_uri, "strategy", strategy.DefaultStrategyURI, strategy_desc)
	fs.StringVar(&spatial_database_uri, "spatial-database-uri", "", "A valid whosonfirst/go-whosonfirst-spatial/database URI. By default 'pmtiles://' and 'sqlite://' spatial database URIs are supported.")
	fs.StringVar(&placetype, "placetype", "", "Assign this value as the \"wof:placetype\" property before performing point-in-polygon operations.")
	fs.BoolVar(&stdout, "stdout", true, "Boolean flag signaling that updated records should be written to STDOUT.")
	fs.BoolVar(&exportify, "export", false, "\"Export-ify\" each record after point-in-polygon operations are complete.")

	fs.StringVar(&reader_uri, "reader-uri", "", "An optional whosonfirst/go-reader URI used to read records, which are then named by ID or URI rather than local path. \"wof-findingaid://\" reads from whosonfirst-data. Requires -writer-uri.")
	fs.StringVar(&writer_uri, "writer-uri", "", "An optional whosonfirst/go-writer URI used to write updated records. \"wof-pr://\" opens a pull request. If set, -stdout is ignored and records are always exported.")
	wof_writer.AddPullRequestFlags(fs, &access_token_uri, &pr_owner, &gh_fork)

	// To do: Add input filter flags

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Perform point-in-polygon and wof:hierarchy update operations on one or more Who's On First records.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s repip [options] path(N) path(N)\n", os.Args[0])
		fs.PrintDefaults()
	}

	return fs
}
