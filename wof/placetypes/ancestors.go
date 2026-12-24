package placetypes

import (
	"context"

	"github.com/sfomuseum/go-flags/multi"
	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
)

// runAncestors prints the ancestors of each placetype named in 'args'.
func runAncestors(ctx context.Context, args []string) error {

	var roles multi.MultiString

	fs := newFlagSet("ancestors", "Lists ancestor placetypes, with optional role filtering.", "[options] placetype(N) placetype(N)")
	fs.Var(&roles, "role", "Zero or more roles to filter by (common, optional, common_optional, custom). Default is all roles.")

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	if len(roles) == 0 {
		roles = placetypes.AllRoles()
	}

	return printRelated(fs.Args(), func(pt *placetypes.WOFPlacetype) []*placetypes.WOFPlacetype {
		return placetypes.AncestorsForRoles(pt, roles)
	})
}
