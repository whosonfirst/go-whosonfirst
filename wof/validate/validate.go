package validate

import (
	"context"
	"fmt"
	_ "log/slog"

	"github.com/whosonfirst/go-whosonfirst/v5/validate"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/uris"
)

// RunOptions defines options for RunWithOptions.
type RunOptions struct {
	// URIs are the records to validate.
	URIs []string
	// Overwrite is not used by RunWithOptions.
	Overwrite bool
	// ValidateOptions determines which checks are performed.
	ValidateOptions *validate.Options
}

// ValidateCommand is the wof.Command that validates Who's On First records.
type ValidateCommand struct {
	// Command is the embedded interface; it is never assigned and Run is implemented by ValidateCommand.
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "validate", NewValidateCommand)
}

// NewValidateCommand returns a new ValidateCommand; 'cmd' is ignored.
func NewValidateCommand(ctx context.Context, cmd string) (wof.Command, error) {

	c := &ValidateCommand{}
	return c, nil
}

// Run parses 'args' using DefaultFlagSet and calls RunWithOptions, with all validation checks enabled, on the remaining arguments as URIs.
func (c *ValidateCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()
	fs.Parse(args)

	uris := fs.Args()

	// To do: read from flags

	validate_opts := &validate.Options{
		ValidateName:      true,
		ValidatePlacetype: true,
		ValidateRepo:      true,
		ValidateEDTF:      true,
		ValidateIsCurrent: true,
		ValidateNames:     true,
	}

	opts := &RunOptions{
		URIs:            uris,
		ValidateOptions: validate_opts,
	}

	return RunWithOptions(ctx, opts)
}

// RunWithOptions validates each record in 'opts.URIs' using 'opts.ValidateOptions', stopping at the first invalid record.
func RunWithOptions(ctx context.Context, opts *RunOptions) error {

	cb := func(ctx context.Context, uri string) error {

		r, is_stdin, err := reader.ReadCloserFromURI(ctx, uri)

		if err != nil {
			return fmt.Errorf("Failed to open '%s' for reading, %w", uri, err)
		}

		if !is_stdin {
			defer r.Close()
		}

		body, err := validate.EnsureValidGeoJSON(r)

		if err != nil {
			return fmt.Errorf("Failed to read '%s', %w", uri, err)
		}

		err = validate.ValidateWithOptions(body, opts.ValidateOptions)

		if err != nil {
			return fmt.Errorf("Failed to validate body for '%s', %w", uri, err)
		}

		return nil
	}

	err := uris.ExpandURIsWithCallback(ctx, cb, opts.URIs...)

	if err != nil {
		return fmt.Errorf("Failed to run, %w", err)
	}

	return nil
}
