package index

import (
	"context"
	"fmt"
	"os"

	sql_index "github.com/whosonfirst/go-whosonfirst/v5/app/database/sql/tables/index"
	os_index "github.com/whosonfirst/go-whosonfirst/v5/app/spelunker/index/commands/opensearch"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
)

// IndexCommand is the wof.Command that indexes records in a database.
type IndexCommand struct {
	// Command is the embedded interface; it is never assigned and Run is implemented by IndexCommand.
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "index", NewIndexCommand)
}

// usage prints the valid index targets to STDOUT and exits the process with status 0.
func usage() {

	fmt.Println("Usage: wof index [TARGET] [OPTIONS]")
	fmt.Println("Valid commands are:")

	targets := []string{
		"sql",
		"opensearch",
	}

	for _, cmd := range targets {
		fmt.Printf("* %s\n", cmd)
	}

	os.Exit(0)
}

// NewIndexCommand returns a new IndexCommand; 'cmd' is ignored.
func NewIndexCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &IndexCommand{}
	return c, nil
}

// Run dispatches on the first argument, which must be a target ("sql" or "opensearch"), and indexes records using that target's options parsed from the remaining arguments.
// If fewer than two arguments are given it prints usage and exits the process; an unknown target is an error.
func (c *IndexCommand) Run(ctx context.Context, args []string) error {

	if len(args) < 2 {
		usage()
	}

	switch args[0] {
	case "sql":

		fs := sql_index.DefaultFlagSet()

		if err := fs.Parse(args[1:]); err != nil {
			return err
		}

		args := fs.Args()

		opts, err := sql_index.RunOptionsFromParsedFlags(args...)

		if err != nil {
			return fmt.Errorf("Failed to derive run options, %w", err)
		}

		return sql_index.RunWithOptions(ctx, opts)
	case "opensearch":

		cmd, err := os_index.NewIndexOpenSearchCommand(ctx, "opensearch")

		if err != nil {
			return fmt.Errorf("Failed to create opensearch index command, %w", err)
		}

		return cmd.Run(ctx, args[1:])
	default:
		return fmt.Errorf("Invalid database target")
	}
}
