# Spatial

_Note: This document was originally written by machines. It has been reviewed and approved by humans._

Packages and tools for spatial queries over Who's On First data: point-in-polygon, intersects and hierarchy resolution. Indexing, storage, querying and serving are separate, so the same code works with different databases.

For the concepts shared with the rest of this module, including [standard places results](CONCEPTS.md#standard-places-results) (SPR), see [CONCEPTS.md](CONCEPTS.md).

| Path | Description |
| --- | --- |
| [`spatial`](../spatial/) | The `SpatialAPI`, `SpatialIndex` and `Filter` interfaces. |
| [`spatial/database`](../spatial/database/) | The `SpatialDatabase` interface, scheme registration and indexing helpers. |
| [`spatial/sqlite`](../spatial/sqlite/) | SQLite database. |
| [`spatial/pmtiles`](../spatial/pmtiles/) | Read-only PMTiles database. |
| [`spatial/filter`](../spatial/filter/) | Filters results by their SPR properties. |
| [`spatial/query`](../spatial/query/) | Query structs shared by the servers. |
| [`spatial/hierarchy`](../spatial/hierarchy/) | [Hierarchy resolvers](#hierarchy-resolvers). |
| [`spatial/application`](../spatial/application/) | Configures a database, and optional properties reader, for applications. |
| [`spatial/geo`](../spatial/geo/), [`spatial/maptile`](../spatial/maptile/) | Geometry and map tile helpers. |
| [`spatial/grpc`](../spatial/grpc/) | [gRPC](#grpc) server and bindings. |
| [`spatial/www`](../spatial/www/) | [HTTP](#http) handlers and web assets. |

## Quick start

```
make cli-wof cli-spatial

./bin/wof index sql -spatial-tables \
	-database-uri 'sql://sqlite?dsn=spatial.db' \
	/usr/local/data/whosonfirst-data-admin-ca

./bin/wof pip \
	-spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' \
	-latitude 45.5 -longitude -73.57

./bin/wof-spatial-http-server \
	-enable-www \
	-spatial-database-uri 'sqlite://sqlite?dsn=spatial.db'
```

## Databases

A [`database.SpatialDatabase`](../spatial/database/) is a `spatial.SpatialIndex` which is also a [go-reader](https://github.com/whosonfirst/go-reader) `Reader` and a [go-writer](https://github.com/whosonfirst/go-writer) `Writer`. A `SpatialIndex` provides `PointInPolygon`, `Intersects` (and iterator variants of both), `IndexFeature`, `RemoveFeature` and `Disconnect`. Not every implementation supports every method.

Databases are created from a URI. Import the package to register its scheme:

| Scheme | Package | Notes |
| --- | --- | --- |
| `rtree://` | `spatial/database` | In memory. |
| `sqlite://` | `spatial/sqlite` | Persistent. |
| `pmtiles://` | `spatial/pmtiles` | Read-only. Requires the `pmtiles` build tag. |
| `null://` | `spatial/database` | Does nothing. |

```
import (
	"context"

	"github.com/paulmach/orb"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	_ "github.com/whosonfirst/go-whosonfirst/v5/spatial/sqlite"
)

ctx := context.Background()

db, err := database.NewSpatialDatabase(ctx, "sqlite://sqlite?dsn=spatial.db")

if err != nil {
	return err
}

defer db.Disconnect(ctx)

pt := orb.Point{-122.384292, 37.621131} // longitude, latitude
results, err := db.PointInPolygon(ctx, &pt)

if err != nil {
	return err
}

for _, r := range results.Results() {
	fmt.Println(r.Id(), r.Name())
}
```

### RTree

```
rtree://?{PARAMETERS}
```

| Parameter | Default | Description |
| --- | --- | --- |
| `strict` | `true` | Fail on features which can't be indexed. |
| `index_alt_files` | `false` | Index alternate geometries. |
| `default_expiration`, `cleanup_interval` | | Control the expiry of cached records. |

The database is empty when it is created, so it has to be populated at startup (for example with the `-iterator-uri` flag of the servers). It only supports `IndexFeature`; `Write` returns an error.

### SQLite

```
sqlite://sqlite?dsn={DSN}
```

The driver is [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite), so CGO and build tags are not needed. Use `dsn={tmp}` for a temporary database and `index_alt_files=true` to index alternate geometries with `IndexFeature`.

The `rtree`, `spr` and `geojson` [tables](DATABASES.md) are created if necessary. Importing the package also registers a `sqlite://` reader and writer.

### PMTiles

Queries a [Protomaps PMTiles](https://github.com/protomaps/go-pmtiles) file, which can be local or remote. For background see [A global point-in-polygon service using a static 8GB data file](https://millsfield.sfomuseum.org/blog/2022/12/19/pmtiles-pip/).

```
pmtiles://?tiles={BUCKET_URI}&database={NAME}
```

| Parameter | Required | Default | Description |
| --- | --- | --- | --- |
| `tiles` | yes | | A [gocloud.dev/blob](https://gocloud.dev/howto/blob/) bucket URI. `file://` and `s3://` are supported. |
| `database` | yes | | The name of the PMTiles file, without the `.pmtiles` extension. |
| `layer` | no | The value of `database` | The MVT layer containing the features. |
| `zoom` | no | `12` | The zoom level to query. |
| `pmtiles-cache-size` | no | `64` | The tile cache size, in megabytes. |
| `database-ttl` | no | `30` | The number of seconds the database built for each tile is kept. |
| `enable-cache` | no | `false` | Cache features so that they can be read by ID, for example to return GeoJSON or append properties. |

Each tile which is queried is loaded in to an in-memory SQLite database. `IndexFeature`, `RemoveFeature` and `Write` return errors.

Things to be aware of:

* Large features, such as countries, are likely to be clipped to the boundary of the tile which contains them. A cached feature has the geometry of the first tile it was read from.
* The `wof:belongsto`, `wof:supersedes`, `wof:superseded_by` and `wof:hierarchy` properties are decoded from their MVT encoding. There are no custom decoders.

The file in [`spatial/pmtiles/fixtures`](../spatial/pmtiles/fixtures/) is stored with Git LFS, so run `git lfs pull` before using it.

#### Producing a PMTiles file

Stream line-separated GeoJSON to [tippecanoe](https://github.com/felt/tippecanoe) using [`wof-tippecanoe-features`](../cmd/wof-tippecanoe-features/):

```
wof-tippecanoe-features \
	-require-polygons \
	-spr-append-property wof:hierarchy \
	/usr/local/data/sfomuseum-data-whosonfirst/ \
	| tippecanoe -P -z 12 -pf -pk -o wof.pmtiles
```

Properties are replaced with each record's standard places result, which does not include `wof:hierarchy`. Append it, as above, if you need it, for example to resolve hierarchies.

The `-pf` and `-pk` flags ensure that no features are dropped. Storing everything at zoom 12 is a good trade-off between the number of features in each tile and the total number of tiles.

## Indexing

For SQLite, index records ahead of time with [`wof index sql -spatial-tables`](../wof/index/). See [databases](DATABASES.md) for the tables and other options.

In Go, `database.IndexDatabaseWithIterator`, `IndexDatabaseWithIterators`, `IndexDatabaseWithReader` and `IndexDatabaseWithFS` add records to a database. Only records with `Polygon` or `MultiPolygon` geometries are indexed.

## Filters and queries

Queries accept any number of `spatial.Filter` values. The [`filter`](../spatial/filter/) package creates them from a `filter.SPRInputs` struct (`NewSPRFilterFromInputs`) or URL query parameters (`NewSPRFilterFromQuery`). Records can be filtered by placetype, geometry type (`all`, `alt` or `default`), alternate geometry label, inception and cessation dates, and the `is_current`, `is_deprecated`, `is_ceased`, `is_superseded` and `is_superseding` flags.

The [`query`](../spatial/query/) package defines the JSON query used by the HTTP server:

```
{
  "geometry": { "type": "Point", "coordinates": [ -122.384292, 37.621131 ] },
  "placetypes": [ "wing" ],
  "is_current": [ 1 ],
  "sort": [ "placetype://" ]
}
```

| Property | Description |
| --- | --- |
| `geometry` | A GeoJSON geometry. |
| `placetypes` | Placetype names to match. |
| `geometries` | `all`, `alt` (or `alternate`) or `default`. |
| `alternate_geometries` | Alternate geometry labels to match. |
| `is_current`, `is_ceased`, `is_deprecated`, `is_superseded`, `is_superseding` | Arrays of `-1`, `0` or `1`. |
| `inception_date`, `cessation_date` | EDTF date strings. |
| `properties` | Additional properties to append to each result. |
| `sort` | `name://`, `placetype://` or `inception://`, in order of precedence. |

## Tools

`make cli-spatial` builds the `wof-spatial-*` tools in to `bin/` and `make cli-wof` builds the `wof` tool. Use `make cli-spatial-all` to include PMTiles support in the `wof-spatial-*` tools. Run a tool with `-h` for all its flags.

The `-spatial-database-uri` flag defaults to `rtree://`. The `-iterator-uri` flag of the servers indexes records at startup and takes the form of `{ITERATOR_URI}#{SOURCES}`, where sources are separated by `|`, for example `repo://#/usr/local/data/whosonfirst-data-admin-ca`.

| Tool | Description |
| --- | --- |
| [`wof pip`](../wof/pip/) | Resolve the parent and hierarchy of a point or record. |
| [`wof repip`](../wof/repip/) | Update the hierarchies of records. |
| [`wof intersects`](../wof/intersects/) | List the records which intersect a geometry. |
| [`wof-spatial-http-server`](../cmd/wof-spatial-http-server/) | HTTP API and web interface. |
| [`wof-spatial-grpc-server`](../cmd/wof-spatial-grpc-server/) | gRPC server. |
| [`wof-spatial-grpc-client`](../cmd/wof-spatial-grpc-client/) | gRPC client. |

### Intersects

```
./bin/wof intersects \
	-spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' \
	-geometry-type bbox \
	-geometry-value '-122.39,37.61,-122.38,37.63'
```

`-geometry-type` is `geojson`, `wkt` or `bbox`, and `-geometry-source` is `flag` (the default), `file` or `stdin`.

### HTTP

The server listens on `http://localhost:8080` unless `-server-uri` says otherwise.

| Path | Method | Description |
| --- | --- | --- |
| `/api/point-in-polygon` | POST | Records containing the query geometry, which should be a point. |
| `/api/point-in-polygon-with-tile` | POST | As above, for a map tile. The response is GeoJSON. The body has a `tile` object, with `zoom`, `x` and `y` properties, instead of `geometry`. |
| `/api/intersects` | POST | Records intersecting the query geometry. |
| `/data/{id}` | GET | A record as GeoJSON. |
| `/health/ping` | GET | Health check. |

```
curl -s http://localhost:8080/api/point-in-polygon \
	-d '{"geometry":{"type":"Point","coordinates":[-122.384292,37.621131]}}'
```

Results are returned as SPRs. If the server is run with `-enable-geojson` then `/api/point-in-polygon` can also return GeoJSON, by sending an `Accept: application/geo+json` header.

The `-enable-www` flag adds a web interface at `/`, along with the `/api/placetypes` and `/map.json` endpoints it uses.

Records given with `-iterator-uri` are indexed in the background, and queries return a `503` status until that is done.

### gRPC

The `Spatial` service has two methods, `PointInPolygon` and `PointInPolygonStream`. There is no intersects method.

```
./bin/wof-spatial-grpc-server -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db'

./bin/wof-spatial-grpc-client -latitude 37.621131 -longitude -122.384292
```

The server listens on `localhost:8082` by default; use `-host` and `-port` to change that. The bindings are in [`spatial/grpc/spatial`](../spatial/grpc/spatial/).

## Hierarchy resolvers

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

By default deprecated, superseded and non-current (`mz:is_current` of 0) records are not candidates, so the search continues to the next placetype. Records whose status is unknown (`-1`) are candidates.

Every built-in strategy accepts these query parameters:

| Parameter | Effect |
| --- | --- |
| `include-superseded=true` | Superseded records are candidates, whether or not they are current. |
| `include-not-current=true` | Non-current records are candidates. Deprecated and superseded records are still excluded. |

For example `wof repip -strategy 'whosonfirst://?include-not-current=true'`. In code, setting `IsCurrent`, `IsDeprecated` or `IsSuperseded` in the `filter.SPRInputs` passed to the resolver overrides both the defaults and these parameters. A custom strategy can embed `strategy.CandidateOptions`, or implement `strategy.InputsFilter`, to change the filters.

The resolver does not read or write Who's On First documents or populate the spatial database. Those jobs belong to other code.

### Strategies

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

### Example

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
	spatial_db, _ := database.NewSpatialDatabase(ctx, "sqlite://sqlite?dsn=example.db")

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

r, _ := reader.NewReader(ctx, "sql://sqlite/geojson/id/body?dsn=example.db")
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

### See also

* https://github.com/whosonfirst/py-mapzen-whosonfirst-hierarchy
* `placetypes.Parents` and `placetypes.ParentsForRoles` (direct parents, used to build `Context.Parents`)
