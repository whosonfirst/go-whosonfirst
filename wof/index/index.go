package index

import (
	"context"
	"fmt"
	"os"

	sql_index "github.com/whosonfirst/go-whosonfirst/v5/app/database/sql/tables/index"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
)

// IndexCommand is the wof.Command that indexes records in a database.
type IndexCommand struct {
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "index", NewIndexCommand)
}

func usage() {

	fmt.Println("Usage: wof index [TARGET] [OPTIONS]")
	fmt.Println("Valid commands are:")

	targets := []string{
		"sql",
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

// Run dispatches on the first argument, which must be a target ("sql"), and indexes records using that target's options parsed from the remaining arguments.
// If fewer than two arguments are given it prints usage and exits the process; an unknown target is an error.
func (c *IndexCommand) Run(ctx context.Context, args []string) error {

	if len(args) < 2 {
		usage()
	}

	switch args[0] {
	case "sql":

		fs := sql_index.DefaultFlagSet()
		fs.Parse(args[1:])
		args := fs.Args()

		opts, err := sql_index.RunOptionsFromParsedFlags(args...)

		if err != nil {
			return fmt.Errorf("Failed to derive run options, %w", err)
		}

		return sql_index.RunWithOptions(ctx, opts)
	default:
		return fmt.Errorf("Invalid database target")
	}

	return nil
}
