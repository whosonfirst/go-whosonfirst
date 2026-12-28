package iterwriter

import (
	"flag"
	"fmt"
	"os"
	"strings"

	_ "github.com/whosonfirst/go-whosonfirst/v5/parquet"
	_ "github.com/whosonfirst/go-writer-featurecollection/v3"
	_ "github.com/whosonfirst/go-writer-jsonl/v3"

	"github.com/sfomuseum/go-flags/flagset"
	iterwriter_app "github.com/whosonfirst/go-whosonfirst/v5/app/iterate/writer"
	"github.com/whosonfirst/go-writer/v3"
)

// writer_uri is the value of the -writer-uri flag.
var writer_uri string

// source_opts holds the values of the iterator, Git and query flags.
var source_opts *iterwriter_app.SourceOptions

// DefaultFlagSet returns the flag.FlagSet for the "iter-writer" command. Calling it resets the values of
// any previously parsed flags.
func DefaultFlagSet() *flag.FlagSet {

	writer_schemes := strings.Join(writer.Schemes(), ", ")

	// Repeatable flags append to their values so they need to be reset explicitly
	source_opts = &iterwriter_app.SourceOptions{}

	fs := flagset.NewFlagSet("iter-writer")
	source_opts.AppendFlags(fs)

	fs.StringVar(&writer_uri, "writer-uri", "", "A valid whosonfirst/go-writer/v3.Writer URI (required). Any \"{repo}\" string is replaced by the name of each source, creating one writer per source. Available options are: "+writer_schemes)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Copy Who's On First records from an iterator to a writer.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s iter-writer [options] path(N) path(N)\n", os.Args[0])
		fs.PrintDefaults()
	}

	return fs
}
