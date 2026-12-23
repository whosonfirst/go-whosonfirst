package spelunker

import (
	"context"
	"time"

	"github.com/aaronland/go-pagination"
	"github.com/aaronland/go-roster/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// registry maps URI schemes to Spelunker initialization functions.
var registry = roster.NewRegistry[Spelunker]()

// SpelunkerInitializationFunc is a function defined by individual spelunker packages and used to create
// an instance of that spelunker.
type SpelunkerInitializationFunc = roster.Factory[Spelunker]

// Spelunker is an interface for reading and querying Who's On First style data from an "index" (a database or queryable datafile).
type Spelunker interface {

	// GetRecordForId retrieves properties (or more specifically the "document") for a given ID.
	GetRecordForId(context.Context, int64, *uri.URIArgs) ([]byte, error)
	// GetSPRForId retrieves the `spr.StandardPlacesResult` instance for a given ID.
	GetSPRForId(context.Context, int64, *uri.URIArgs) (spr.StandardPlacesResult, error)
	// GetFeatureForId retrieves the GeoJSON Feature record for a given ID.
	GetFeatureForId(context.Context, int64, *uri.URIArgs) ([]byte, error)

	// GetDescendants retrieves all the Who's On First records that are a descendant of a specific Who's On First ID.
	GetDescendants(context.Context, pagination.Options, int64, []Filter) (spr.StandardPlacesResults, pagination.Results, error)
	// GetDescendantsFaceted retrieves faceted properties for records that are a descendant of a specific Who's On First ID.
	GetDescendantsFaceted(context.Context, int64, []Filter, []*Facet) ([]*Faceting, error)
	// CountDescendants returns the total number of Who's On First records that are a descendant of a specific Who's On First ID.
	CountDescendants(context.Context, int64) (int64, error)

	// Search retrieves all the Who's On First records that match a search criteria.
	Search(context.Context, pagination.Options, *SearchOptions, []Filter) (spr.StandardPlacesResults, pagination.Results, error)
	// SearchFaceted retrieves faceted properties for records that match a search criteria.
	SearchFaceted(context.Context, *SearchOptions, []Filter, []*Facet) ([]*Faceting, error)

	// GetRecent retrieves all the Who's On First records that have been modified within a window of time (ending now).
	GetRecent(context.Context, pagination.Options, time.Duration, []Filter) (spr.StandardPlacesResults, pagination.Results, error)
	// GetRecentFaceted retrieves faceted properties for records that have been modified within a window of time (ending now).
	GetRecentFaceted(context.Context, time.Duration, []Filter, []*Facet) ([]*Faceting, error)

	// GetPlacetypes retrieves the list of unique placetypes in a Spelunker index.
	GetPlacetypes(context.Context) (*Faceting, error)
	// HasPlacetype retrieves the list of records with a given placetype.
	HasPlacetype(context.Context, pagination.Options, *placetypes.WOFPlacetype, []Filter) (spr.StandardPlacesResults, pagination.Results, error)
	// HasPlacetypeFaceted retrieves faceted properties for records with a given placetype.
	HasPlacetypeFaceted(context.Context, *placetypes.WOFPlacetype, []Filter, []*Facet) ([]*Faceting, error)

	// GetAlternatePlacetypes retrieves the list of alternate placetypes ("wof:placetype_alt") in a Spelunker index.
	GetAlternatePlacetypes(context.Context) (*Faceting, error)
	// HasAlternatePlacetype retrieves the list of Who's On First records with a given alternate placetype ("wof:placetype_alt").
	HasAlternatePlacetype(context.Context, pagination.Options, string, []Filter) (spr.StandardPlacesResults, pagination.Results, error)
	// HasAlternatePlacetypeFaceted retrieves faceted properties for records with a given alternate placetype ("wof:placetype_alt").
	HasAlternatePlacetypeFaceted(context.Context, string, []Filter, []*Facet) ([]*Faceting, error)

	// GetConcordances retrieves the list of unique concordances in a Spelunker index.
	GetConcordances(context.Context) (*Faceting, error)
	// HasConcordance retrieves the list of records with a given concordance, identified by namespace, predicate and value.
	HasConcordance(context.Context, pagination.Options, string, string, any, []Filter) (spr.StandardPlacesResults, pagination.Results, error)
	// HasConcordanceFaceted retrieves faceted properties for records with a given concordance, identified by namespace, predicate and value.
	HasConcordanceFaceted(context.Context, string, string, any, []Filter, []*Facet) ([]*Faceting, error)

	// GetTags retrieves the list of unique tags in a Spelunker index.
	GetTags(context.Context) (*Faceting, error)
	// HasTag retrieves the list of records that have a given tag.
	HasTag(context.Context, pagination.Options, string, []Filter) (spr.StandardPlacesResults, pagination.Results, error)
	// HasTagFaceted retrieves faceted properties for records that have a given tag.
	HasTagFaceted(context.Context, string, []Filter, []*Facet) ([]*Faceting, error)

	// VisitingNullIsland retrieves the list of records that are "visiting Null Island" (have a latitude, longitude value of "0.0, 0.0").
	VisitingNullIsland(context.Context, pagination.Options, []Filter) (spr.StandardPlacesResults, pagination.Results, error)
	// VisitingNullIslandFaceted retrieves faceted properties for records that are "visiting Null Island" (have a latitude, longitude value of "0.0, 0.0").
	VisitingNullIslandFaceted(context.Context, []Filter, []*Facet) ([]*Faceting, error)
}

// RegisterSpelunker registers 'scheme' as a key pointing to 'init_func' in an internal lookup table
// used to create new `Spelunker` instances by the `NewSpelunker` function. Schemes are case-insensitive.
// An error is returned if 'init_func' is nil or 'scheme' has already been registered.
func RegisterSpelunker(ctx context.Context, scheme string, init_func SpelunkerInitializationFunc) error {
	return registry.Register(ctx, scheme, init_func)
}

// NewSpelunker returns a new `Spelunker` instance configured by 'uri'. The value of 'uri' is parsed
// as a `url.URL` and its scheme is used as the key for a corresponding `SpelunkerInitializationFunc`
// function used to instantiate the new `Spelunker`. It is assumed that the scheme (and initialization
// function) have been registered by the `RegisterSpelunker` function.
func NewSpelunker(ctx context.Context, uri string) (Spelunker, error) {
	return registry.New(ctx, uri)
}

// SpelunkerSchemes returns the sorted list of schemes that have been registered, each in the form of "scheme://".
func SpelunkerSchemes() []string {
	return registry.Schemes(context.Background())
}
