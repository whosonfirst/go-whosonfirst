package export

import (
	"context"
	"fmt"
	"io"

	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/uris"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
)

// RunOptions defines options for RunWithOptions.
type RunOptions struct {
	// URIs are the records to export.
	URIs []string
	// Stdout writes the exported records to STDOUT rather than back to their source URIs.
	Stdout bool
	// Exporter is used to export each record.
	Exporter export.Exporter
}

// ExportCommand is the wof.Command that exports records using a Who's On First exporter.
type ExportCommand struct {
	// Command is the embedded interface; it is never assigned and Run is implemented by ExportCommand.
	wof.Command
	// exporter is the Exporter used by Run.
	exporter export.Exporter
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "export", NewExportCommand)
}

// NewExportCommand returns a new ExportCommand using the "whosonfirst://" exporter; 'cmd' is ignored.
func NewExportCommand(ctx context.Context, cmd string) (wof.Command, error) {

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		return nil, fmt.Errorf("Failed to create new exporter, %w", err)
	}

	c := &ExportCommand{
		exporter: ex,
	}

	return c, nil
}

// Run parses 'args' using DefaultFlagSet and then calls RunWithOptions with the remaining arguments as URIs.
func (c *ExportCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()
	fs.Parse(args)

	uris := fs.Args()

	opts := &RunOptions{
		URIs:     uris,
		Stdout:   stdout,
		Exporter: c.exporter,
	}

	return RunWithOptions(ctx, opts)
}

// RunWithOptions exports each record in 'opts.URIs' using 'opts.Exporter' and writes the result back to its URI, or to STDOUT if 'opts.Stdout' is true.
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

		_, new_body, err := opts.Exporter.Export(ctx, body)

		if err != nil {
			return fmt.Errorf("Failed to export body for '%s', %w", uri, err)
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
