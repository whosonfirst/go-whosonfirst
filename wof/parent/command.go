package parent

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/whosonfirst/go-whosonfirst/v5/wof"
)

// commands maps each parent subcommand name to the function that runs it with its command-line arguments.
var commands = map[string]func(context.Context, []string) error{
	"propagate": runPropagate,
}

// ParentCommand is the wof.Command that operates on parent/child relationships between Who's On First records.
type ParentCommand struct{}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "parent", NewParentCommand)
}

// NewParentCommand returns a new ParentCommand; 'cmd' is ignored.
func NewParentCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &ParentCommand{}
	return c, nil
}

// Run runs the parent subcommand named by the first argument using the remaining arguments.
func (c *ParentCommand) Run(ctx context.Context, args []string) error {

	names := strings.Join(slices.Sorted(maps.Keys(commands)), ", ")
	usage := fmt.Sprintf("Usage: wof parent [CMD] [OPTIONS]\nValid commands are: %s", names)

	if len(args) == 0 {
		return fmt.Errorf("Missing parent command\n%s", usage)
	}

	if args[0] == "-h" {
		fmt.Println(usage)
		return nil
	}

	run, exists := commands[args[0]]

	if !exists {
		return fmt.Errorf("Invalid parent command '%s'\n%s", args[0], usage)
	}

	err := run(ctx, args[1:])

	if err == flag.ErrHelp {
		return nil
	}

	return err
}
