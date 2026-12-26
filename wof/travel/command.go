package travel

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
)

// commands maps each travel command to the function which runs it with its command-line arguments.
var commands = map[string]func(context.Context, []string) error{
	"belongsto": runBelongsTo,
	"id":        runID,
}

// TravelCommand is the wof.Command that follows relationships between Who's On First records.
type TravelCommand struct{}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "travel", NewTravelCommand)
}

// NewTravelCommand returns a new TravelCommand; 'cmd' is ignored.
func NewTravelCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &TravelCommand{}
	return c, nil
}

// Run runs the travel command named by the first argument using the remaining arguments.
func (c *TravelCommand) Run(ctx context.Context, args []string) error {

	names := strings.Join(slices.Sorted(maps.Keys(commands)), ", ")
	usage := fmt.Sprintf("Usage: wof travel [CMD] [OPTIONS]\nValid commands are: %s", names)

	if len(args) == 0 {
		return fmt.Errorf("Missing travel command\n%s", usage)
	}

	if args[0] == "-h" {
		fmt.Println(usage)
		return nil
	}

	run, exists := commands[args[0]]

	if !exists {
		return fmt.Errorf("Invalid travel command '%s'\n%s", args[0], usage)
	}

	err := run(ctx, args[1:])

	if err == flag.ErrHelp {
		return nil
	}

	return err
}

// newFlagSet returns a FlagSet for the travel command 'name' whose usage message shows 'description' and 'params'.
func newFlagSet(name string, description string, params string) *flag.FlagSet {

	fs := flagset.NewFlagSet("travel " + name)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "%s\n", description)
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s travel %s %s\n", os.Args[0], name, params)
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	return fs
}
