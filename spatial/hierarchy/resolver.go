package hierarchy

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/geojson"
	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/filter"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/geo"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy/strategy"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// PointInPolygonHierarchyResolverOptions defines options for creating a new PointInPolygonHierarchyResolver.
type PointInPolygonHierarchyResolverOptions struct {
	// Database is the `database.SpatialDatabase` instance used to perform point-in-polygon requests.
	Database database.SpatialDatabase
	// PlacetypesDefinition is an optional `go-whosonfirst-placetypes.Definition` instance used to resolve custom or bespoke placetypes.
	PlacetypesDefinition placetypes.Definition
	// SkipPlacetypeFilter is an optional boolean flag to signal whether or not point-in-polygon operations should be performed using
	// the list of known ancestors for a given placetype. If you are using a custom placetypes definition (see whosonfirst/go-whosonfirst-placetypes)
	// and do not enable this flag you will need to manually re-assign the `wof:placetype` property of each record being ingested in to your spatial
	// database to take the form of "{CUSTOM_PLACETYPE}#{CUSTOM_PLACETYPE_DEFINITION_URI}". This is necessary because by the time placetype filtering
	// occurs the code is working with `whosonfirst/go-whosonfirst-spr.StandardPlacesResult` instances which only have access to a generic `Placetype`
	// method. There is no guarantee that changing the default value of the `wof:placetype` property will not have unintended consequences so it might
	// be easiest just to enable this flag and deal with placetype filtering in a custom `strategy.Strategy`. Default is false.
	SkipPlacetypeFilter bool
	// Roles is an optional list of Who's On First placetype roles used to derive ancestors during point-in-polygon operations.
	// If missing (or zero length) then all possible roles will be assumed.
	Roles []string
}

// PointInPolygonHierarchyResolver provides methods for constructing a hierarchy of ancestors
// for a given point, following rules established by the Who's On First project.
type PointInPolygonHierarchyResolver struct {
	// Database is the `database.SpatialDatabase` instance used to perform point-in-polygon requests.
	Database database.SpatialDatabase
	// PlacetypesDefinition is an optional `go-whosonfirst-placetypes.Definition` instance used to resolve custom or bespoke placetypes.
	PlacetypesDefinition placetypes.Definition
	// reader is the `reader.Reader` instance used to retrieve ancestor records. By default it is the same as `Database` but can be assigned
	// explicitly using the `SetReader` method.
	reader reader.Reader
	// skip_placetype_filter is an optional boolean flag to signal whether or not point-in-polygon operations should be performed using
	// the list of known ancestors for a given placetype. Default is false.
	skip_placetype_filter bool
	// roles is an optional list of Who's On First placetype roles used to derive ancestors during point-in-polygon operations.
	// If missing (or zero length) then all possible roles will be assumed.
	roles []string
}

// NewPointInPolygonHierarchyResolver returns a `PointInPolygonHierarchyResolver` instance configured by 'opts'.
// `opts.Database` is used to perform point-in-polygon operations and, unless changed with `SetReader`, to read ancestor records.
// If `opts.PlacetypesDefinition` is nil the "whosonfirst://" definition is used.
func NewPointInPolygonHierarchyResolver(ctx context.Context, opts *PointInPolygonHierarchyResolverOptions) (*PointInPolygonHierarchyResolver, error) {

	var pt_def placetypes.Definition

	roles := placetypes.AllRoles()

	if len(opts.Roles) > 0 {
		roles = opts.Roles
	}

	if opts.PlacetypesDefinition == nil {

		def, err := placetypes.NewDefinition(ctx, "whosonfirst://")

		if err != nil {
			return nil, fmt.Errorf("Failed to create whosonfirst:// placetypes definition, %w", err)
		}

		pt_def = def

	} else {

		pt_def = opts.PlacetypesDefinition
	}

	t := &PointInPolygonHierarchyResolver{
		Database:              opts.Database,
		PlacetypesDefinition:  pt_def,
		reader:                opts.Database,
		skip_placetype_filter: opts.SkipPlacetypeFilter,
		roles:                 roles,
	}

	return t, nil
}

// SetReader assigns 'r' as the internal `reader.Reader` instance used to retrieve ancestor records when resolving a hierarchy.
func (t *PointInPolygonHierarchyResolver) SetReader(r reader.Reader) {
	t.reader = r
}

// ResolveHierarchy decides what the `wof:parent_id` and `wof:hierarchy` (and related) properties of 'body' should be, without
// changing 'body'. Steps:
//
//  1. Derive a centroid for 'body' and run point-in-polygon for the direct parents of its placetype, then, if nothing
//     matched, for its further ancestors ('inputs' are applied as query filters; see `PointInPolygonContext`).
//  2. Hand the results to 'strategy', which makes every decision.
//
// A nil Resolution (with a nil error) means the strategy chose to leave the record alone. Use `ResolveAndUpdate` to also
// apply the result to the record.
func (t *PointInPolygonHierarchyResolver) ResolveHierarchy(ctx context.Context, inputs *filter.SPRInputs, s strategy.Strategy, body []byte) (*strategy.Resolution, error) {

	checker, ok := s.(strategy.SkipChecker)

	if ok && checker.ShouldSkip(body) {
		id := gjson.GetBytes(body, "properties.wof:id").Int()
		pt_prop := t.PlacetypesDefinition.Property()
		pt_val := gjson.GetBytes(body, fmt.Sprintf("properties.%s", pt_prop)).String()
		slog.Debug("Strategy skipped record before point-in-polygon", "id", id, "placetype", pt_val)
		return nil, nil
	}

	inputs_filter, ok := s.(strategy.InputsFilter)

	if ok {
		inputs = inputs_filter.FilterInputs(inputs)
	}

	c, err := t.PointInPolygonContext(ctx, inputs, body)

	if err != nil {
		return nil, fmt.Errorf("Failed to perform point in polygon operation, %w", err)
	}

	res, err := s.Resolve(ctx, c)

	if err != nil {
		return nil, fmt.Errorf("Strategy failed, %w", err)
	}

	if res != nil {
		slog.Debug("Resolved hierarchy", "id", c.Id, "placetype", c.Placetype, "reason", res.Reason)
	} else {
		slog.Debug("Strategy left record unchanged", "id", c.Id, "placetype", c.Placetype)
	}

	return res, nil
}

// ResolveAndUpdate calls `ResolveHierarchy` and assigns the resulting properties to 'body'. It returns whether anything
// actually changed and the (possibly) updated body. If the strategy leaves the record alone, 'body' is returned as is.
func (t *PointInPolygonHierarchyResolver) ResolveAndUpdate(ctx context.Context, inputs *filter.SPRInputs, s strategy.Strategy, body []byte) (bool, []byte, error) {

	res, err := t.ResolveHierarchy(ctx, inputs, s, body)

	if err != nil {
		return false, nil, err
	}

	to_assign := res.Assignments()

	if to_assign == nil {
		return false, body, nil
	}

	has_changed, body, err := export.AssignPropertiesIfChanged(ctx, body, to_assign)

	if err != nil {
		return false, nil, fmt.Errorf("Failed to assign properties, %w", err)
	}

	return has_changed, body, nil
}

// PointInPolygon will perform a point-in-polygon (reverse geocoding) operation for the centroid of 'body' using 'inputs' as query filters.
// The record's placetype property is required; see `PointInPolygonWithPoint` for how it is used.
// This is known to not work as expected if the `wof:placetype` property is "custom". There needs to be a way to a) retrieve placetypes
// using a custom `WOFPlacetypeSpecification` and b) specify an alternate property to retrieve placetypes from if `wof:placetype=custom`.
func (t *PointInPolygonHierarchyResolver) PointInPolygon(ctx context.Context, inputs *filter.SPRInputs, body []byte) ([]spr.StandardPlacesResult, error) {

	id_rsp := gjson.GetBytes(body, "properties.wof:id")
	name_rsp := gjson.GetBytes(body, "properties.wof:name")
	id := id_rsp.String()
	name := name_rsp.String()

	logger := slog.Default()
	logger = logger.With("id", id)
	logger = logger.With("name", name)

	t1 := time.Now()

	defer func() {
		logger.Debug("Time to PIP", "final", time.Since(t1))
	}()

	centroid, err := t.PointInPolygonCentroid(ctx, body)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive centroid, %w", err)
	}

	lon := centroid.X()
	lat := centroid.Y()

	logger = logger.With("latitude", lat)
	logger = logger.With("longitude", lon)

	coord, err := geo.NewCoordinate(lon, lat)

	if err != nil {
		return nil, fmt.Errorf("Failed to create new coordinate, %w", err)
	}

	pt_def := t.PlacetypesDefinition
	pt_prop := pt_def.Property()

	pt_path := fmt.Sprintf("properties.%s", pt_prop)

	pt_rsp := gjson.GetBytes(body, pt_path)

	if !pt_rsp.Exists() {
		return nil, fmt.Errorf("Missing %s property", pt_path)
	}

	pt_str := pt_rsp.String()

	return t.PointInPolygonWithPoint(ctx, inputs, coord, pt_str)
}

// PointInPolygonWithPoint will perform a point-in-polygon (reverse geocoding) operation for 'coord' using 'inputs' as query filters.
// Results are those of the first ancestor placetype of 'pt_str' (for the resolver's roles) with any matches. With `SkipPlacetypeFilter`
// 'pt_str' is ignored and all matches are returned. 'inputs' (which may be nil) is not modified.
// This is known to not work as expected if the `wof:placetype` property is "custom". There needs to be a way to a) retrieve placetypes
// using a custom `WOFPlacetypeSpecification` and b) specify an alternate property to retrieve placetypes from if `wof:placetype=custom`.
func (t *PointInPolygonHierarchyResolver) PointInPolygonWithPoint(ctx context.Context, inputs *filter.SPRInputs, coord *orb.Point, pt_str string) ([]spr.StandardPlacesResult, error) {

	logger := slog.Default()
	logger = logger.With("point", coord)

	if t.skip_placetype_filter {

		spr_filter, err := filter.NewSPRFilterFromInputs(queryInputs(inputs))

		if err != nil {
			return nil, fmt.Errorf("Failed to create SPR filter from input, %v", err)
		}

		logger.Debug("Perform point in polygon with no placetype filter")

		rsp, err := t.Database.PointInPolygon(ctx, coord, spr_filter)

		if err != nil {
			return nil, fmt.Errorf("Failed to point in polygon for %v, %v", coord, err)
		}

		// This should never happen...

		if rsp == nil {
			logger.Warn("Failed to point in polygon with empty response, returning nil")
			return nil, fmt.Errorf("Failed to point in polygon for %v, null response", coord)
		}

		possible := currentResults(inputs, rsp.Results())

		logger.Debug("Return unfiltered-by-placetype results", "count", len(possible))
		return possible, nil
	}

	pt_def := t.PlacetypesDefinition
	pt_spec := pt_def.Specification()

	pt, err := pt_spec.GetPlacetypeByName(pt_str)

	if err != nil {
		return nil, fmt.Errorf("Failed to create new placetype for '%s', %v", pt_str, err)
	}

	logger = logger.With("placetype", pt_str)

	// Start PIP-ing the list of ancestors - stop at the first match

	ancestors := pt_spec.AncestorsForRoles(pt, t.roles)

	possible, err := t.pointInPolygonFirstHit(ctx, inputs, coord, ancestors)

	if err != nil {
		return nil, err
	}

	logger.Debug("Return possible candidates", "count", len(possible))
	return possible, nil
}

// pointInPolygonFirstHit runs a single point-in-polygon query across all placetypes in 'pts', then returns the results
// for the first placetype in 'pts' (in preference order) that matched any record (nil if none do).
// 'inputs' (which may be nil) is copied, never modified.
func (t *PointInPolygonHierarchyResolver) pointInPolygonFirstHit(ctx context.Context, inputs *filter.SPRInputs, coord *orb.Point, pts []*placetypes.WOFPlacetype) ([]spr.StandardPlacesResult, error) {

	if len(pts) == 0 {
		return nil, nil
	}

	logger := slog.Default()
	logger = logger.With("point", coord)

	pt_uri := t.PlacetypesDefinition.URI()
	pt_names := make([]string, 0, len(pts))

	for _, a := range pts {
		pt_name := fmt.Sprintf("%s#%s", a.Name, pt_uri)
		pt_names = append(pt_names, pt_name)
	}

	pt_inputs := queryInputs(inputs)
	pt_inputs.Placetypes = pt_names

	spr_filter, err := filter.NewSPRFilterFromInputs(pt_inputs)

	if err != nil {
		return nil, fmt.Errorf("Failed to create SPR filter from input, %v", err)
	}

	logger.Debug("Perform single-pass point in polygon with placetype filter", "placetypes", len(pt_names))

	t2 := time.Now()

	rsp, err := t.Database.PointInPolygon(ctx, coord, spr_filter)

	if err != nil {
		return nil, fmt.Errorf("Failed to point in polygon for %v, %v", coord, err)
	}

	if rsp == nil {
		return nil, fmt.Errorf("Failed to point in polygon for %v, null response", coord)
	}

	results := currentResults(inputs, rsp.Results())
	logger.Debug("Single-pass point in polygon results", "count", len(results), "elapsed", time.Since(t2))

	if len(results) == 0 {
		return nil, nil
	}

	by_pt := make(map[string][]spr.StandardPlacesResult)

	for _, r := range results {
		name := r.Placetype()
		by_pt[name] = append(by_pt[name], r)
	}

	for _, a := range pts {
		matched := by_pt[a.Name]
		if len(matched) > 0 {
			logger.Debug("Selected first matching placetype", "placetype", a.Name, "count", len(matched))
			return matched, nil
		}
	}

	return nil, nil
}

// queryInputs returns the filter inputs for a point-in-polygon query: a shallow copy of 'inputs' (which may be nil, and
// is often shared across records) that excludes deprecated and superseded records unless the caller set `IsDeprecated`
// or `IsSuperseded`. This has to happen in the resolver, not in a strategy, so that such a record can't stop the search
// before a valid ancestor. Records which are not current are removed afterwards by `currentResults`.
func queryInputs(inputs *filter.SPRInputs) *filter.SPRInputs {

	q := filter.SPRInputs{}

	if inputs != nil {
		q = *inputs
	}

	if len(q.IsDeprecated) == 0 {
		q.IsDeprecated = []int64{0, -1}
	}

	if len(q.IsSuperseded) == 0 {
		q.IsSuperseded = []int64{0, -1}
	}

	return &q
}

// currentResults removes records which are not current from 'results', unless the caller set `IsCurrent`. Deprecated and
// superseded records are kept since they only get this far if the caller asked for them, and they are rarely current.
func currentResults(inputs *filter.SPRInputs, results []spr.StandardPlacesResult) []spr.StandardPlacesResult {

	if inputs != nil && len(inputs.IsCurrent) > 0 {
		return results
	}

	current := make([]spr.StandardPlacesResult, 0, len(results))

	for _, r := range results {

		if r.IsCurrent().Flag() == 0 && !r.IsDeprecated().IsTrue() && !r.IsSuperseded().IsTrue() {
			continue
		}

		current = append(current, r)
	}

	return current
}

// PointInPolygonContext builds the `strategy.Context` for 'body': the record's identity plus the point-in-polygon results
// that strategies choose from. It is what `ResolveHierarchy` hands to a strategy; it is exported so that custom code can
// inspect, or reuse, the same inputs.
//
// Unless the resolver was created with `SkipPlacetypeFilter` the lookup has two stages, mirroring the Python code:
//
//  1. DIRECT PARENTS: the placetypes one step above the record's (`placetypes.ParentsForRoles`, in the specification's order
//     of preference). The first placetype with any hits wins and its hits become both `Parents` and `Candidates`.
//  2. ANCESTORS: only if stage 1 found nothing, the remaining further-up placetypes (`AncestorsForRoles`, nearest first;
//     again the first with hits wins). Those hits are `Candidates` only and `Parents` is left empty.
//
// `ParentsEvaluated` is true after either stage. With `SkipPlacetypeFilter` there is a single unfiltered query, `Parents`
// is empty and `ParentsEvaluated` is false. 'inputs' (which may be nil) is copied, never modified.
func (t *PointInPolygonHierarchyResolver) PointInPolygonContext(ctx context.Context, inputs *filter.SPRInputs, body []byte) (*strategy.Context, error) {

	centroid, err := t.PointInPolygonCentroid(ctx, body)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive centroid, %w", err)
	}

	coord, err := geo.NewCoordinate(centroid.X(), centroid.Y())

	if err != nil {
		return nil, fmt.Errorf("Failed to create new coordinate, %w", err)
	}

	pt_def := t.PlacetypesDefinition

	c := &strategy.Context{
		Id:        gjson.GetBytes(body, "properties.wof:id").Int(),
		Placetype: gjson.GetBytes(body, fmt.Sprintf("properties.%s", pt_def.Property())).String(),
		Body:      body,
		Reader:    t.reader,
		PIP:       t.PointInPolygonFunc(inputs),
	}

	if t.skip_placetype_filter {

		slog.Debug("SkipPlacetypeFilter enabled; running unfiltered point-in-polygon", "id", c.Id, "placetype", c.Placetype, "latitude", coord.Y(), "longitude", coord.X())

		possible, err := t.PointInPolygonWithPoint(ctx, inputs, coord, "")

		if err != nil {
			return nil, err
		}

		c.Candidates = possible
		slog.Debug("Unfiltered point-in-polygon completed", "id", c.Id, "candidates", len(possible))
		return c, nil
	}

	if c.Placetype == "" {
		return nil, fmt.Errorf("Missing properties.%s property", pt_def.Property())
	}

	pt_spec := pt_def.Specification()

	pt, err := pt_spec.GetPlacetypeByName(c.Placetype)

	if err != nil {
		return nil, fmt.Errorf("Failed to create new placetype for '%s', %w", c.Placetype, err)
	}

	parent_pts := pt_spec.ParentsForRoles(pt, t.roles)

	slog.Debug("Stage 1: checking direct parent placetypes", "id", c.Id, "placetype", c.Placetype, "parent_placetypes", len(parent_pts))

	parents, err := t.pointInPolygonFirstHit(ctx, inputs, coord, parent_pts)

	if err != nil {
		return nil, err
	}

	c.ParentsEvaluated = true

	if len(parents) > 0 {
		slog.Debug("Stage 1 matched direct parent candidates", "id", c.Id, "placetype", c.Placetype, "count", len(parents))
		c.Parents = parents
		c.Candidates = parents
		return c, nil
	}

	slog.Debug("Stage 1 found no direct parents; falling back to stage 2 ancestors", "id", c.Id, "placetype", c.Placetype)

	// Don't repeat the queries that stage 1 already ran.

	ancestor_pts := make([]*placetypes.WOFPlacetype, 0)

	for _, a := range pt_spec.AncestorsForRoles(pt, t.roles) {

		is_parent := slices.ContainsFunc(parent_pts, func(p *placetypes.WOFPlacetype) bool {
			return p.Id == a.Id
		})

		if !is_parent {
			ancestor_pts = append(ancestor_pts, a)
		}
	}

	candidates, err := t.pointInPolygonFirstHit(ctx, inputs, coord, ancestor_pts)

	if err != nil {
		return nil, err
	}

	slog.Debug("Stage 2 ancestor lookup completed", "id", c.Id, "placetype", c.Placetype, "count", len(candidates))

	c.Candidates = candidates
	return c, nil
}

// PointInPolygonForPlacetype performs a point-in-polygon operation for the centroid of 'body' using 'inputs' as query filters
// and restricted to records of exactly 'placetype' (ancestors are not walked). 'inputs' is not modified.
//
// Contrast with `PointInPolygon`/`PointInPolygonWithPoint`, which take the record's placetype and then walk UP its ancestors,
// stopping at the first placetype that has any hits. This method asks one precise question ("which counties contain this
// record?") and is what the "whosonfirst://" strategy uses (through `strategy.Context.PIP`) to trim counties. Unlike those methods it ignores
// `SkipPlacetypeFilter` and the configured roles: the placetype is always applied.
//
// 'placetype' is a bare name such as "county"; this method appends "#{placetypes definition URI}" as the rest of the
// package does. A nil 'inputs' means no extra filters. An empty (non-nil, nil-error) result means nothing contains the point.
func (t *PointInPolygonHierarchyResolver) PointInPolygonForPlacetype(ctx context.Context, inputs *filter.SPRInputs, body []byte, placetype string) ([]spr.StandardPlacesResult, error) {

	centroid, err := t.PointInPolygonCentroid(ctx, body)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive centroid, %w", err)
	}

	coord, err := geo.NewCoordinate(centroid.X(), centroid.Y())

	if err != nil {
		return nil, fmt.Errorf("Failed to create new coordinate, %w", err)
	}

	pt_inputs := queryInputs(inputs)
	pt_inputs.Placetypes = []string{fmt.Sprintf("%s#%s", placetype, t.PlacetypesDefinition.URI())}

	spr_filter, err := filter.NewSPRFilterFromInputs(pt_inputs)

	if err != nil {
		return nil, fmt.Errorf("Failed to create SPR filter from input, %w", err)
	}

	rsp, err := t.Database.PointInPolygon(ctx, coord, spr_filter)

	if err != nil {
		return nil, fmt.Errorf("Failed to point in polygon for %v, %w", coord, err)
	}

	if rsp == nil {
		return nil, fmt.Errorf("Failed to point in polygon for %v, null response", coord)
	}

	return currentResults(inputs, rsp.Results()), nil
}

// PointInPolygonFunc returns a `strategy.PointInPolygonFunc` that uses 'inputs' as query filters. It is a thin adapter over
// `PointInPolygonForPlacetype` and is what `PointInPolygonContext` puts in `strategy.Context.PIP`; it is exported for
// code that calls a strategy directly, outside the resolver.
func (t *PointInPolygonHierarchyResolver) PointInPolygonFunc(inputs *filter.SPRInputs) strategy.PointInPolygonFunc {

	return func(ctx context.Context, body []byte, placetype string) ([]spr.StandardPlacesResult, error) {
		return t.PointInPolygonForPlacetype(ctx, inputs, body, placetype)
	}
}

// PointInPolygonCentroid derives an *orb.Point (or "centroid") to use for point-in-polygon operations. The first of the
// "reversegeo", "lbl" or "mps" latitude and longitude property pairs is used if present. Otherwise it is the point itself,
// the center of a MultiPoint's bounding box or, for (Multi)Polygons, the point from `geo.FindInnerPoint` (falling back to
// the bounding box center). Other geometry types, or a missing geometry without any of those properties, are an error.
func (t *PointInPolygonHierarchyResolver) PointInPolygonCentroid(ctx context.Context, body []byte) (*orb.Point, error) {

	f, err := geojson.UnmarshalFeature(body)

	if err != nil {
		return nil, fmt.Errorf("Failed to unmarshal featur body, %w", err)
	}

	// First see whether there are exsiting reverse-geocoding properties
	// that we can use

	props := f.Properties

	to_try := []string{
		"reversegeo",
		"lbl",
		"mps",
	}

	for _, prefix := range to_try {

		key_lat := fmt.Sprintf("%s:latitude", prefix)
		key_lon := fmt.Sprintf("%s:longitude", prefix)

		lat, ok_lat := props[key_lat].(float64)
		lon, ok_lon := props[key_lon].(float64)

		if !ok_lat || !ok_lon {
			continue
		}

		// orb points are (x, y) == (longitude, latitude)
		pt := &orb.Point{
			lon,
			lat,
		}

		return pt, nil
	}

	// Next see what kind of feature we are working with

	var candidate *geojson.Feature

	// `"geometry": null` is valid GeoJSON but leaves nothing to derive a centroid from
	if f.Geometry == nil {
		return nil, fmt.Errorf("Feature has no geometry")
	}

	geojson_type := f.Geometry.GeoJSONType()

	switch geojson_type {
	case "Point":
		candidate = f
	case "MultiPoint":

		// not at all clear this is the best way to deal with things
		// (20210204/thisisaaronland)

		bound := f.Geometry.Bound()
		pt := bound.Center()

		candidate = geojson.NewFeature(pt)

	case "Polygon", "MultiPolygon":

		pt, ok := geo.FindInnerPoint(f.Geometry)

		if !ok {

			bound := f.Geometry.Bound()
			pt = bound.Center()
		}

		candidate = geojson.NewFeature(pt)

	default:
		return nil, fmt.Errorf("Unsupported type '%v'", geojson_type)
	}

	pt := candidate.Geometry.(orb.Point)
	return &pt, nil
}
