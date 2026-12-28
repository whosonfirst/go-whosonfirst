package placetypes

import (
	"context"
	"fmt"

	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
)

// runList prints the names of the known placetypes, one per line.
func runList(ctx context.Context, args []string) error {

	fs := newFlagSet("list", "Lists known Who's On First placetypes.", "[options]")

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	all, err := placetypes.Placetypes()

	if err != nil {
		return fmt.Errorf("Failed to list placetypes, %w", err)
	}

	for _, p := range all {
		fmt.Println(p.Name)
	}

	return nil
}
