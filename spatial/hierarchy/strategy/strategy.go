package strategy

import (
	"context"
	"fmt"

	"github.com/aaronland/go-roster/v2"
	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// ============================================================================================================
// TL;DR
// ============================================================================================================
//
// A `Strategy` answers one question: "given this record and the places that contain it, what should its
// `wof:parent_id` and `wof:hierarchy` be?". Everything else (finding the centroid, running point-in-polygon,
// writing the properties back, working out whether anything changed) is done by the resolver in the parent
// package. To use different rules, implement `Strategy` (or wrap a function in `StrategyFunc`):
//
//	resolver.ResolveAndUpdate(ctx, inputs, strategy, body)
//
// Strategies are also registered by URI scheme so that command line tools can choose one with a flag:
//
//	s, _ := strategy.NewStrategy(ctx, "whosonfirst://?trim-counties=true")
//
// Built in: "whosonfirst://" (the default, a port of the original py-whosonfirst-hierarchy Python rules), "first://", "forgiving://" and "single://".
//
// Data flow:
//
//	body ──► resolver ──► PIP ──► Context{Parents, Candidates, ...} ──► Strategy.Resolve ──► *Resolution
//	                                                                                              │
//	      updated body  ◄── export.AssignPropertiesIfChanged ◄── Resolution.Assignments() ◄───────┘

// SkipChecker is optionally implemented by a Strategy that can tell the resolver
// to skip point-in-polygon queries entirely for a record.
type SkipChecker interface {
	// ShouldSkip reports whether the record in body should be left alone without running any queries.
	ShouldSkip(body []byte) bool
}

// A strategy never touches the record: it only returns a description of what should change.

// DefaultStrategyURI is the URI of the strategy to use when none is specified.
const DefaultStrategyURI string = "whosonfirst://"

const (
	// PARENT_ID_UNKNOWN is the `wof:parent_id` value for records with no parent. It is also the default when there
	// are several candidates but the placetype is not one known to be ambiguous (the hierarchies are still merged).
	PARENT_ID_UNKNOWN int64 = -1
	// PARENT_ID_AMBIGUOUS_THREE is the `wof:parent_id` for places that might have multiple parents (for example neighbourhoods in more than one locality).
	// See https://github.com/whosonfirst/py-mapzen-whosonfirst-hierarchy/issues/1
	PARENT_ID_AMBIGUOUS_THREE int64 = -3
	// PARENT_ID_AMBIGUOUS_FOUR is the `wof:parent_id` for localities with multiple parents (for example New York City and its counties).
	PARENT_ID_AMBIGUOUS_FOUR int64 = -4
)

// PointInPolygonFunc returns the records of a single 'placetype' (no ancestor walking) that contain the centroid of 'body'.
// It lets a strategy ask the spatial database a follow-up question without importing the resolver (which imports this
// package). `hierarchy.PointInPolygonHierarchyResolver.PointInPolygonFunc` returns one wired to a real database.
type PointInPolygonFunc func(ctx context.Context, body []byte, placetype string) ([]spr.StandardPlacesResult, error)

// Context is everything the resolver knows about the record being resolved. A strategy should treat it as read-only.
type Context struct {
	// Id is the `wof:id` of the record being resolved (NOT of a candidate). It is 0 if the record has none.
	Id int64
	// Placetype is the placetype of the record being resolved. It is empty if the record has none.
	Placetype string
	// Body is the full GeoJSON Feature of the record being resolved.
	Body []byte
	// Parents are the point-in-polygon hits for the DIRECT parent placetypes of Placetype (one step up, tried in the
	// order the placetype specification prefers, stopping at the first placetype with any hits). It is only meaningful
	// if ParentsEvaluated is true.
	Parents []spr.StandardPlacesResult
	// ParentsEvaluated is true if the resolver looked for direct parents. If it is false (placetype filtering is disabled,
	// or the Context was built by hand) Parents is empty because nobody asked, not because nothing was found.
	ParentsEvaluated bool
	// Candidates are all the places that contain the record, nearest placetype first. If direct parents were found these
	// are those parents; otherwise they are the hits from the first ancestor placetype that had any. Empty if nothing contains the record.
	Candidates []spr.StandardPlacesResult
	// Reader can read any record returned in Parents and Candidates (SPRs do not carry `wof:hierarchy`).
	Reader reader.Reader
	// PIP runs a point-in-polygon query for a single placetype using the centroid of Body. It may be nil.
	PIP PointInPolygonFunc
}

// Resolution is what a strategy decided. A nil field means "leave that property alone", except for Country (see below).
// A nil *Resolution means the record is not changed at all; any other Resolution, even an empty one, assigns `wof:country`.
type Resolution struct {
	// ParentId is the new `wof:parent_id`. Use the PARENT_ID_* constants for "unknown" and "ambiguous".
	ParentId *int64
	// Hierarchies are the new `wof:hierarchy` value, one map of `{placetype}_id` to ID per hierarchy.
	Hierarchies []map[string]int64
	// Country is the new `wof:country`. If nil, `wof:country` is set to `properties.COUNTRY_UNKNOWN`, replacing any
	// existing value.
	Country *string
	// Properties are any other properties to assign, keyed by GeoJSON path (for example "properties.wof:repo").
	// They are applied last and win over the fields above.
	Properties map[string]any
	// Reason is a short human-readable explanation of the decision, for logs and debugging. It is never written to the record.
	Reason string
}

// Assignments converts 'r' in to the map of GeoJSON property paths to values that `export.AssignPropertiesIfChanged`
// expects. It returns nil if 'r' is nil; otherwise the map always includes `properties.wof:country`.
func (r *Resolution) Assignments() map[string]any {

	if r == nil {
		return nil
	}

	to_assign := make(map[string]any)

	if r.ParentId != nil {
		to_assign["properties.wof:parent_id"] = *r.ParentId
	}

	if r.Hierarchies != nil {
		to_assign["properties.wof:hierarchy"] = r.Hierarchies
	}

	if r.Country != nil {
		to_assign["properties.wof:country"] = *r.Country
	} else {

		// In principle we could try to derive a unique country_id from hierarchies
		// and assign the country code from that. However, we don't have a reader to
		// do so which means the alternative is to embed a fixed lookup table. Which...
		// maybe? Until then, assign COUNTRY_UNKNOWN.
		
		to_assign["properties.wof:country"] = properties.COUNTRY_UNKNOWN
	}

	for k, v := range r.Properties {
		to_assign[k] = v
	}

	if len(to_assign) == 0 {
		return nil
	}

	return to_assign
}

// Strategy chooses a parent and hierarchies for a record. Implementations must be safe for concurrent use.
type Strategy interface {
	// Resolve returns the changes to make to the record described by 'c'. Return (nil, nil) to leave it alone and an
	// error to abort (the resolver does not recover; the whole operation fails).
	Resolve(ctx context.Context, c *Context) (*Resolution, error)
}

// StrategyFunc is an adapter that lets an ordinary function be used as a `Strategy`.
type StrategyFunc func(ctx context.Context, c *Context) (*Resolution, error)

// Resolve calls 'fn(ctx, c)'.
func (fn StrategyFunc) Resolve(ctx context.Context, c *Context) (*Resolution, error) {
	return fn(ctx, c)
}

// registry maps URI schemes to Strategy initialization functions.
var registry = roster.NewRegistry[Strategy]()

// StrategyInitializationFunc is a function used to create a Strategy from a URI.
type StrategyInitializationFunc = roster.Factory[Strategy]

func MustRegisterStrategy(ctx context.Context, scheme string, fn StrategyInitializationFunc) {

	err := RegisterStrategy(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterStrategy registers 'scheme' (for example "whosonfirst") so that `NewStrategy` can create strategies from
// URIs of the form "scheme://?options". Custom strategies normally call this from an `init` function.
func RegisterStrategy(ctx context.Context, scheme string, fn StrategyInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewStrategy creates the Strategy that is registered for the scheme of 'uri'.
func NewStrategy(ctx context.Context, uri string) (Strategy, error) {

	s, err := registry.New(ctx, uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to create strategy for '%s', %w", uri, err)
	}

	return s, nil
}

// StrategySchemes returns the registered strategy schemes, in the form "scheme://", sorted.
func StrategySchemes() []string {
	return registry.Schemes(context.Background())
}
