package strategy

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strconv"
	"sync"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
	wof_reader "github.com/whosonfirst/go-whosonfirst/v5/reader"
)

// ============================================================================================================
// TL;DR
// ============================================================================================================
//
// This file ports the hierarchy-building rules of py-mapzen-whosonfirst-hierarchy (the `ancestors` class):
// https://github.com/whosonfirst/py-mapzen-whosonfirst-hierarchy/blob/master/mapzen/whosonfirst/hierarchy/__init__.py
// as the "whosonfirst://" `Strategy`.
//
// Given a record ("the feature") and the point-in-polygon (PIP) candidates that contain it, work out what the
// feature's `wof:parent_id` and `wof:hierarchy` properties should be. Unlike the simple strategies it does not
// pick one parent: it keeps EVERY candidate, merges all of their hierarchies and records ambiguity in `wof:parent_id`
// using the -1, -3 and -4 sentinel values (see the constants in strategy.go).
//
// Data flow inside `WhosOnFirstStrategy.Resolve`:
//
//	Context ──► modeFromControlled ──► which properties may we write? (wof:controlled)
//	   │
//	   ├──► load each candidate's record from Context.Reader ──► its `wof:hierarchy` (and `wof:country`)
//	   │
//	   ├──► BuildWhosOnFirstHierarchies (pure function, no I/O) ──► parent_id + hierarchies
//	   │
//	   └──► trimCounties (needs Context.PIP; optional) ──► hierarchies with the wrong counties removed
//
// ============================================================================================================
// Python -> Go map (where to look when comparing against the original)
// ============================================================================================================
//
//	Python (ancestors.*)                  Go
//	------------------------------------  ----------------------------------------------------------------
//	rebuild_feature (wof:controlled)      modeFromControlled
//	append_possible_hierarchies           BuildWhosOnFirstHierarchies (candidates -> hierarchies + parent_id)
//	append_parent_and_hierarchy           WhosOnFirstStrategy.Resolve (the orchestration)
//	  ...ensure common ancestors / final  BuildWhosOnFirstHierarchies ("Ensure common ancestors", "own hierarchy")
//	  ...borough/macrohood/neighbourhood  trimCounties
//	direct parents, then ancestors        Context.Parents / Context.Candidates (filled in by the resolver)
//	point_in_polygon(lat, lon, ...)       the resolver (candidates) / Context.PIP (county)
//
// ============================================================================================================
// Known differences from the Python code
// ============================================================================================================
//
//   - Python's `ensure_hierarchy` (used for controlled records) runs its own ancestor PIP walk. Here the strategy reuses
//     the candidates the resolver already found (see `modeFromControlled`).
//   - Python skips "address" and "building" as possible parents (`to_skip`). Not replicated here; the resolver decides
//     which placetypes are PIP'd.
//   - Python mutates the candidate's hierarchy dictionaries in place. Go copies them, so inputs are never modified.
//   - Python reports whether anything changed (deepdiff). Here that is done by the resolver's
//     `export.AssignPropertiesIfChanged`, not by this file.
//   - Only the "common" placetype roles are used when padding missing ancestors with -1, as in Python.
//
// If the resolver did NOT look for direct parents (`Context.ParentsEvaluated` is false) every candidate is treated as a parent.
//
// ============================================================================================================
// Glossary
// ============================================================================================================
//
//	feature / "the record"  The Who's On First record whose parent and hierarchy are being (re)built.
//	candidate               A record that contains the feature's centroid according to point-in-polygon.
//	direct parent           A candidate whose placetype is one step above the feature's in the placetype specification
//	                        (a locality for a neighbourhood). Anything further up is merely an ancestor.
//	hierarchy               One path from the feature up through its ancestors, as a map such as
//	                        {"neighbourhood_id": 100, "locality_id": 7, "country_id": 1}.
//	                        `wof:hierarchy` is a LIST of these because a feature can sit in several (for example a
//	                        locality straddling two counties).
//	common ancestors        The placetypes with role "common" above the feature's placetype (country, region,
//	                        locality, ...). They are always present in a hierarchy, set to -1 when unknown.

func init() {
	MustRegisterStrategy(context.Background(), "whosonfirst", NewWhosOnFirstStrategy)
}

// ambiguousThree lists the placetypes that get `PARENT_ID_AMBIGUOUS_THREE` when they have more than one candidate parent.
var ambiguousThree = []string{
	"microhood",
	"campus",
	"address",
	"building",
	"venue",
	"intersection",
}

// ambiguousFour lists the placetypes that get `PARENT_ID_AMBIGUOUS_FOUR` when they have more than one candidate parent.
var ambiguousFour = []string{
	"locality",
}

// countyTrimPlacetypes are the placetypes whose hierarchies are trimmed to the counties that actually contain them
// (see `trimCounties`). Python: `props['wof:placetype'] in ("borough", "macrohood", "neighbourhood")`.
var countyTrimPlacetypes = []string{
	"borough",
	"macrohood",
	"neighbourhood",
}

// updateMode records WHICH properties `WhosOnFirstStrategy` is allowed to produce. It is derived once, from the
// feature's `wof:controlled` property, by `modeFromControlled`.
type updateMode int

const (
	// updateBoth means set both `wof:parent_id` and `wof:hierarchy` (the normal case; the zero value).
	updateBoth updateMode = iota
	// updateHierarchyOnly means set `wof:hierarchy` but leave `wof:parent_id` alone because it is "controlled" (curated by hand).
	updateHierarchyOnly
	// updateNothing means both properties are controlled (or the record is not eligible): return no changes at all.
	updateNothing
)

// maxCandidateCacheSize is the number of entries at which the candidate cache is emptied before adding more.
const maxCandidateCacheSize = 4096

// candidateCacheKey identifies a cached candidate record.
type candidateCacheKey struct {
	// reader_id is the formatted pointer of the reader the record was loaded from.
	reader_id string
	// id is the `wof:id` of the record.
	id int64
}

// candidateCacheEntry holds the cached properties of a candidate record.
type candidateCacheEntry struct {
	// hierarchies is the record's `wof:hierarchy`.
	hierarchies []map[string]int64
	// country is the record's `wof:country`.
	country string
}

// WhosOnFirstStrategy is the `Strategy` that applies the Who's On First hierarchy rules. Create one with
// `NewWhosOnFirstStrategy`, or as a literal (the zero value trims no counties).
type WhosOnFirstStrategy struct {
	CandidateOptions
	// TrimCounties enables `trimCounties`, which costs one extra point-in-polygon query for some records.
	TrimCounties bool
	// cache_mu guards cache.
	cache_mu sync.RWMutex
	// cache holds previously loaded candidate records.
	cache map[candidateCacheKey]candidateCacheEntry
}

// ShouldSkip implements `SkipChecker`, allowing the resolver to skip point-in-polygon queries
// when `wof:controlled` forbids updating both `wof:parent_id` and `wof:hierarchy`.
func (s *WhosOnFirstStrategy) ShouldSkip(body []byte) bool {
	return modeFromControlled(body) == updateNothing
}

// loadCandidateMeta returns the `wof:hierarchy` and `wof:country` of record cid, reading it from r unless already
// cached. The returned hierarchies are shared with the cache and must not be modified.
func (s *WhosOnFirstStrategy) loadCandidateMeta(ctx context.Context, r reader.Reader, cid int64) ([]map[string]int64, string, error) {

	reader_id := fmt.Sprintf("%p", r)

	key := candidateCacheKey{
		reader_id: reader_id,
		id:        cid,
	}

	s.cache_mu.RLock()
	entry, ok := s.cache[key]
	s.cache_mu.RUnlock()

	if ok {
		return entry.hierarchies, entry.country, nil
	}

	cbody, err := wof_reader.LoadBytes(ctx, r, cid)

	if err != nil {
		return nil, "", fmt.Errorf("Failed to load body for %d, %w", cid, err)
	}

	hierarchies := properties.Hierarchies(cbody)
	country := properties.Country(cbody)

	s.cache_mu.Lock()

	if s.cache == nil {
		s.cache = make(map[candidateCacheKey]candidateCacheEntry)
	}

	if len(s.cache) >= maxCandidateCacheSize {
		clear(s.cache)
	}

	s.cache[key] = candidateCacheEntry{
		hierarchies: hierarchies,
		country:     country,
	}

	s.cache_mu.Unlock()

	return hierarchies, country, nil
}

// NewWhosOnFirstStrategy creates a `WhosOnFirstStrategy` from a URI of the form "whosonfirst://?trim-counties=true".
// The options are `trim-counties` (default true), `include-superseded` and `include-not-current` (both default false;
// see `CandidateOptions`).
func NewWhosOnFirstStrategy(ctx context.Context, uri string) (Strategy, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	opts, err := newCandidateOptions(uri)

	if err != nil {
		return nil, err
	}

	s := &WhosOnFirstStrategy{
		CandidateOptions: opts,
		TrimCounties:     true,
	}

	q := u.Query()

	if q.Has("trim-counties") {

		v, err := strconv.ParseBool(q.Get("trim-counties"))

		if err != nil {
			return nil, fmt.Errorf("Invalid trim-counties value , %w", err)
		}

		s.TrimCounties = v
	}

	return s, nil
}

// modeFromControlled decides which properties may be updated by reading `wof:controlled` ("properties a human has
// taken ownership of and machines must not overwrite"). Python: the if/elif chain in `rebuild_feature`.
//
// The cases are tested IN THIS ORDER (first match wins):
//
//  1. `wof:parent_id` is not controlled          -> updateBoth
//  2. controlled, and the current parent is -3/-4 -> updateHierarchyOnly (the ambiguity marker is preserved;
//     Python re-appends the hierarchy then restores the old parent)
//  3. controlled, but `wof:hierarchy` is not      -> Python calls `ensure_hierarchy`, which bails out if the parent
//     is > 0 or there is more than one hierarchy.
//     Mirrored here: updateNothing in those cases,
//     otherwise updateHierarchyOnly.
//  4. both are controlled                         -> updateNothing
//
// Note for case 3: Python's `ensure_hierarchy` runs its own ancestor PIP walk, whereas this port reuses the candidates
// the resolver already found (see "Known differences" at the top of the file).
func modeFromControlled(body []byte) updateMode {

	var controlled []string

	rsp := gjson.GetBytes(body, "properties.wof:controlled")

	for _, v := range rsp.Array() {
		controlled = append(controlled, v.String())
	}

	// A missing wof:parent_id reads as 0 here (Python defaults to -1); neither is -3/-4 and neither is > 0, so it is equivalent.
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

// Resolve implements `Strategy`. It reads the hierarchies of every candidate in 'c' and returns the `wof:parent_id`,
// `wof:hierarchy` (and, where the candidates agree, `wof:country`) properties following the Python rules:
//
//   - no candidates: parent -1 and a hierarchy holding only the record itself
//   - one candidate: its ID as the parent and its hierarchies
//   - many candidates: the union of their hierarchies and parent -1, or -3 or -4 for placetypes known to be ambiguous
//   - candidates that are only ancestors (no direct parent contains the record): their hierarchies, but parent -1
//
// Every hierarchy then gets its own `{placetype}_id` and any missing common ancestors set to -1. If `TrimCounties`
// is set and `c.PIP` is not nil, boroughs, macrohoods and neighbourhoods with more than one county in their hierarchies
// keep only those that contain the record.
//
// What is returned:
//
//   - (nil, nil): nothing to change (both properties are controlled). The resolver leaves the record alone.
//   - a Resolution with Hierarchies always set; ParentId only when `wof:parent_id` is not controlled; Country only
//     in that case AND when every candidate has the same non-empty `wof:country`. Whenever Country is not set, applying
//     the Resolution sets `wof:country` to `properties.COUNTRY_UNKNOWN`.
//   - an error if the record has no id or placetype, or a candidate cannot be read.
//
// Cost: one reader load per candidate, plus at most one `c.PIP` call (county trimming).
func (s *WhosOnFirstStrategy) Resolve(ctx context.Context, c *Context) (*Resolution, error) {

	if c.Id == 0 {
		return nil, fmt.Errorf("Missing wof:id")
	}

	if c.Placetype == "" {
		return nil, fmt.Errorf("Missing placetype")
	}

	mode := modeFromControlled(c.Body)

	if mode == updateNothing {
		slog.Debug("whosonfirst strategy skipping update due to wof:controlled", "id", c.Id, "placetype", c.Placetype)
		return nil, nil
	}

	if mode == updateHierarchyOnly {
		slog.Debug("whosonfirst strategy updating wof:hierarchy only (wof:parent_id is controlled)", "id", c.Id, "placetype", c.Placetype)
	}

	// candidates[i] is the list of hierarchies of c.Candidates[i]. The SPR returned by PIP does not carry
	// `wof:hierarchy`, so every candidate's full record has to be loaded from c.Reader.
	candidates := make([][]map[string]int64, 0, len(c.Candidates))
	candidate_ids := make([]int64, 0, len(c.Candidates))

	// Track whether all candidates agree on a single non-empty wof:country.
	country := ""
	countries_agree := true

	for _, cand := range c.Candidates {

		cid, err := strconv.ParseInt(cand.Id(), 10, 64)

		if err != nil {
			return nil, fmt.Errorf("Failed to parse ID (%s), %w", cand.Id(), err)
		}

		cand_hierarchies, cand_country, err := s.loadCandidateMeta(ctx, c.Reader, cid)

		if err != nil {
			return nil, err
		}

		slog.Debug("Loaded candidate hierarchy", "id", c.Id, "candidate_id", cid, "placetype", cand.Placetype(), "hierarchies", len(cand_hierarchies), "country", cand_country)

		if cand_country == "" {
			countries_agree = false
		} else if country == "" {
			country = cand_country
		} else if country != cand_country {
			countries_agree = false
		}

		candidate_ids = append(candidate_ids, cid)
		candidates = append(candidates, cand_hierarchies)
	}

	parent_id, hierarchies := BuildWhosOnFirstHierarchies(c.Id, c.Placetype, candidate_ids, candidates)
	reason := fmt.Sprintf("%d candidate(s)", len(candidates))

	slog.Debug("Built hierarchies from candidates", "id", c.Id, "placetype", c.Placetype, "parent_id", parent_id, "hierarchies", len(hierarchies), "candidates", len(candidates))

	// Nothing one step up contains the record, so whatever we found is a more distant ancestor. Python still takes its
	// hierarchies but never makes an ancestor the parent.
	if c.ParentsEvaluated && len(c.Parents) == 0 && len(candidates) > 0 {
		slog.Debug("No direct parent matched; setting wof:parent_id to -1 while keeping ancestor hierarchies", "id", c.Id, "placetype", c.Placetype, "previous_parent_id", parent_id)
		parent_id = PARENT_ID_UNKNOWN
		reason = fmt.Sprintf("%d ancestor candidate(s), no direct parent", len(candidates))
	}

	// Counties are only trimmed when a parent was actually found (Python: `if append and ...`) and the caller
	// supplied a way to run the extra PIP. `trimCounties` does the placetype/count checks itself.
	if s.TrimCounties && c.PIP != nil && len(candidates) > 0 {

		trimmed, err := trimCounties(ctx, c.PIP, c.Body, c.Placetype, hierarchies)

		if err != nil {
			return nil, fmt.Errorf("Failed to trim counties, %w", err)
		}

		if len(trimmed) != len(hierarchies) {
			slog.Debug("Trimmed county hierarchies", "id", c.Id, "placetype", c.Placetype, "before", len(hierarchies), "after", len(trimmed))
			reason += fmt.Sprintf(", trimmed counties (%d -> %d hierarchies)", len(hierarchies), len(trimmed))
		}

		hierarchies = trimmed
	}

	res := &Resolution{
		Hierarchies: hierarchies,
		Reason:      reason,
	}

	if mode == updateBoth {

		res.ParentId = &parent_id

		if len(candidates) > 0 && countries_agree && country != "" {
			slog.Debug("All candidates agree on wof:country", "id", c.Id, "country", country, "candidates", len(candidates))
			res.Country = &country
		} else if len(candidates) > 1 {
			slog.Debug("Candidates do not agree on a single wof:country; leaving unset", "id", c.Id, "candidates", len(candidates))
		}
	}

	return res, nil
}

// trimCounties mirrors the Python special case for localities parented by multiple counties: boroughs, macrohoods
// and neighbourhoods keep only the hierarchies whose `county_id` contains the record (or which have no county).
//
// WHY: a locality like New York City belongs to several counties (parent -4), so a neighbourhood inside it inherits
// one hierarchy per county from the locality. But the neighbourhood is physically inside only one of them, so those
// extra counties are wrong for it and are dropped.
//
// It does nothing (returns 'hierarchies' unchanged) unless ALL of these hold, matching the Python guards:
//
//   - 'placetype' is one of `countyTrimPlacetypes`
//   - there is more than one hierarchy AND they mention more than one distinct, non-zero `county_id`
//   - a PIP for counties returns at least one record (if it finds none we cannot tell what is right, so keep everything)
//
// A hierarchy survives if it has no `county_id` at all, or its `county_id` is one of the counties the PIP found. Note that
// a `county_id` of -1 ("unknown", from the common-ancestor padding) does NOT match any real county and is therefore
// dropped, exactly as in Python. The order of the surviving hierarchies is preserved and the input slice is not modified.
func trimCounties(ctx context.Context, pip PointInPolygonFunc, body []byte, placetype string, hierarchies []map[string]int64) ([]map[string]int64, error) {

	if !slices.Contains(countyTrimPlacetypes, placetype) || len(hierarchies) < 2 {
		return hierarchies, nil
	}

	// Distinct, truthy county IDs (Python: `if c and not c in counties`).
	counties := make([]int64, 0)

	for _, h := range hierarchies {

		c, ok := h["county_id"]

		if ok && c != 0 && !slices.Contains(counties, c) {
			counties = append(counties, c)
		}
	}

	if len(counties) < 2 {
		return hierarchies, nil
	}

	// This is the only extra I/O: a single-placetype PIP using the record's own centroid.
	possible, err := pip(ctx, body, "county")

	if err != nil {
		return nil, err
	}

	if len(possible) == 0 {
		return hierarchies, nil
	}

	// IDs of the counties that really contain the record.
	valid := make([]int64, 0, len(possible))

	for _, p := range possible {

		id, err := strconv.ParseInt(p.Id(), 10, 64)

		if err != nil {
			return nil, fmt.Errorf("Failed to parse ID (%s), %w", p.Id(), err)
		}

		valid = append(valid, id)
	}

	trimmed := make([]map[string]int64, 0, len(hierarchies))

	for _, h := range hierarchies {

		c, ok := h["county_id"]

		if !ok || slices.Contains(valid, c) {
			trimmed = append(trimmed, h)
		}
	}

	return trimmed, nil
}

// BuildWhosOnFirstHierarchies is the pure part of `WhosOnFirstStrategy.Resolve`. 'id' and 'placetype' are those of the
// record being updated, 'candidate_ids' are the IDs of the point-in-polygon candidates and 'candidates' are their
// `wof:hierarchy` values (in the same order). It returns the `wof:parent_id` and `wof:hierarchy` to assign. Inputs are not modified.
//
// This is the heart of the port and has no I/O, so it is the easiest place to test the rules. Worked example, a
// neighbourhood (id 100) with two locality candidates that each have one hierarchy:
//
//	candidates = [ [{"locality_id":7,"country_id":1}],  [{"locality_id":8,"country_id":1}] ]
//
//	-> hierarchy: [ {"locality_id":7,"country_id":1,"neighbourhood_id":100,"region_id":-1, ...},
//	                {"locality_id":8,"country_id":1,"neighbourhood_id":100,"region_id":-1, ...} ]
//	-> parent_id: -1   (neighbourhood is not in ambiguousThree/Four; a "venue" would be -3, a "locality" -4)
//
// The steps, in order (Python: `append_possible_hierarchies` then the tail of `append_parent_and_hierarchy`):
//
//  1. Flatten: copy every candidate hierarchy, adding `{placetype}_id: id` so the record appears in each.
//  2. Choose parent_id: exactly one candidate -> that candidate's ID; several -> -3/-4/-1 by placetype; none -> -1.
//  3. Pad: add `{ancestor}_id: -1` for any "common" ancestor placetype missing from a hierarchy.
//  4. Guarantee non-empty: with no hierarchies at all, create one holding only the record itself (plus -1 padding).
func BuildWhosOnFirstHierarchies(id int64, placetype string, candidate_ids []int64, candidates [][]map[string]int64) (int64, []map[string]int64) {

	// e.g. "neighbourhood_id"
	pt_key := placetype + "_id"
	hierarchies := make([]map[string]int64, 0)

	// Step 1: flatten. A candidate with several hierarchies contributes several entries; a candidate with none contributes none.
	for _, hs := range candidates {

		for _, h := range hs {

			// Copy so the caller's (possibly shared) maps are never modified; Python mutates in place.
			c := make(map[string]int64, len(h)+1)

			for k, v := range h {
				c[k] = v
			}

			c[pt_key] = id
			hierarchies = append(hierarchies, c)
		}
	}

	// Step 2: parent_id. The default (-1) covers "no candidates" and "several candidates of an unambiguous placetype".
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

	// Step 3: ensure common ancestors are always present. 'common' is e.g. ["country_id", "region_id", ...]. If the
	// placetype is unknown to the placetypes package it stays empty and no padding is done.

	var common []string

	if pt, err := placetypes.GetPlacetypeByName(placetype); err == nil {

		for _, a := range placetypes.AncestorsForRoles(pt, []string{"common"}) {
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

	// Step 4: a record is always in its own hierarchy, even when no parent was found.

	if len(hierarchies) == 0 {

		h := map[string]int64{pt_key: id}

		for _, k := range common {
			h[k] = -1
		}

		hierarchies = append(hierarchies, h)
	}

	return parent_id, hierarchies
}
