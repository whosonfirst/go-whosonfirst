# Point-in-polygon "hierarchy resolvers"

A hierarchy resolver works out the `wof:parent_id`, `wof:hierarchy` (and sometimes `wof:country`) of a Who's On First style GeoJSON Feature using point-in-polygon (PIP) queries. It has four parts:

* Derive the most appropriate centroid from the Feature's geometry.
* Run PIP queries against a spatial database, first for the _direct_ parent placetypes of the Feature and, if nothing matches, for its more distant ancestors. The hits are packaged as a `strategy.Context`.
* Hand that context to a `strategy.Strategy`, which decides the parent and hierarchies and returns a `strategy.Resolution`.
* Apply the resolution to the Feature (only writing the properties that actually changed). If the resolution does not set a country, `wof:country` is set to `XY` (unknown), replacing any existing value. To leave a record untouched a strategy must return a nil resolution.

```
body ──► resolver ──► PIP ──► strategy.Context ──► Strategy.Resolve ──► strategy.Resolution
                                                                               │
          updated body  ◄── export.AssignPropertiesIfChanged ◄─────────────────┘
```

The resolver does not read or write Who's On First documents or populate the spatial database. Those jobs belong to other code.

## Strategies

A strategy is where policy lives. It is a one method interface in the `spatial/hierarchy/strategy` package:

```
type Strategy interface {
	Resolve(ctx context.Context, c *Context) (*Resolution, error)
}
```

Strategies are registered by URI scheme so that command line tools can choose one with a `-strategy` flag:

| Scheme | Behaviour |
| --- | --- |
| `whosonfirst://` | The default. A port of the Python [py-mapzen-whosonfirst-hierarchy](https://github.com/whosonfirst/py-mapzen-whosonfirst-hierarchy) rules (ambiguous parents `-3` and `-4`, merged hierarchies, county trimming, `wof:controlled`). Accepts `?trim-counties=false`. |
| `first://` | Use the first candidate; error if there are none. |
| `forgiving://` | Use the first candidate; `wof:parent_id` of `-1` if there are none. |
| `single://` | Require exactly one candidate; error otherwise. |

Write your own with `strategy.StrategyFunc`, or implement the interface and call `strategy.RegisterStrategy`. `strategy.Context` carries the record being resolved, its direct `Parents` (when `ParentsEvaluated` is true), all `Candidates`, a `Reader` for loading candidate records (SPRs do not expose hierarchies) and a `PIP` function for follow-up single placetype queries.

## Example

_Error handling has been removed for brevity._

```
import (
	"context"

	_ "github.com/whosonfirst/go-whosonfirst/v5/spatial/sqlite"

	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/filter"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy/strategy"
)

func main() {

	ctx := context.Background()

	// It is assumed that the database has already been populated.
	spatial_db, _ := database.NewSpatialDatabase(ctx, "sql://sqlite3?dsn=example.db")

	resolver, _ := hierarchy.NewPointInPolygonHierarchyResolver(ctx, &hierarchy.PointInPolygonHierarchyResolverOptions{
		Database: spatial_db,
	})

	// Only consider records whose `mz:is_current` property is "1".
	inputs := &filter.SPRInputs{IsCurrent: []int64{1}}

	s, _ := strategy.NewStrategy(ctx, strategy.DefaultStrategyURI)

	var body []byte // a Who's On First style GeoJSON Feature

	// Returns the (possibly) updated body and whether it changed.
	has_changed, new_body, _ := resolver.ResolveAndUpdate(ctx, inputs, s, body)

	// Or, to inspect the decision without touching the record:
	res, _ := resolver.ResolveHierarchy(ctx, inputs, s, body)
	_ = res.Reason
}
```

### RTree-backed spatial database

The RTree database only caches what is needed for the `StandardPlacesResult` interface, which does not expose hierarchies. Give the resolver a `reader.Reader` that can load full records:

```
spatial_db, _ := database.NewSpatialDatabase(ctx, "rtree://")
resolver, _ := hierarchy.NewPointInPolygonHierarchyResolver(ctx, &hierarchy.PointInPolygonHierarchyResolverOptions{Database: spatial_db})

r, _ := reader.NewReader(ctx, "sql://sqlite3/geojson/id/body?dsn=example.db")
resolver.SetReader(r)
```

### Custom placetypes

For records with custom placetypes (defined in a separate property from `wof:placetype`) pass a `placetypes.PlacetypesDefinition` and set `SkipPlacetypeFilter`. The resolver then runs one unfiltered PIP query and puts every hit in `Context.Candidates` (with `ParentsEvaluated` false) and your strategy does the placetype filtering:

```
pt_def, _ := placetypes.NewDefinition(ctx, "sfomuseum://")

resolver, _ := hierarchy.NewPointInPolygonHierarchyResolver(ctx, &hierarchy.PointInPolygonHierarchyResolverOptions{
	Database:             spatial_db,
	PlacetypesDefinition: pt_def,
	SkipPlacetypeFilter:  true,
})

s := strategy.StrategyFunc(func(ctx context.Context, c *strategy.Context) (*strategy.Resolution, error) {
	// Choose from c.Candidates using your own placetype or floor level rules.
	return &strategy.Resolution{ /* ... */ }, nil
})

_, new_body, _ := resolver.ResolveAndUpdate(ctx, inputs, s, body)
```

If you don't set `SkipPlacetypeFilter` the placetype of each candidate (as returned by its SPR `Placetype` method) must take the form `PLACETYPE#PLACETYPE_DEFINITION_URI`, for example `airport#sfomuseum://`.

## See also

* https://github.com/whosonfirst/py-mapzen-whosonfirst-hierarchy
* `placetypes.Parents` and `placetypes.ParentsForRoles` (direct parents, used to build `Context.Parents`)
