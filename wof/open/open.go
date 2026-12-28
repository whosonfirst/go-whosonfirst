package open

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/uris"
)

// RunOptions defines options for RunWithOptions.
type RunOptions struct {
	// URIs are the records to open.
	URIs []string
	// Editor is the shell command used to open each record.
	Editor string
}

// OpenCommand is the wof.Command that opens records in an editor.
type OpenCommand struct {
	// Command is the embedded interface; it is never assigned and Run is implemented by OpenCommand.
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "open", NewOpenCommand)
}

// NewOpenCommand returns a new OpenCommand; 'cmd' is ignored.
func NewOpenCommand(ctx context.Context, cmd string) (wof.Command, error) {

	c := &OpenCommand{}
	return c, nil
}

// Run parses 'args' using DefaultFlagSet and calls RunWithOptions with the remaining arguments as URIs. The editor
// defaults to the EDITOR environment variable; it is an error if neither is set.
func (c *OpenCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()

	if err := fs.Parse(args); err != nil {
		return err
	}

	uris := fs.Args()

	if editor == "" {
		editor = os.Getenv("EDITOR")
	}

	if editor == "" {
		return fmt.Errorf("Undefined editor")
	}

	opts := &RunOptions{
		URIs:   uris,
		Editor: editor,
	}

	return RunWithOptions(ctx, opts)
}

// RunWithOptions opens each record in 'opts.URIs' using the shell command 'opts.Editor'.
func RunWithOptions(ctx context.Context, opts *RunOptions) error {

	cb := func(ctx context.Context, uri string) error {
		return open(opts.Editor, uri)
	}

	err := uris.ExpandURIsWithCallback(ctx, cb, opts.URIs...)

	if err != nil {
		return fmt.Errorf("Failed to run, %w", err)
	}

	return nil
}

// open runs the shell command 'editor' with 'path' as its argument, connected to the standard streams of the
// current process.
func open(editor string, path string) error {

	// 'path' is passed as a positional argument (not interpolated into the script) so that shell
	// metacharacters in it are never interpreted; 'editor' itself is still treated as a shell command.
	cmd := exec.Command("sh", "-c", editor+` "$1"`, "sh", path)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
