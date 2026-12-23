package index

import (
	"context"
	"fmt"
	"os"

	_ "github.com/whosonfirst/go-whosonfirst/v5/app/spelunker"
	_ "github.com/whosonfirst/go-whosonfirst/v5/app/spelunker/index/commands/opensearch"
	_ "github.com/whosonfirst/go-whosonfirst/v5/app/spelunker/index/commands/sql"
	_ "github.com/whosonfirst/go-whosonfirst/v5/iterate/git"

	"github.com/whosonfirst/go-whosonfirst/v5/app/spelunker/index/commands"
)

// usage prints the available commands and exits with status 0.
func usage() {

	fmt.Println("Index one or more Who's On First data sources in a Spelunker-compatible datastore.")
	fmt.Println("Usage: wof-spelunker-index [CMD] [OPTIONS]")
	fmt.Println("Valid commands are:")

	for _, cmd := range commands.Commands() {
		fmt.Printf("* %s\n", cmd)
	}

	os.Exit(0)
}

// Run runs the command named by the first command line argument with the remaining arguments. It prints the
// usage message and exits if there is no argument, the argument is "-h" or the command is unknown.
func Run(ctx context.Context) error {

	if len(os.Args) < 2 {
		usage()
	}

	cmd := os.Args[1]

	if cmd == "-h" {
		usage()
	}

	c, err := commands.NewCommand(ctx, cmd)

	if err != nil {
		usage()
	}

	args := make([]string, 0)

	if len(os.Args) > 2 {
		args = os.Args[2:]
	}

	err = c.Run(ctx, args)

	if err != nil {
		return fmt.Errorf("Failed to run '%s' command, %w", cmd, err)
	}

	return nil
}
