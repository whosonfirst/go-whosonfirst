# Upgrading from v4 to v5

This document describes how to move code from `github.com/whosonfirst/go-whosonfirst/v4` to `github.com/whosonfirst/go-whosonfirst/v5`.

The v4 release was deliberately conservative: it merged many `go-whosonfirst-*` packages and only required changes to import paths. The v5 release is the first with intentional breaking changes. For library callers they are confined to two packages:

| Package | Summary of the change |
| --- | --- |
| [`id`](id/) | New function names (`NewID` is now `NewId`), a different `Provider` interface, and a new unpooled default ID source. |
| [`spatial/hierarchy`](spatial/hierarchy/) | Result-filter and update callbacks are replaced by a single pluggable `strategy.Strategy`. `PointInPolygonAndUpdate` is replaced by `ResolveAndUpdate`. |

Several standalone command line tools and their unused `app/` packages were also removed (see [Command line tools](#command-line-tools)). Everything else is source-compatible once import paths are updated (see [Everything else](#everything-else)).

## Checklist

1. Update `go.mod`: replace `github.com/whosonfirst/go-whosonfirst/v4` with `github.com/whosonfirst/go-whosonfirst/v5` and use Go 1.27 or later (the module declares `go 1.27.5`).
2. Rewrite imports: `…/go-whosonfirst/v4/…` becomes `…/go-whosonfirst/v5/…`. For example:

   ```sh
   grep -rl 'go-whosonfirst/v4' --include='*.go' . \
     | xargs sed -i '' 's#whosonfirst/go-whosonfirst/v4#whosonfirst/go-whosonfirst/v5#g'
   ```

   (On Linux use `sed -i` without the empty string argument.)
3. Run `go mod tidy` (and `go mod vendor` if you vendor).
4. Fix the `id` call sites as described below.
5. Fix `spatial/hierarchy` call sites as described below.
6. Replace any use of retired command line tools (see [Command line tools](#command-line-tools)).

## `id`

### What changed

| v4 | v5 |
| --- | --- |
| `id.NewID() (int64, error)` | `id.NewId(ctx context.Context) (int64, error)` |
| `id.Provider` interface with `NewID(ctx)` | `github.com/sfomuseum/id.Provider[int64]` with `NewId(ctx)` |
| `id.NewProvider(ctx)` and `id.NewProviderWithURI(ctx, uri)` | `id.NewProvider(ctx)` only. A custom provider is passed in through the context. |
| `id.WOFProvider` | Removed. |
| Default source: `proxy://?provider=whosonfirst://` (`aaronland/go-uid-proxy` and `go-uid-whosonfirst`) | Default source: a shared `brooklynintegers://` provider (`sfomuseum/id`). |
| Custom provider by URI | `id.ContextWithProvider(ctx, pr)` or `id.ContextWithProxyProvider(ctx, pr)` |

Notes:

* `NewId` now takes a `context.Context`, so the provider can be selected per call.
* If the context carries no provider, `NewProvider` returns a lazily created default shared by the whole process. Unlike v4's `proxy://` default, this provider is **not** pooled: each `NewId` call hits `brooklynintegers://` directly. Do **not** call `Close` on this shared default provider.
* `ContextWithProxyProvider` wraps a provider in an in-memory pool of pre-fetched IDs (the equivalent of the v4 `proxy://` default). Pass `nil` to proxy the default provider. The pool is filled before the call returns, and you should `Close` the pooled provider when you are finished with it (this also closes the underlying provider).
* A value in the context that is not an `id.Provider[int64]` makes `NewProvider` return an error.
* Errors are returned as `0` rather than `-1`.

### Example: generating an ID

Before (v4):

```go
import (
	"github.com/whosonfirst/go-whosonfirst/v4/id"
)

func newRecordID() (int64, error) {
	return id.NewID()
}
```

After (v5):

```go
import (
	"context"

	"github.com/whosonfirst/go-whosonfirst/v5/id"
)

func newRecordID(ctx context.Context) (int64, error) {
	return id.NewId(ctx)
}
```

### Example: using a custom provider

Before (v4):

```go
pr, err := id.NewProviderWithURI(ctx, "proxy://?provider=whosonfirst://&minimum=5")

if err != nil {
	return err
}

wof_id, err := pr.NewID(ctx)
```

After (v5):

```go
import (
	"context"

	_ "github.com/aaronland/go-brooklynintegers-api/v2"

	sfom_id "github.com/sfomuseum/id"
	"github.com/whosonfirst/go-whosonfirst/v5/id"
)

func example(ctx context.Context) error {

	// Any sfomuseum/id Provider[int64] will do; this one is the default.
	pr, err := sfom_id.NewInt64Provider(ctx, "brooklynintegers://")

	if err != nil {
		return err
	}

	// Pool IDs in memory (this replaces the "proxy://" URI scheme).
	ctx, err = id.ContextWithProxyProvider(ctx, pr)

	if err != nil {
		return err
	}

	// Close the pooled provider when done.
	if px, err := id.NewProvider(ctx); err == nil {
		defer px.Close()
	}

	wof_id, err := id.NewId(ctx)

	if err != nil {
		return err
	}

	_ = wof_id
	return nil
}
```

To use a provider without pooling, use `id.ContextWithProvider(ctx, pr)` instead of `id.ContextWithProxyProvider`.

If you implement your own provider it now needs `NewId(ctx context.Context) (int64, error)` (note the capitalization) and `Close() error` methods, to satisfy `id.Provider[int64]` from `github.com/sfomuseum/id`.

## `spatial/hierarchy`

### What changed

In v4 the resolver was parameterised by two callbacks:

* a _results callback_ (`hierarchy_filter.FilterSPRResultsFunc`) that picked one SPR out of the point-in-polygon hits, and
* an _update callback_ (`hierarchy.PointInPolygonHierarchyResolverUpdateCallback`) that loaded the chosen parent and returned a map of properties to assign.

Choosing the parent and deciding what to write were separate steps, and the update callback could only copy the single winning parent's hierarchy. That made the Who's On First rules (ambiguous parents, merged hierarchies, county trimming) impossible to express.

In v5 both callbacks are replaced by one `strategy.Strategy` (package `spatial/hierarchy/strategy`):

```go
type Strategy interface {
	Resolve(ctx context.Context, c *strategy.Context) (*strategy.Resolution, error)
}
```

* The resolver derives the centroid, runs point-in-polygon queries (direct parents first, then more distant ancestors), and packages the hits as a `strategy.Context`.
* The strategy returns a `strategy.Resolution`: a new `wof:parent_id`, `wof:hierarchy`, `wof:country`, any other properties, and a human readable `Reason`. Nil fields are left alone, and a nil `Resolution` leaves the record untouched.
* The resolver applies the resolution with `export.AssignPropertiesIfChanged`.
* A strategy never edits the record. It must be safe for concurrent use.

Removed:

| v4 | v5 replacement |
| --- | --- |
| Package `spatial/hierarchy/filter` | Package `spatial/hierarchy/strategy` |
| `hierarchy_filter.FilterSPRResultsFunc` | `strategy.Strategy` / `strategy.StrategyFunc` |
| `hierarchy_filter.FirstSPRResultsFunc` | `first://` strategy |
| `hierarchy_filter.FirstButForgivingSPRResultsFunc` | `forgiving://` strategy |
| `hierarchy_filter.SingleSPRResultsFunc` | `single://` strategy |
| `hierarchy.PointInPolygonHierarchyResolverUpdateCallback` | `strategy.Resolution` (applied by the resolver) |
| `hierarchy.DefaultPointInPolygonHierarchyResolverUpdateCallback()` | Built in. The default `whosonfirst://` strategy writes `wof:parent_id` and `wof:hierarchy` (respecting `wof:controlled`), and writes `wof:country` only when `wof:parent_id` is not controlled and all candidates agree on a single non-empty value. |
| `resolver.PointInPolygonAndUpdate(ctx, inputs, results_cb, update_cb, body)` | `resolver.ResolveAndUpdate(ctx, inputs, strategy, body)` |

Added:

| v5 | Purpose |
| --- | --- |
| `strategy.NewStrategy(ctx, uri)` / `strategy.DefaultStrategyURI` | Create a strategy by URI. The default is `whosonfirst://`. |
| `strategy.RegisterStrategy`, `strategy.StrategySchemes` | Register and list strategies by URI scheme. |
| `resolver.ResolveHierarchy(ctx, inputs, strategy, body)` | Returns the `*strategy.Resolution` without modifying the record. |
| `resolver.PointInPolygonContext`, `PointInPolygonForPlacetype`, `PointInPolygonFunc` | Lower level access to the `strategy.Context` and single placetype queries. |
| `strategy.SkipChecker` | Optional interface letting a strategy skip point-in-polygon work for a record. |
| `PointInPolygonHierarchyResolverOptions.Roles` | Restrict which placetype roles are used to derive ancestors. |

Unchanged: `NewPointInPolygonHierarchyResolver`, `PointInPolygonHierarchyResolverOptions` (`Database`, `PlacetypesDefinition`, `SkipPlacetypeFilter`), `SetReader`, `PointInPolygon`, `PointInPolygonWithPoint`, `PointInPolygonCentroid`, and `filter.SPRInputs`.

The built-in strategies:

| Scheme | Behaviour |
| --- | --- |
| `whosonfirst://` | Default. Port of the Python [py-mapzen-whosonfirst-hierarchy](https://github.com/whosonfirst/py-mapzen-whosonfirst-hierarchy) rules: ambiguous parents (`-3`, `-4`), merged hierarchies, county trimming (`?trim-counties=false` disables it), `wof:controlled`. Requires `Context.Id != 0` and a non-empty `Context.Placetype`, and sets `wof:parent_id` to `-1` when no direct parent matched (`ParentsEvaluated && len(Parents) == 0`). |
| `first://` | First candidate; error if there are none. |
| `forgiving://` | First candidate; `wof:parent_id` of `-1` if there are none. |
| `single://` | Exactly one candidate; error otherwise. |

Note that `first://`, `forgiving://`, and `single://` only inspect `Context.Candidates` (ignoring `Context.Parents`) and copy the chosen candidate's `wof:hierarchy` verbatim without appending the record's own `{placetype}_id`.

> **Behaviour change.** If you called `DefaultPointInPolygonHierarchyResolverUpdateCallback` with `FirstSPRResultsFunc` in v4, the equivalent in v5 is `first://`, not the default. The default `whosonfirst://` strategy can produce different (generally better) results for records with several candidate parents, such as `-3`/`-4` parent IDs and merged hierarchies. Pick the strategy that matches the behaviour you need.

### Example: basic usage

Before (v4):

```go
import (
	"context"

	_ "github.com/whosonfirst/go-whosonfirst/v4/spatial/sqlite"

	"github.com/whosonfirst/go-whosonfirst/v4/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v4/spatial/filter"
	"github.com/whosonfirst/go-whosonfirst/v4/spatial/hierarchy"
	hierarchy_filter "github.com/whosonfirst/go-whosonfirst/v4/spatial/hierarchy/filter"
)

func update(ctx context.Context, body []byte) ([]byte, error) {

	spatial_db, err := database.NewSpatialDatabase(ctx, "sql://sqlite3?dsn=example.db")

	if err != nil {
		return nil, err
	}

	resolver, err := hierarchy.NewPointInPolygonHierarchyResolver(ctx, &hierarchy.PointInPolygonHierarchyResolverOptions{
		Database: spatial_db,
	})

	if err != nil {
		return nil, err
	}

	inputs := &filter.SPRInputs{IsCurrent: []int64{1}}

	results_cb := hierarchy_filter.FirstButForgivingSPRResultsFunc
	update_cb := hierarchy.DefaultPointInPolygonHierarchyResolverUpdateCallback()

	_, new_body, err := resolver.PointInPolygonAndUpdate(ctx, inputs, results_cb, update_cb, body)

	return new_body, err
}
```

After (v5):

```go
import (
	"context"

	_ "github.com/whosonfirst/go-whosonfirst/v5/spatial/sqlite"

	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/filter"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy/strategy"
)

func update(ctx context.Context, body []byte) ([]byte, error) {

	spatial_db, err := database.NewSpatialDatabase(ctx, "sql://sqlite3?dsn=example.db")

	if err != nil {
		return nil, err
	}

	resolver, err := hierarchy.NewPointInPolygonHierarchyResolver(ctx, &hierarchy.PointInPolygonHierarchyResolverOptions{
		Database: spatial_db,
	})

	if err != nil {
		return nil, err
	}

	inputs := &filter.SPRInputs{IsCurrent: []int64{1}}

	// "forgiving://" is the direct replacement for FirstButForgivingSPRResultsFunc.
	// Use strategy.DefaultStrategyURI ("whosonfirst://") for the full Who's On First rules.
	s, err := strategy.NewStrategy(ctx, "forgiving://")

	if err != nil {
		return nil, err
	}

	// The update callback is gone; the resolver applies the strategy's resolution itself.
	_, new_body, err := resolver.ResolveAndUpdate(ctx, inputs, s, body)

	return new_body, err
}
```

To inspect a decision without changing the record:

```go
res, err := resolver.ResolveHierarchy(ctx, inputs, s, body)

if err != nil {
	return err
}

if res != nil {
	slog.Info("Resolved hierarchy", "reason", res.Reason)
}
```

### Example: RTree-backed database

The RTree database only retains what the `StandardPlacesResult` interface exposes (which does not include hierarchies), so give the resolver a `reader.Reader`. This is unchanged from v4 except for the strategy:

```go
spatial_db, _ := database.NewSpatialDatabase(ctx, "rtree://")

resolver, _ := hierarchy.NewPointInPolygonHierarchyResolver(ctx, &hierarchy.PointInPolygonHierarchyResolverOptions{
	Database: spatial_db,
})

r, _ := reader.NewReader(ctx, "sql://sqlite3/geojson/id/body?dsn=example.db")
resolver.SetReader(r)

s, _ := strategy.NewStrategy(ctx, strategy.DefaultStrategyURI)

_, new_body, _ := resolver.ResolveAndUpdate(ctx, inputs, s, body)
```

### Example: custom results and update callbacks

A v4 custom results callback had this signature:

```go
func(ctx context.Context, r reader.Reader, body []byte, possible []spr.StandardPlacesResult) (spr.StandardPlacesResult, error)
```

In v5 it becomes a `strategy.StrategyFunc` that receives a `*strategy.Context` and returns a `*strategy.Resolution`. The `Context` provides:

| Field | Replaces |
| --- | --- |
| `Candidates` | The `possible` argument. |
| `Body`, `Id`, `Placetype` | The `body` argument (already parsed). |
| `Reader` | The `r` argument. |
| `Parents`, `ParentsEvaluated` | New. The direct-parent hits, when placetype filtering is enabled. |
| `PIP` | New. Runs a follow-up single placetype point-in-polygon query. |

Before (v4), a callback that picks the candidate whose placetype matches a custom rule, plus the default update callback:

```go
results_cb := func(ctx context.Context, r reader.Reader, body []byte, possible []spr.StandardPlacesResult) (spr.StandardPlacesResult, error) {

	for _, p := range possible {
		if p.Placetype() == "terminal" {
			return p, nil
		}
	}

	return nil, nil
}

update_cb := hierarchy.DefaultPointInPolygonHierarchyResolverUpdateCallback()

_, new_body, err := resolver.PointInPolygonAndUpdate(ctx, inputs, results_cb, update_cb, body)
```

After (v5):

```go
import (
	"strconv"

	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	wof_reader "github.com/whosonfirst/go-whosonfirst/v5/reader"
)

s := strategy.StrategyFunc(func(ctx context.Context, c *strategy.Context) (*strategy.Resolution, error) {

	for _, p := range c.Candidates {

		if p.Placetype() != "terminal" {
			continue
		}

		parent_id, err := strconv.ParseInt(p.Id(), 10, 64)

		if err != nil {
			return nil, err
		}

		// SPRs do not carry wof:hierarchy so load the full record.
		parent_body, err := wof_reader.LoadBytes(ctx, c.Reader, parent_id)

		if err != nil {
			return nil, err
		}

		country := properties.Country(parent_body)

		return &strategy.Resolution{
			ParentId:    &parent_id,
			Hierarchies: properties.Hierarchies(parent_body),
			Country:     &country,
			Reason:      "first terminal candidate",
		}, nil
	}

	// Nothing matched: leave the record alone (return nil, nil).
	return nil, nil
})

_, new_body, err := resolver.ResolveAndUpdate(ctx, inputs, s, body)
```

Strategies can also be registered so they are selectable by URI (for example from a `-strategy` flag):

```go
func init() {
	ctx := context.Background()

	err := strategy.RegisterStrategy(ctx, "terminal", func(ctx context.Context, uri string) (strategy.Strategy, error) {
		return myStrategy, nil
	})

	if err != nil {
		panic(err)
	}
}
```

### Example: custom placetypes

The resolver options are unchanged. Instead of a results callback that does the placetype filtering, set `SkipPlacetypeFilter` and filter `Context.Candidates` in a strategy. With `SkipPlacetypeFilter` the resolver runs a single unfiltered query, puts every hit in `Candidates`, and leaves `ParentsEvaluated` false.

Before (v4):

```go
resolver, _ := hierarchy.NewPointInPolygonHierarchyResolver(ctx, &hierarchy.PointInPolygonHierarchyResolverOptions{
	Database:             spatial_db,
	PlacetypesDefinition: pt_def,
	SkipPlacetypeFilter:  true,
})

results_cb := sfom_hierarchy.ChoosePointInPolygonCandidateStrict
update_cb := hierarchy.DefaultPointInPolygonHierarchyResolverUpdateCallback()

_, new_body, _ := resolver.PointInPolygonAndUpdate(ctx, inputs, results_cb, update_cb, body)
```

After (v5):

```go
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

If you do not set `SkipPlacetypeFilter`, the placetype reported by each candidate SPR must still take the form `PLACETYPE#PLACETYPE_DEFINITION_URI` (for example `airport#sfomuseum://`).

See [spatial/hierarchy/README.md](spatial/hierarchy/README.md) for more.

## Everything else

The remaining packages keep their v4 API. Update the import path and nothing else is required, with these minor exceptions:

* `uri` and `sources`: no signature changes; doc comments were corrected (`IsWOFFile`, `IsAltFile`, `WhosOnFirstDataRepoFromPath`).
* `encoding/json/v2` is now used throughout the module (40+ files across `cmd/`, `database/`, `export/`, `feature/properties/`, `format/`, `iterate/`, `parquet/`, `placetypes/`, `properties/`, `sources/`, `spatial/`, `spr/`, `validate/`, and `wof/`). This requires Go 1.27 or later (the module declares `go 1.27.5`).
* Transitive dependencies moved to newer major versions (for example `go-reader/v2`, `go-writer/v3`, `go-http/v5`, `opensearch-go/v4`, `go-github/v93`). If your code implements or registers readers, writers or HTTP handlers directly, make sure you use the matching major versions.
* Builds no longer need database build tags: SQLite (`modernc.org/sqlite`), Postgres, MySQL and OpenSearch support is compiled in by default.

## Command line tools

Several standalone command line tools have been retired in favor of the kitchen-sink `wof` tool:

| v4 | v5 |
| --- | --- |
| `wof-sql-index` | `wof index sql` |
| `wof-spelunker-index` | `wof index sql -spelunker-tables` or `wof index opensearch`, depending on the backend |
| `wof-opensearch-index` | `wof index opensearch` |
| `wof-export` | `wof export` |
| `wof-format` | `wof fmt` |
| `wof-validate` | `wof validate` |
| `wof-iterate-emit` | `wof emit` |
| `wof-iterwriter` | `wof emit -writer-uri …` |
| `wof-sql-iterwriter` | `wof emit -writer-uri wof-sql://…` |
| `wof-spatial-pip` | `wof pip` |
| `wof-spatial-update-hierarchies` | `wof repip` |

The same flags are generally available (for example `-iterator-uri`, `-writer-uri`, `-spatial-database-uri`, `-latitude`, `-longitude`), but run `wof <subcommand> -h` to confirm before updating scripts. The Makefile targets `cli-export`, `cli-format` and `cli-validate` were removed along with these commands, and `make pip` now runs `wof pip`.

The `app/export`, `app/iterate/emit`, `app/spatial/pip` and `app/spatial/hierarchy/update` packages were removed along with the commands that used them. `wof/export`, `wof/pip` and `wof/repip` expose `RunWithOptions` if you need a programmatic entry point; `wof/emit` only implements `wof.Command` (`NewEmitCommand` / `Run`).

The `wof pip` and `wof repip` subcommands accept a new `-strategy` flag that takes a strategy URI such as `whosonfirst://` (default), `first://`, `forgiving://` or `single://`.

See [README.md](README.md) and [cmd/](cmd/) for details.
