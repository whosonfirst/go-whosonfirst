package sql

import (
	"context"
	"fmt"

	sql_index "github.com/whosonfirst/go-whosonfirst/v5/app/database/sql/tables/index"
	"github.com/whosonfirst/go-whosonfirst/v5/app/spelunker/index/commands"
)

type IndexSQLCommand struct {
	commands.Command
}

func init() {
	ctx := context.Background()
	commands.RegisterCommand(ctx, "sql", NewIndexSQLCommand)
}

func NewIndexSQLCommand(ctx context.Context, cmd string) (commands.Command, error) {
	c := &IndexSQLCommand{}
	return c, nil
}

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
