package placetypes

import (
	"context"
	"fmt"

	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
)

// runIsValid prints a tab-separated "name, true|false" line for each name in 'args'.
func runIsValid(ctx context.Context, args []string) error {

	fs := newFlagSet("is-valid", "Checks whether a name identifies a known Who's On First placetype.", "[options] name(N) name(N)")

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	for _, name := range fs.Args() {
		fmt.Printf("%s\t%t\n", name, placetypes.IsValidPlacetype(name))
	}

	return nil
}
