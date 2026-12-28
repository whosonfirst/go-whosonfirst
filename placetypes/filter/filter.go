package filter

import (
	"fmt"
	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
	"github.com/whosonfirst/warning"
)

// PlacetypesFilter filters placetypes using required (include) and forbidden (exclude) sets.
type PlacetypesFilter struct {
	// required is the set of placetypes to include, keyed by name. If empty, any placetype not forbidden is allowed.
	required map[string]*placetypes.WOFPlacetype
	// forbidden is the set of placetypes to exclude, keyed by name.
	forbidden map[string]*placetypes.WOFPlacetype
}

// NewPlacetypesFilter returns a new filter for the placetype names in 'include' and 'exclude'. It returns an error
// if any name is unknown or if 'include_roles' is non-empty (roles are not supported yet).
func NewPlacetypesFilter(include []string, include_roles []string, exclude []string) (*PlacetypesFilter, error) {

	required := make(map[string]*placetypes.WOFPlacetype)
	forbidden := make(map[string]*placetypes.WOFPlacetype)

	for _, p := range include {

		_, ok := required[p]

		if ok {
			continue
		}

		pt, err := placetypes.GetPlacetypeByName(p)

		if err != nil {
			return nil, fmt.Errorf("Failed to get placetype by name for inclusion %s, %w", p, err)
		}

		required[p] = pt
	}

	if len(include_roles) > 0 {
		return nil, fmt.Errorf("included roles are not supported yet")
	}

	for _, p := range exclude {

		_, ok := forbidden[p]

		if ok {
			continue
		}

		pt, err := placetypes.GetPlacetypeByName(p)

		if err != nil {
			return nil, fmt.Errorf("Failed to get placetype by name for exclusion %s, %w", p, err)
		}

		forbidden[p] = pt
	}

	f := PlacetypesFilter{
		required:  required,
		forbidden: forbidden,
	}

	return &f, nil
}

// AllowFromString looks up the placetype named 'pt_str' and returns the result of Allow. If the name is unknown
// it returns true along with a warning (not a fatal error).
func (f *PlacetypesFilter) AllowFromString(pt_str string) (bool, error) {

	pt, err := placetypes.GetPlacetypeByName(pt_str)

	if err != nil {
		e := fmt.Errorf("Failed to get placetype by name %s, %w", pt_str, err)
		return true, warning.New(e.Error())
	}

	return f.Allow(pt)
}

// Allow returns true if 'pt' is not in the excluded set and, when an included set is defined, is in that set.
func (f *PlacetypesFilter) Allow(pt *placetypes.WOFPlacetype) (bool, error) {

	if len(f.forbidden) > 0 {

		_, ok := f.forbidden[pt.Name]

		if ok {
			return false, nil
		}

	}

	if len(f.required) > 0 {

		_, ok := f.required[pt.Name]

		if !ok {
			return false, nil
		}
	}

	return true, nil
}
