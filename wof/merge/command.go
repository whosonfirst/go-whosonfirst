package merge

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/whosonfirst/go-whosonfirst/v5/wof"
)

// commands maps each merge subcommand name to the function that runs it with its command-line arguments.
var commands = map[string]func(context.Context, []string) error{
	"csv":               runCSV,
	"featurecollection": runFeatureCollection,
}

// MergeCommand is the wof.Command that merges external data into Who's On First records.
type MergeCommand struct{}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "merge", NewMergeCommand)
}

// NewMergeCommand returns a new MergeCommand; 'cmd' is ignored.
func NewMergeCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &MergeCommand{}
	return c, nil
}

// Run runs the merge subcommand named by the first argument using the remaining arguments.
func (c *MergeCommand) Run(ctx context.Context, args []string) error {

	names := strings.Join(slices.Sorted(maps.Keys(commands)), ", ")
	usage := fmt.Sprintf("Usage: wof merge [CMD] [OPTIONS]\nValid commands are: %s", names)

	if len(args) == 0 {
		return fmt.Errorf("Missing merge command\n%s", usage)
	}

	if args[0] == "-h" {
		fmt.Println(usage)
		return nil
	}

	run, exists := commands[args[0]]

	if !exists {
		return fmt.Errorf("Invalid merge command '%s'\n%s", args[0], usage)
	}

	err := run(ctx, args[1:])

	if err == flag.ErrHelp {
		return nil
	}

	return err
}
