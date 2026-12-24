package placetypes

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
)

// commands maps each placetypes command to the function which runs it with its command-line arguments.
var commands = map[string]func(context.Context, []string) error{
	"ancestors":   runAncestors,
	"children":    runChildren,
	"descendants": runDescendants,
	"is-valid":    runIsValid,
	"list":        runList,
}

// PlacetypesCommand is the wof.Command that queries Who's On First placetypes.
type PlacetypesCommand struct{}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "placetypes", NewPlacetypesCommand)
}

// NewPlacetypesCommand returns a new PlacetypesCommand; 'cmd' is ignored.
func NewPlacetypesCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &PlacetypesCommand{}
	return c, nil
}

// Run runs the placetypes command named by the first argument using the remaining arguments.
func (c *PlacetypesCommand) Run(ctx context.Context, args []string) error {

	names := strings.Join(slices.Sorted(maps.Keys(commands)), ", ")
	usage := fmt.Sprintf("Usage: wof placetypes [CMD] [OPTIONS]\nValid commands are: %s", names)

	if len(args) == 0 {
		return fmt.Errorf("Missing placetypes command\n%s", usage)
	}

	if args[0] == "-h" {
		fmt.Println(usage)
		return nil
	}

	run, exists := commands[args[0]]

	if !exists {
		return fmt.Errorf("Invalid placetypes command '%s'\n%s", args[0], usage)
	}

	err := run(ctx, args[1:])

	if err == flag.ErrHelp {
		return nil
	}

	return err
}

// newFlagSet returns a FlagSet for the placetypes command 'name' whose usage message shows 'description' and 'params'.
func newFlagSet(name string, description string, params string) *flag.FlagSet {

	fs := flagset.NewFlagSet("placetypes " + name)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "%s\n", description)
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s placetypes %s %s\n", os.Args[0], name, params)
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	return fs
}

// printRelated prints, one per line, the names of the placetypes which 'related' returns for each placetype
// named in 'names'.
func printRelated(names []string, related func(*placetypes.WOFPlacetype) []*placetypes.WOFPlacetype) error {

	for _, name := range names {

		pt, err := placetypes.GetPlacetypeByName(name)

		if err != nil {
			return fmt.Errorf("Failed to get placetype '%s', %w", name, err)
		}

		for _, p := range related(pt) {
			fmt.Println(p.Name)
		}
	}

	return nil
}
