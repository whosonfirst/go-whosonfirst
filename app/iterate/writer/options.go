package writer

import (
	"flag"
	"fmt"

	"github.com/sfomuseum/go-flags/flagset"
	iterwriter "github.com/whosonfirst/go-whosonfirst/v5/iterate/writer"
	"github.com/whosonfirst/go-writer/v3"
)

// RunOptions defines options for the iterwriter application.
type RunOptions struct {
	// CallbackFunc is called with each iterated record and the destination writer.
	CallbackFunc iterwriter.IterwriterCallback
	// Writer is the destination writer. If nil one is created from the -writer-uri flag values.
	Writer writer.Writer
	// IteratorURI is the iterate.Iterator URI used to read records.
	IteratorURI string
	// IteratorPaths are the sources passed to the iterator.
	IteratorPaths []string
	// Forgiving prevents errors from stopping iteration
	Forgiving bool
	// Verbose enables debug logging.
	Verbose bool
}

// DefaultOptionsFromFlagSet returns a RunOptions derived from fs. If parsed is false fs is first parsed
// and its flags are updated from WOF-prefixed environment variables. Remaining arguments become the iterator paths.
func DefaultOptionsFromFlagSet(fs *flag.FlagSet, parsed bool) (*RunOptions, error) {

	if !parsed {

		flagset.Parse(fs)

		err := flagset.SetFlagsFromEnvVars(fs, "WOF")

		if err != nil {
			return nil, fmt.Errorf("Failed to assign flags from environment variables, %w", err)
		}
	}

	cb_func := iterwriter.DefaultIterwriterCallback(forgiving)

	iterator_paths := fs.Args()

	opts := &RunOptions{
		CallbackFunc:  cb_func,
		IteratorURI:   iterator_uri,
		IteratorPaths: iterator_paths,
		Forgiving:     forgiving,
		Verbose:       verbose,
	}

	return opts, nil
}
