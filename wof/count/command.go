package count

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
)

// CountCommand is the wof.Command that counts Who's On First records.
type CountCommand struct{}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "count", NewCountCommand)
}

// NewCountCommand returns a new CountCommand; 'cmd' is ignored.
func NewCountCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &CountCommand{}
	return c, nil
}

// Run parses 'args' and logs the number of records in the sources named by the remaining arguments.
func (c *CountCommand) Run(ctx context.Context, args []string) error {

	fs := flagset.NewFlagSet("count")

	valid_schemes := strings.Join(iterate.IteratorSchemes(), ",")
	iterator_desc := fmt.Sprintf("A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI. Supported iterator URI schemes are: %s", valid_schemes)

	iterator_uri := fs.String("iterator-uri", "repo://", iterator_desc)
	verbose := fs.Bool("verbose", false, "Enable verbose (debug) logging.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Count files in one or more whosonfirst/go-whosonfirst/v5/iterate.Iterator sources.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s count [options] uri(N) uri(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	if *verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	iter, err := iterate.NewIterator(ctx, *iterator_uri)

	if err != nil {
		return err
	}

	count := int64(0)
	t1 := time.Now()

	for _, err := range iter.Iterate(ctx, fs.Args()...) {

		if err != nil {
			return err
		}

		count += 1
	}

	slog.Info("Counted records", "count", count, "time", time.Since(t1))
	return nil
}
