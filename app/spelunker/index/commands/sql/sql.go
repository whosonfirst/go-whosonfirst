package sql

import (
	"context"
	"fmt"

	sql_index "github.com/whosonfirst/go-whosonfirst/v5/app/database/sql/tables/index"
	"github.com/whosonfirst/go-whosonfirst/v5/app/spelunker/index/commands"
)

// IndexSQLCommand is a commands.Command that indexes records in an SQL Spelunker database.
type IndexSQLCommand struct {
	// Command is the embedded interface. It is always nil; IndexSQLCommand implements Run itself.
	commands.Command
}

func init() {
	ctx := context.Background()
	commands.RegisterCommand(ctx, "sql", NewIndexSQLCommand)
}

// NewIndexSQLCommand returns a new IndexSQLCommand. cmd is ignored and the returned error is always nil.
func NewIndexSQLCommand(ctx context.Context, cmd string) (commands.Command, error) {
	c := &IndexSQLCommand{}
	return c, nil
}

// Run parses args and indexes the records from the remaining arguments in to an SQL database,
// always including the Spelunker tables.
func (c *IndexSQLCommand) Run(ctx context.Context, args []string) error {

	fs := sql_index.DefaultFlagSet()

	if err := fs.Parse(args); err != nil {
		return err
	}

	sources := fs.Args()

	opts, err := sql_index.RunOptionsFromParsedFlags(sources...)

	if err != nil {
		return fmt.Errorf("Failed to derive run options, %w", err)
	}

	opts.SpelunkerTables = true

	return sql_index.RunWithOptions(ctx, opts)
}
