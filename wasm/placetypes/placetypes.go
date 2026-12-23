package placetypes

import (
	"encoding/json/v2"
	"fmt"

	wof_placetypes "github.com/whosonfirst/go-whosonfirst/v5/placetypes"
)

// List returns the JSON-encoded list of all placetypes.
func List() ([]byte, error) {

	pt, err := wof_placetypes.Placetypes()

	if err != nil {
		return nil, fmt.Errorf("Failed to derive placetypes, %w", err)
	}

	enc_pt, err := json.Marshal(pt, json.Deterministic(true))

	if err != nil {
		return nil, fmt.Errorf("Failed to encode placetypes, %w", err)
	}

	return enc_pt, nil
}

// Children returns the JSON-encoded children of the placetype named 'name'.
func Children(name string) ([]byte, error) {

	pt, err := placetypeByName(name)

	if err != nil {
		return nil, err
	}

	return encodeRelatives(wof_placetypes.Children(pt))
}

// Descendants returns the JSON-encoded descendants of the placetype named 'name'. 'roles' are only applied when more
// than one is given.
func Descendants(name string, roles []string) ([]byte, error) {

	pt, err := placetypeByName(name)

	if err != nil {
		return nil, err
	}

	var d []*wof_placetypes.WOFPlacetype

	if len(roles) > 1 {
		d = wof_placetypes.DescendantsForRoles(pt, roles)
	} else {
		d = wof_placetypes.Descendants(pt)
	}

	return encodeRelatives(d)
}

// Ancestors returns the JSON-encoded ancestors of the placetype named 'name'. 'roles' are only applied when more than
// one is given.
func Ancestors(name string, roles []string) ([]byte, error) {

	pt, err := placetypeByName(name)

	if err != nil {
		return nil, err
	}

	var a []*wof_placetypes.WOFPlacetype

	if len(roles) > 1 {
		a = wof_placetypes.AncestorsForRoles(pt, roles)
	} else {
		a = wof_placetypes.Ancestors(pt)
	}

	return encodeRelatives(a)
}

// placetypeByName returns the placetype named 'name'.
func placetypeByName(name string) (*wof_placetypes.WOFPlacetype, error) {

	pt, err := wof_placetypes.GetPlacetypeByName(name)

	if err != nil {
		return nil, fmt.Errorf("Invalid placetype, %w", err)
	}

	return pt, nil
}

// encodeRelatives returns the JSON encoding of 'relatives'.
func encodeRelatives(relatives []*wof_placetypes.WOFPlacetype) ([]byte, error) {

	enc, err := json.Marshal(relatives, json.Deterministic(true))

	if err != nil {
		return nil, fmt.Errorf("Failed to marshal response, %w", err)
	}

	return enc, nil
}
