package repo

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/whosonfirst/go-whosonfirst/v5/wof"
)

// commands maps each repo subcommand name to the function that runs it with its command-line arguments.
var commands = map[string]func(context.Context, []string) error{
	"ensure-data": runEnsureData,
	"fix-types":   runFixTypes,
	"migrate":     runMigrate,
	"re-export":   runReExport,
}

// RepoCommand is the wof.Command that operates on Who's On First repositories.
type RepoCommand struct{}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "repo", NewRepoCommand)
}

// NewRepoCommand returns a new RepoCommand; 'cmd' is ignored.
func NewRepoCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &RepoCommand{}
	return c, nil
}

// Run runs the repo subcommand named by the first argument using the remaining arguments.
func (c *RepoCommand) Run(ctx context.Context, args []string) error {

	names := strings.Join(slices.Sorted(maps.Keys(commands)), ", ")
	usage := fmt.Sprintf("Usage: wof repo [CMD] [OPTIONS]\nValid commands are: %s", names)

	if len(args) == 0 {
		return fmt.Errorf("Missing repo command\n%s", usage)
	}

	if args[0] == "-h" {
		fmt.Println(usage)
		return nil
	}

	run, exists := commands[args[0]]

	if !exists {
		return fmt.Errorf("Invalid repo command '%s'\n%s", args[0], usage)
	}

	err := run(ctx, args[1:])

	if err == flag.ErrHelp {
		return nil
	}

	return err
}
