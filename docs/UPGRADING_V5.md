# Upgrading from v4 to v5

_Note: This document was originally written by machines. It has been reviewed and approved by humans._

This document describes how to move code from `github.com/whosonfirst/go-whosonfirst/v4` to `github.com/whosonfirst/go-whosonfirst/v5`.

_A note about this release: The `v5` release was produced with the use and aid of machines. Not for everything, but for `godoc` strings, READMEs, tests and the refactoring of the [spatial/hierarchy](spatial/hierarchy) package and the [cmd/wof](cmd/wof) tool. All of this work has been reviewed by humans. The decision (to use machines to produce this release) involved [a dubious moral calculus](https://www.tbray.org/ongoing/When/202x/2026/11/24/Can-AI-Be-Ethical) but it is the decision that was taken, in the effort to complete a major backwards-incompatible release in a shortened timeframe. Going forward, there is no intention of replacing humans as the principal actors involved in writing or maintaining this codebase._

The principal API changes in v5 are:

| Package | Summary of the change |
| --- | --- |
| [`id`](../id/) | New function names (`NewID` is now `NewId`), a different `Provider` interface, and a new unpooled default ID source. |
| [`spatial/hierarchy`](../spatial/hierarchy/) | Result-filter and update callbacks are replaced by a single pluggable `strategy.Strategy`. `PointInPolygonAndUpdate` is replaced by `ResolveAndUpdate`. |
| [WebAssembly packages](#webassembly-packages) | The `*/wasm` packages moved under [`wasm/`](../wasm/) and were renamed. |
| [`placetypes`](#placetypes) | Ancestor and descendant lookups can return more, and differently ordered, results. |
| [`findingaid`](#findingaid) | A resolver type is renamed and the HTTP resolver validates responses. |
| [`iterate/parquet`](#iterateparquet) | Merged into `iterate` and removed. |
| [`spelunker`](#spelunker) | The `whosonfirst/spelunker` code is now part of this module. |
| [`tippecanoe`](#go-whosonfirst-tippecanoe) | The `whosonfirst/go-whosonfirst-tippecanoe` code is now part of this module. |
| [`database/sql/tables`](#spelunker-database-table) | The `spelunker` table has been removed. |

Most other packages require only an import path update. Review the [export behaviour](#export), [dependency changes](#dependencies) and [retired commands and application packages](#command-line-tools) before migrating.

## Checklist

1. Use Go **1.27.5 or later**. From your module root, add a v5 release rather than changing the module path while retaining a v4 version:

   ```sh
   go get github.com/whosonfirst/go-whosonfirst/v5@latest
   ```

2. Rewrite your Go imports, excluding vendored dependencies. For example, on macOS:

   ```sh
   find . -name vendor -prune -o -type f -name '*.go' \
     -exec sed -i '' 's#github\.com/whosonfirst/go-whosonfirst/v4/#github.com/whosonfirst/go-whosonfirst/v5/#g' {} +
   ```

   On Linux with GNU `sed`, use `sed -i` without the empty string argument.
3. Update incompatible calls and imports, including `id`, `spatial/hierarchy/filter`, the [WebAssembly packages](#webassembly-packages), [`iterate/parquet`](#iterateparquet), removed `app/` packages and any exposed dependency types.
4. Run `go mod tidy`, then `go mod vendor` if you vendor dependencies. Run `go test ./...` in your module.
5. Update scripts using retired commands. In particular, **`wof export` overwrites input files by default**. Use `wof export -stdout` to retain the old output behaviour.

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
* `ContextWithProxyProvider` fills an in-memory pool of IDs before returning. Pass `nil` to use the shared default as the source. Closing the proxy stops background refreshes and closes the pool, **not** the source. If you created a dedicated source, close it separately after the proxy.
* A value in the context that is not an `id.Provider[int64]` makes `NewProvider` return an error.
* Always check `err`. `NewId` returns `0` if provider lookup fails, but otherwise passes through the provider's result. Do not rely on a numeric error sentinel.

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

	defer pr.Close()

	px, err := id.NewProvider(ctx)

	if err != nil {
		return err
	}

	defer px.Close()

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

The default update callback copied a single parent's hierarchy. Custom update callbacks received the selected parent, not the full set of candidates.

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

Unchanged: `NewPointInPolygonHierarchyResolver`, `PointInPolygonHierarchyResolverOptions` (`Database`, `PlacetypesDefinition`, `SkipPlacetypeFilter`, `Roles`), `SetReader`, `PointInPolygon`, `PointInPolygonWithPoint`, `PointInPolygonCentroid`, and `filter.SPRInputs`.

The built-in strategies:

| Scheme | Behaviour |
| --- | --- |
| `whosonfirst://` | Default. Port of the Python [py-mapzen-whosonfirst-hierarchy](https://github.com/whosonfirst/py-mapzen-whosonfirst-hierarchy) rules: ambiguous parents (`-3`, `-4`), merged hierarchies, county trimming (`?trim-counties=false` disables it), `wof:controlled`. Requires `Context.Id != 0` and a non-empty `Context.Placetype`, and sets `wof:parent_id` to `-1` when no direct parent matched (`ParentsEvaluated && len(Parents) == 0`). |
| `first://` | First candidate; error if there are none. |
| `forgiving://` | First candidate; `wof:parent_id` of `-1` if there are none. |
| `single://` | Exactly one candidate; error otherwise. |

Note that `first://`, `forgiving://`, and `single://` only inspect `Context.Candidates` (ignoring `Context.Parents`) and copy the chosen candidate's `wof:hierarchy` verbatim without appending the record's own `{placetype}_id`.

> **Behaviour change.** If you called `DefaultPointInPolygonHierarchyResolverUpdateCallback` with `FirstSPRResultsFunc` in v4, the equivalent in v5 is `first://`, not the default. The default `whosonfirst://` strategy can produce different (generally better) results for records with several candidate parents, such as `-3`/`-4` parent IDs and merged hierarchies. Pick the strategy that matches the behaviour you need.

> **Behaviour change.** The resolver no longer considers deprecated, superseded or non-current records as candidates by default. See [hierarchy resolvers](SPATIAL.md#hierarchy-resolvers) for how to include them.

### Example: basic usage

Both examples assume an existing, populated spatial database. The URI scheme selects the spatial backend; the host selects the SQL driver.

Before (v4, built with `-tags sqlite` and the `sqlite3` driver):

```go
import (
	"context"

	_ "github.com/mattn/go-sqlite3"
	_ "github.com/whosonfirst/go-whosonfirst/v4/spatial/sqlite"

	"github.com/whosonfirst/go-whosonfirst/v4/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v4/spatial/filter"
	"github.com/whosonfirst/go-whosonfirst/v4/spatial/hierarchy"
	hierarchy_filter "github.com/whosonfirst/go-whosonfirst/v4/spatial/hierarchy/filter"
)

func update(ctx context.Context, body []byte) ([]byte, error) {

	spatial_db, err := database.NewSpatialDatabase(ctx, "sqlite://sqlite3?dsn=example.db")

	if err != nil {
		return nil, err
	}

	defer spatial_db.Disconnect(ctx)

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

	spatial_db, err := database.NewSpatialDatabase(ctx, "sqlite://sqlite?dsn=example.db")

	if err != nil {
		return nil, err
	}

	defer spatial_db.Disconnect(ctx)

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

The RTree database only retains what the `StandardPlacesResult` interface exposes (which does not include hierarchies). Given a resolver backed by a populated RTree, use `github.com/whosonfirst/go-reader/v2` to load full records. Import `_ "modernc.org/sqlite"` to register the `sqlite` driver if it is not already registered.

```go
r, err := reader.NewReader(ctx, "sql://sqlite/geojson/id/body?dsn=example.db")

if err != nil {
	return nil, err
}

resolver.SetReader(r)

s, err := strategy.NewStrategy(ctx, strategy.DefaultStrategyURI)

if err != nil {
	return nil, err
}

_, new_body, err := resolver.ResolveAndUpdate(ctx, inputs, s, body)

return new_body, err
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

	// Match the v4 default update callback when no parent was selected.
	unknown := strategy.PARENT_ID_UNKNOWN

	return &strategy.Resolution{
		ParentId: &unknown,
		Reason:   "no matching terminal",
	}, nil
})

_, new_body, err := resolver.ResolveAndUpdate(ctx, inputs, s, body)
```

Returning `nil, nil` instead would preserve the existing parent, even if it is no longer a match.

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

See [hierarchy resolvers](SPATIAL.md#hierarchy-resolvers) for more.

## `placetypes`

The function signatures you used in v4 are unchanged, but some results differ. This won't cause compile errors, so check any code or tests which depend on them.

* `AncestorsForRoles` and `DescendantsForRoles` (and `Ancestors` and `Descendants`, which ask for `common` placetypes) now include matches which are only reachable through a placetype with a different role. In v4 those were silently dropped. For example, `wing` had no `common` ancestors in v4.
* For `common` ancestors this affects `dependency`, `wing`, `concourse`, `arcade`, `installation` and `enclosure`. The `whosonfirst://` hierarchy strategy adds any missing `common` ancestor to a hierarchy with a value of `-1`, so hierarchies for these placetypes can gain keys such as `country_id`.
* `Placetypes`, `PlacetypesForRoles` and the descendant functions now list a placetype's grandchildren before walking any of their subtrees, so the order differs.
* `Children` now returns results in a stable order.

`Children`, `Ancestors`, `Descendants` and related functions return cached slices. Copy a slice before modifying it.

## `findingaid`

* `resolver.ResolverInitializeFunc` is now `resolver.ResolverInitializationFunc`.
* The HTTP resolver returns an error if the response body is not a repository name. Surrounding whitespace is trimmed.

The command line tools for finding aids are now [`wof findingaid`](#command-line-tools) subcommands.

## `iterate/parquet`

The Parquet iterator is now part of the [`iterate`](../iterate/) package, which registers the `parquet://` scheme itself, and `iterate/parquet` has been removed.

* Delete any blank import of `.../iterate/parquet`. Rewriting `/v4/` to `/v5/` leaves an import which does not exist.
* `parquet.NewParquetIterator` and `parquet.ParquetIterator` are now `iterate.NewParquetIterator` and `iterate.ParquetIterator`.
* `parquet.ReadCloserAt` and `parquet.NewCachedReaderAt` are now in `github.com/sfomuseum/go-parquet`.

## `spelunker`

The code from [whosonfirst/spelunker](https://github.com/whosonfirst/spelunker) (`github.com/whosonfirst/spelunker/v2`) has been merged in to this module, mostly in the [`spelunker`](../spelunker/) package. Its applications are in [`app/spelunker`](../app/spelunker/). Update your imports:

| Before | v5 |
| --- | --- |
| `github.com/whosonfirst/spelunker/v2` | `github.com/whosonfirst/go-whosonfirst/v5/spelunker` |
| `.../spelunker/v2/http/...` | `.../go-whosonfirst/v5/spelunker/http/...` |
| `.../spelunker/v2/sql` | `.../go-whosonfirst/v5/spelunker/sql` |
| `.../spelunker/v2/opensearch` | `.../go-whosonfirst/v5/spelunker/opensearch` |
| `.../spelunker/v2/app/...` | `.../go-whosonfirst/v5/app/spelunker/...` |

* The web application is still [`wof-spelunker-httpd`](../cmd/wof-spelunker-httpd/). `wof-spelunker-index` is replaced by `wof index` (see [command line tools](#command-line-tools)).
* SQLite support now uses `modernc.org/sqlite` rather than `mattn/go-sqlite3`, and needs no build tags. Change `sql://sqlite3?dsn=...` to `sql://sqlite?dsn=...` and check any driver-specific DSN options.

See [SPELUNKER.md](SPELUNKER.md) for how to run it.

## `go-whosonfirst-tippecanoe`

The code from [whosonfirst/go-whosonfirst-tippecanoe](https://github.com/whosonfirst/go-whosonfirst-tippecanoe) has been merged in to this module. Update your imports:

| Before | v5 |
| --- | --- |
| `github.com/whosonfirst/go-whosonfirst-tippecanoe` | `github.com/whosonfirst/go-whosonfirst/v5/tippecanoe` |
| `github.com/whosonfirst/go-whosonfirst-tippecanoe/app/features` | `github.com/whosonfirst/go-whosonfirst/v5/app/tippecanoe/features` |

`IterwriterCallbackFuncBuilderOptions.IncludeAltFiles` is now `IncludeAltGeoms`.

The `features` command is now [`wof-tippecanoe-features`](../cmd/wof-tippecanoe-features/), built with `make cli-tippecanoe`. It is a separate tool, not a `wof` subcommand. Update your scripts:

* `-writer-uri` takes a single, plain value rather than one or more `runtimevar` URIs. It defaults to `jsonl://?writer=stdout://`, so `-writer-uri 'constant://?val=jsonl://?writer=stdout://'` can be removed.
* `-include-alt-files` is now `-include-alt-geoms`.
* `-monitor-uri` has been removed.
* The `-query`, `-query-mode`, `-git-*` and `-verbose` flags are new.

The standard places results which it writes follow v5 rules. In particular `mz:is_deprecated` is now `0`, rather than `-1`, for records without an `edtf:deprecated` property.

## Spelunker database table

The `spelunker` SQL table has been removed. The SQL Spelunker never read it: record pages are derived from the `geojson` table.

* `-spelunker-tables` still works and no longer creates the table. `-all` no longer creates it either.
* The `-spelunker` flag of `wof index sql`, `wof-sql-create` and `wof-sql-prune` has been removed. Remove it from your scripts.
* `database/sql/writer` now ignores a `spelunker=true` parameter.
* These have been removed from `database/sql/tables`: `SPELUNKER_TABLE_NAME`, `SpelunkerTable`, `SpelunkerTableOptions`, `DefaultSpelunkerTableOptions`, the `NewSpelunkerTable...` functions and `InitTablesOptions.Spelunker`.

Existing databases keep their `spelunker` table, but it is no longer updated or pruned. Unless your own code reads it, you can delete it:

```sql
DROP TABLE spelunker;
```

## `export`

`HasChanges` compares two documents. `Export` checks whether preparing one document changes it. For example, comparing a record missing a default property with itself returns `false`, but exporting it can add that property and return `true`.

* `HasChanges` formats both documents for comparison without applying defaults or allocating IDs. It ignores `wof:lastmodified`, but differences in `wof:created` still count.
* `Export` returns the original bytes without updating `wof:lastmodified` when only formatting differs. `WriteExportIfChanged` writes nothing in that case. Use `format.FormatBytes` if you need formatted output regardless of changes.
* `AssignPropertiesIfChanged` skips explicit assignments to `properties.wof:lastmodified`, even when other properties change. Use `AssignProperties` to set it explicitly.

## WebAssembly packages

All of the WebAssembly packages have moved under [`wasm/`](../wasm/). Their package names, which were all `wasm`, now match the directory names. The old import paths have been removed.

| v4 import path | v5 import path | v5 package name |
| --- | --- | --- |
| `.../v4/export/wasm` | `.../v5/wasm/export` | `export` |
| `.../v4/format/wasm` | `.../v5/wasm/format` | `format` |
| `.../v4/placetypes/wasm` | `.../v5/wasm/placetypes` | `placetypes` |
| `.../v4/validate/wasm` | `.../v5/wasm/validate` | `validate` |

Rewriting `/v4/` to `/v5/` in your imports is not enough for these packages. You also need to change the path and either update the package qualifier or import the package with an alias. The new names are the same as those of the packages they wrap, so you will need an alias if you import both:

```go
// v4
import "github.com/whosonfirst/go-whosonfirst/v4/format/wasm"

format_func := wasm.FormatFunc()
```

```go
// v5
import wasm "github.com/whosonfirst/go-whosonfirst/v5/wasm/format"

format_func := wasm.FormatFunc()
```

The names and signatures of the functions which return a `js.Func` have not changed. Neither have the JavaScript function names registered by the `cmd/wof-*-wasm` commands, or the output paths of the `make wasmjs` targets.

WebAssembly builds can not create new `wof:id` values. A record passed to the function returned by `PrepareWithoutTimestampsFunc` must already have a `wof:id` property.

v5 also adds WASI (`wasip1`) exports to these packages, for use from languages other than Go. See [wasm/README.md](../wasm/README.md).

## Dependencies

The module requires Go 1.27.5 or later and uses `encoding/json/v2` throughout. Compared with v4.13.1, the following dependencies changed major versions:

| Dependency | v4.13.1 | v5 |
| --- | --- | --- |
| `github.com/google/go-github` | v88 | v93 |
| `github.com/aaronland/go-http` | v3 and v4 | v5 |
| `github.com/aaronland/go-roster` | v1 | v2 |
| `github.com/aaronland/go-brooklynintegers-api` | v1 | v2 |

Update explicit client types and callback signatures as well as imports. For example, `github/client.NewClient` now returns a `*github.Client` from `github.com/google/go-github/v93/github`. The callbacks in `github/organizations` and `github/repositories` likewise use v93 types, which are not interchangeable with v88 types.

`go-reader/v2`, `go-writer/v3` and `opensearch-go/v4` retain their major versions. The `wof` command includes SQLite (`modernc.org/sqlite`), Postgres, MySQL and OpenSearch support without database build tags.

## Command line tools

Several standalone commands have been retired. Not all have direct replacements.

> **Warning:** `wof-export` wrote to STDOUT. `wof export` overwrites input files by default. Use `wof export -stdout` in pipelines.

| v4 | v5 |
| --- | --- |
| `wof-sql-index` | `wof index sql` |
| `wof-spelunker-index` | `wof index sql -spelunker-tables` or `wof index opensearch`, depending on the backend |
| `wof-opensearch-index` | `wof index opensearch` |
| `wof-export` | `wof export -stdout` for the old output behaviour. There is no `-exporter-uri` flag. |
| `wof-format` | `wof fmt` writes to STDOUT. Replace `-overwrite` with `-stdout=false`. Use shell redirection for `-output`; there is no `-check` mode. |
| `wof-validate` | `wof validate` |
| `wof-iterate-emit` | `wof emit` writes to STDOUT or to a file with `-out PATH`. |
| `wof-iterwriter` | `wof iter-writer`. It takes a single, plain `-writer-uri` value rather than one or more `runtimevar` URIs. |
| `wof-parquet-export` | `wof iter-writer -iterator-uri git:// -writer-uri 'parquet://{ROOT}/{repo}.parquet'`, replacing `-writer-root {ROOT}`. The `-git-*` flags are unchanged. `-iterator-uri` defaults to `repo://`, so pass `git://` explicitly to clone repositories. There is no default `-writer-uri`. |
| `wof-parquet-write` | `wof iter-writer -writer-uri parquet://{PATH}`, or `parquet://-` for STDOUT. |
| `wof-inner-point`, `wof-spatial-inner-point` | `wof label-centroid -geojson`. It takes one path per invocation, so use a shell loop for several. The point is rounded and has `lbl:latitude` and `lbl:longitude` properties instead of `hello`. |
| `features` (from `go-whosonfirst-tippecanoe`) | [`wof-tippecanoe-features`](#go-whosonfirst-tippecanoe) |
| `wof-sql-iterwriter` | No direct CLI replacement. Use `wof index sql` for bulk indexing or `database/sql/writer` in Go for streaming writes. |
| `wof-spatial-pip` | `wof pip` resolves `wof:parent_id`, `wof:hierarchy` and `wof:country`, not the list of spatial matches. Use `spatial/query` in Go for query results. |
| `wof-spatial-update-hierarchies` | `wof repip` writes changed records to STDOUT. Use `-stdout=false` to update files in place. |
| `wof-spatial-intersects` | [`wof intersects`](../wof/intersects/README.md). The only SQLite driver is `modernc.org/sqlite`, so replace `sqlite://sqlite3?dsn=...` with `sqlite://sqlite?dsn=...`. |
| `wof-fetch-records` | [`wof fetch`](../wof/fetch/README.md). The flags and `OFFLINE_` environment variables are unchanged. |
| `wof-iterate-count` | [`wof count`](../wof/count/README.md) |
| `wof-travel-id` | [`wof travel id`](../wof/travel/README.md). At least one `-source` is required. |
| `wof-travel-belongsto` | `wof travel belongsto`. `-mode` is an iterator URI and now defaults to `repo://`; a bare `repo` is not accepted. |
| `wof-findingaid-populate` | [`wof findingaid populate`](../wof/findingaid/README.md) |
| `wof-findingaid-read` | `wof findingaid read`. `-reader-uri` now defaults to `https://data.whosonfirst.org`. |
| `wof-findingaid-resolve` | `wof findingaid resolve`. `-resolver-uri` now has a default which uses `data.whosonfirst.org` instead of a finding aid. |
| `wof-findingaid-sources` | `wof findingaid sources` |
| `wof-placetypes` | [`wof placetypes list`](../wof/placetypes/README.md) |
| `wof-placetypes-ancestors` | `wof placetypes ancestors`. Lists all roles by default; pass `-role common` for the old default. |
| `wof-placetypes-children` | `wof placetypes children`. `-role` now filters the results; v4 ignored it. |
| `wof-placetypes-descendants` | `wof placetypes descendants`. Lists all roles by default; pass `-role common` for the old default. |
| `wof-placetypes-is-valid` | `wof placetypes is-valid` |

The `wof placetypes` subcommands write plain lines to STDOUT. The v4 tools logged to STDERR with timestamps, and all but `is-valid` also numbered each result. Update any script which parses that output.

The other `wof-findingaid-*` commands, and the `wof-placetypes-*` commands for compiling, rendering and WebAssembly, are still separate tools.

Check `wof <subcommand> -h` before updating scripts. Replace the removed Makefile targets `cli-export`, `cli-format`, `cli-placetypes` and `cli-validate` with `make cli-wof`. The `cli-findingaids` target no longer builds the `populate`, `resolve` and `sources` tools, which are also part of `make cli-wof`. The `cli-fetch`, `cli-travel` and `cli-iterate` targets have also been removed in favour of `make cli-wof`, and `cli-spatial` no longer builds `wof-spatial-intersects`. `make pip` now runs `wof pip`.

The `app/export`, `app/fetch/records`, `app/findingaid/resolve`, `app/iterate/count`, `app/iterate/emit`, `app/spatial/intersects`, `app/spatial/pip` and `app/spatial/hierarchy/update` packages were removed along with the commands that used them. `wof/export`, `wof/pip` and `wof/repip` expose `RunWithOptions` if you need a programmatic entry point; `wof/count`, `wof/emit`, `wof/fetch`, `wof/findingaid`, `wof/intersects`, `wof/placetypes` and `wof/travel` only implement `wof.Command`. If you built your own version of `wof-fetch-records` to register other readers or writers, [build a custom `wof`](../fetch/README.md) instead.

The `wof pip` and `wof repip` subcommands accept a new `-strategy` flag that takes a strategy URI such as `whosonfirst://` (default), `first://`, `forgiving://` or `single://`.

See [README.md](../README.md) and [cmd/](../cmd/) for details.
