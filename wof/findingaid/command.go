package findingaid

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"github.com/whosonfirst/go-whosonfirst/v5/wof"
)

// commands maps each finding aid command to the function which runs it with its command-line arguments.
var commands = map[string]func(context.Context, []string) error{
	"populate": runPopulate,
	"read":     runRead,
	"resolve":  runResolve,
	"sources":  runSources,
}

// FindingAidCommand is the wof.Command that builds and queries Who's On First finding aids.
type FindingAidCommand struct{}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "findingaid", NewFindingAidCommand)
}

// NewFindingAidCommand returns a new FindingAidCommand; 'cmd' is ignored.
func NewFindingAidCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &FindingAidCommand{}
	return c, nil
}

// Run runs the finding aid command named by the first argument using the remaining arguments.
func (c *FindingAidCommand) Run(ctx context.Context, args []string) error {

	names := strings.Join(slices.Sorted(maps.Keys(commands)), ", ")
	usage := fmt.Sprintf("Usage: wof findingaid [CMD] [OPTIONS]\nValid commands are: %s", names)

	if len(args) == 0 {
		return fmt.Errorf("Missing finding aid command\n%s", usage)
	}

	if args[0] == "-h" {
		fmt.Println(usage)
		return nil
	}

	run, exists := commands[args[0]]

	if !exists {
		return fmt.Errorf("Invalid finding aid command '%s'\n%s", args[0], usage)
	}

	err := run(ctx, args[1:])

	if err == flag.ErrHelp {
		return nil
	}

	return err
}

// setVerbose enables debug logging if verbose is true.
func setVerbose(verbose bool) {

	if verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}
}
