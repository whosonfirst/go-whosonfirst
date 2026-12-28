package placetypes

import (
	"context"
	"slices"

	"github.com/sfomuseum/go-flags/multi"
	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
)

// runChildren prints the immediate children of each placetype named in 'args'.
func runChildren(ctx context.Context, args []string) error {

	var roles multi.MultiString

	fs := newFlagSet("children", "Lists immediate child placetypes, with optional role filtering.", "[options] placetype(N) placetype(N)")
	fs.Var(&roles, "role", "Zero or more roles to filter by (common, optional, common_optional, custom). Default is all roles.")

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	return printRelated(fs.Args(), func(pt *placetypes.WOFPlacetype) []*placetypes.WOFPlacetype {

		children := placetypes.Children(pt)

		if len(roles) == 0 {
			return children
		}

		// Children returns a cached slice so filter a copy of it
		return slices.DeleteFunc(slices.Clone(children), func(p *placetypes.WOFPlacetype) bool {
			return !slices.Contains(roles, p.Role)
		})
	})
}
