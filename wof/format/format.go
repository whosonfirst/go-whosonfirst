package format

import (
	"context"
	"fmt"
	"io"

	"github.com/whosonfirst/go-whosonfirst/v5/format"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/uris"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
)

// RunOptions defines options for RunWithOptions.
type RunOptions struct {
	// URIs are the records to format.
	URIs []string
	// Stdout writes the formatted records to STDOUT rather than back to their source URIs.
	Stdout bool
}

// FormatCommand is the wof.Command that formats GeoJSON records according to Who's On First conventions.
type FormatCommand struct {
	// Command is the embedded interface; it is never assigned and Run is implemented by FormatCommand.
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "fmt", NewFormatCommand)
}

// NewFormatCommand returns a new FormatCommand; 'cmd' is ignored.
func NewFormatCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &FormatCommand{}
	return c, nil
}

// Run parses 'args' using DefaultFlagSet and then calls RunWithOptions with the remaining arguments as URIs.
func (c *FormatCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()
	fs.Parse(args)

	uris := fs.Args()

	opts := &RunOptions{
		URIs:   uris,
		Stdout: stdout,
	}

	return RunWithOptions(ctx, opts)
}

// RunWithOptions formats each record in 'opts.URIs' and writes the result back to its URI, or to STDOUT if 'opts.Stdout' is true.
func RunWithOptions(ctx context.Context, opts *RunOptions) error {

	cb := func(ctx context.Context, uri string) error {

		r, is_stdin, err := reader.ReadCloserFromURI(ctx, uri)

		if err != nil {
			return fmt.Errorf("Failed to open '%s' for reading, %w", uri, err)
		}

		if !is_stdin {
			defer r.Close()
		}

		body, err := io.ReadAll(r)

		if err != nil {
			return fmt.Errorf("Failed to read '%s', %w", uri, err)
		}

		new_body, err := format.FormatBytes(body)

		if err != nil {
			return fmt.Errorf("Failed to format body for '%s', %w", uri, err)
		}

		wr_uri := uri

		if opts.Stdout {
			wr_uri = writer.STDOUT
		}

		err = writer.Write(ctx, wr_uri, new_body)

		if err != nil {
			return fmt.Errorf("Failed to write body for '%s', %w", uri, err)
		}

		return nil
	}

	err := uris.ExpandURIsWithCallback(ctx, cb, opts.URIs...)

	if err != nil {
		return fmt.Errorf("Failed to run, %w", err)
	}

	return nil
}
