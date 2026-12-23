package dist

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/whosonfirst/go-whosonfirst/v5/wof"
)

// distributions maps each distribution type to the function which builds it from its command-line arguments.
var distributions = map[string]func(context.Context, []string) error{
	"parquet": runParquet,
}

// DistCommand is the wof.Command that builds distributions of Who's On First data.
type DistCommand struct{}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "dist", NewDistCommand)
}

// NewDistCommand returns a new DistCommand; 'cmd' is ignored.
func NewDistCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &DistCommand{}
	return c, nil
}

// Run builds the distribution type named by the first argument using the remaining arguments.
func (c *DistCommand) Run(ctx context.Context, args []string) error {

	types := strings.Join(slices.Sorted(maps.Keys(distributions)), ", ")
	usage := fmt.Sprintf("Usage: wof dist [TYPE] [OPTIONS]\nValid types are: %s", types)

	if len(args) == 0 {
		return fmt.Errorf("Missing distribution type\n%s", usage)
	}

	if args[0] == "-h" {
		fmt.Println(usage)
		return nil
	}

	run, exists := distributions[args[0]]

	if !exists {
		return fmt.Errorf("Invalid distribution type '%s'\n%s", args[0], usage)
	}

	return run(ctx, args[1:])
}
