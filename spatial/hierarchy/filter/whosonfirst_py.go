package filter

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
	wof_reader "github.com/whosonfirst/go-whosonfirst/v5/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// This file ports the hierarchy-building rules of py-mapzen-whosonfirst-hierarchy:
// https://github.com/whosonfirst/py-mapzen-whosonfirst-hierarchy/blob/master/mapzen/whosonfirst/hierarchy/__init__.py
//
// The Python code does not choose a single parent. It keeps every candidate, merges their hierarchies and
// records ambiguity in `wof:parent_id` using the -1, -3 and -4 sentinel values. That doesn't fit the
// `FilterSPRResultsFunc` signature so `WhosOnFirstSPRResultsFunc` returns a `*WhosOnFirstResult` which carries
// all the candidates (and the facts about the record being updated) through to `WhosOnFirstUpdateCallback`.
// The two functions are meant to be used together.
//
// Not ported: re-running point-in-polygon to trim multiple counties from the hierarchies of boroughs, macrohoods
// and neighbourhoods (it needs a spatial database), and the Python `ensure_hierarchy` walk up the placetype
// ancestors (the resolver already walks them to find candidates).

const (
	// PARENT_ID_UNKNOWN is the `wof:parent_id` value for records with no parent.
	PARENT_ID_UNKNOWN int64 = -1
	// PARENT_ID_AMBIGUOUS_THREE is the `wof:parent_id` for places that might have multiple parents (for example neighbourhoods in more than one locality).
	PARENT_ID_AMBIGUOUS_THREE int64 = -3
	// PARENT_ID_AMBIGUOUS_FOUR is the `wof:parent_id` for localities with multiple parents (for example New York City and its counties).
	PARENT_ID_AMBIGUOUS_FOUR int64 = -4
)

var ambiguousThree = []string{"microhood", "campus", "address", "building", "venue", "intersection"}
var ambiguousFour = []string{"locality"}

type updateMode int

const (
	updateBoth updateMode = iota
	updateHierarchyOnly
	updateNothing
)

// WhosOnFirstResult is the "result" returned by `WhosOnFirstSPRResultsFunc`. It embeds the first candidate
// (nil if there were none, so don't call `spr.StandardPlacesResult` methods on it) and carries all of the
// candidates, plus what is needed from the record being updated, for `WhosOnFirstUpdateCallback`.
type WhosOnFirstResult struct {
	spr.StandardPlacesResult
	// Candidates are all of the point-in-polygon candidates.
	Candidates []spr.StandardPlacesResult
	id         int64
	placetype  string
	mode       updateMode
}

// WhosOnFirstSPRResultsFunc is the counterpart to `WhosOnFirstUpdateCallback`. It always returns a non-nil `*WhosOnFirstResult`
// holding every candidate in 'possible'. It honours the `wof:controlled` property: if both `wof:parent_id` and `wof:hierarchy`
// are controlled nothing will be updated, if only `wof:parent_id` is controlled and is -3 or -4 then only the hierarchy is updated.
func WhosOnFirstSPRResultsFunc(ctx context.Context, r reader.Reader, body []byte, possible []spr.StandardPlacesResult) (spr.StandardPlacesResult, error) {

	id, err := properties.Id(body)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive wof:id, %w", err)
	}

	pt, err := properties.Placetype(body)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive wof:placetype, %w", err)
	}

	res := &WhosOnFirstResult{
		Candidates: possible,
		id:         id,
		placetype:  pt,
		mode:       modeFromControlled(body),
	}

	if len(possible) > 0 {
		res.StandardPlacesResult = possible[0]
	}

	return res, nil
}

func modeFromControlled(body []byte) updateMode {

	var controlled []string

	for _, v := range gjson.GetBytes(body, "properties.wof:controlled").Array() {
		controlled = append(controlled, v.String())
	}

	old_parent := gjson.GetBytes(body, "properties.wof:parent_id").Int()

	switch {
	case !slices.Contains(controlled, "wof:parent_id"):
		return updateBoth
	case old_parent == PARENT_ID_AMBIGUOUS_THREE || old_parent == PARENT_ID_AMBIGUOUS_FOUR:
		return updateHierarchyOnly
	case !slices.Contains(controlled, "wof:hierarchy"):

		// Mirrors ensure_hierarchy: only for records that have no parent and at most one hierarchy.

		if old_parent > 0 || len(gjson.GetBytes(body, "properties.wof:hierarchy").Array()) > 1 {
			return updateNothing
		}

		return updateHierarchyOnly
	default:
		return updateNothing
	}
}

// WhosOnFirstUpdateCallback returns a function that is compatible with `hierarchy.PointInPolygonHierarchyResolverUpdateCallback`
// and which must be paired with `WhosOnFirstSPRResultsFunc`. It reads the hierarchies of every candidate and returns
// the `wof:parent_id`, `wof:hierarchy` (and, for a single candidate, `wof:country`) properties following the Python rules:
//
//   - no candidates: parent -1 and an empty hierarchy
//   - one candidate: its ID as the parent and its hierarchies
//   - many candidates: the union of their hierarchies and parent -1, or -3 or -4 for placetypes known to be ambiguous
//
// Every hierarchy then gets its own `{placetype}_id` and any missing common ancestors set to -1. A record with no
// hierarchy at all gets one containing only itself.
func WhosOnFirstUpdateCallback() func(context.Context, reader.Reader, spr.StandardPlacesResult) (map[string]any, error) {

	return func(ctx context.Context, r reader.Reader, s spr.StandardPlacesResult) (map[string]any, error) {

		res, ok := s.(*WhosOnFirstResult)

		if !ok {
			return nil, fmt.Errorf("Result is a %T, expected *WhosOnFirstResult (use WhosOnFirstSPRResultsFunc)", s)
		}

		if res.mode == updateNothing {
			return nil, nil
		}

		candidates := make([][]map[string]int64, 0, len(res.Candidates))
		country := ""

		for _, c := range res.Candidates {

			cid, err := strconv.ParseInt(c.Id(), 10, 64)

			if err != nil {
				return nil, fmt.Errorf("Failed to parse ID (%s), %w", c.Id(), err)
			}

			cbody, err := wof_reader.LoadBytes(ctx, r, cid)

			if err != nil {
				return nil, fmt.Errorf("Failed to load body for %d, %w", cid, err)
			}

			candidates = append(candidates, properties.Hierarchies(cbody))
			country = properties.Country(cbody)
		}

		parent_id, hierarchies := BuildWhosOnFirstHierarchies(res.id, res.placetype, res.candidateIds(), candidates)

		to_update := map[string]any{
			"properties.wof:hierarchy": hierarchies,
		}

		if res.mode == updateBoth {
			to_update["properties.wof:parent_id"] = parent_id
		}

		if len(candidates) == 1 && res.mode == updateBoth {
			to_update["properties.wof:country"] = country
		}

		return to_update, nil
	}
}

func (res *WhosOnFirstResult) candidateIds() []int64 {

	ids := make([]int64, 0, len(res.Candidates))

	for _, c := range res.Candidates {
		id, _ := strconv.ParseInt(c.Id(), 10, 64)
		ids = append(ids, id)
	}

	return ids
}

// BuildWhosOnFirstHierarchies is the pure part of `WhosOnFirstUpdateCallback`. 'id' and 'placetype' are those of the
// record being updated, 'candidate_ids' are the IDs of the point-in-polygon candidates and 'candidates' are their
// `wof:hierarchy` values (in the same order). It returns the `wof:parent_id` and `wof:hierarchy` to assign. Inputs are not modified.
func BuildWhosOnFirstHierarchies(id int64, placetype string, candidate_ids []int64, candidates [][]map[string]int64) (int64, []map[string]int64) {

	pt_key := placetype + "_id"
	hierarchies := make([]map[string]int64, 0)

	for _, hs := range candidates {

		for _, h := range hs {

			c := make(map[string]int64, len(h)+1)

			for k, v := range h {
				c[k] = v
			}

			c[pt_key] = id
			hierarchies = append(hierarchies, c)
		}
	}

	parent_id := PARENT_ID_UNKNOWN

	switch {
	case len(candidates) == 1 && len(candidate_ids) == 1:
		parent_id = candidate_ids[0]
	case len(candidates) > 1:

		if slices.Contains(ambiguousThree, placetype) {
			parent_id = PARENT_ID_AMBIGUOUS_THREE
		}

		if slices.Contains(ambiguousFour, placetype) {
			parent_id = PARENT_ID_AMBIGUOUS_FOUR
		}
	}

	// Ensure common ancestors are always present

	var common []string

	if pt, err := placetypes.GetPlacetypeByName(placetype); err == nil {

		for _, a := range placetypes.Ancestors(pt) {
			common = append(common, a.Name+"_id")
		}
	}

	for _, h := range hierarchies {

		for _, k := range common {

			if _, exists := h[k]; !exists {
				h[k] = -1
			}
		}
	}

	// A record is always in its own hierarchy

	if len(hierarchies) == 0 {

		h := map[string]int64{pt_key: id}

		for _, k := range common {
			h[k] = -1
		}

		hierarchies = append(hierarchies, h)
	}

	return parent_id, hierarchies
}
