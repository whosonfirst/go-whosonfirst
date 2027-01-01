package experimental

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/whosonfirst/go-whosonfirst/v5/wof"
)

const warning = "Experimental commands may change without notice. Backwards compatibility between releases is not guaranteed."

var commands = map[string]func(context.Context, []string) error{
	"graph":                  runGraph,
	"validate-relationships": runValidateRelationships,
}

// ExperimentalCommand dispatches wof experimental subcommands.
type ExperimentalCommand struct{}

func init() {

	wof.MustRegisterCommand(context.Background(), "experimental", NewExperimentalCommand)
}

// NewExperimentalCommand returns the experimental command group.
func NewExperimentalCommand(ctx context.Context, cmd string) (wof.Command, error) {

	return &ExperimentalCommand{}, nil
}

// Run dispatches the first argument and passes the remaining arguments to it.
func (c *ExperimentalCommand) Run(ctx context.Context, args []string) error {

	names := strings.Join(slices.Sorted(maps.Keys(commands)), ", ")
	usage := fmt.Sprintf("Usage: wof experimental [CMD] [OPTIONS]\n%s\nValid commands are: %s", warning, names)

	if len(args) == 0 {
		return fmt.Errorf("Missing experimental command\n%s", usage)
	}
	if args[0] == "-h" || args[0] == "--help" {
		fmt.Println(usage)
		return nil
	}

	run, ok := commands[args[0]]

	if !ok {
		return fmt.Errorf("Invalid experimental command %q\n%s", args[0], usage)
	}

	err := run(ctx, args[1:])

	if err == flag.ErrHelp {
		return nil
	}

	return err
}
