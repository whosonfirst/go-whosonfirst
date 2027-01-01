# go-whosonfirst

Go package for common Who's On First functionality and interfaces.

## Documentation

[![Go Reference](https://pkg.go.dev/badge/github.com/whosonfirst/go-whosonfirst.svg)](https://pkg.go.dev/github.com/whosonfirst/go-whosonfirst/v5)

See [docs](docs/README.md) for an overview of the documentation, or the [cookbook](docs/cookbook/README.md) for examples of how to use this package in command line tools and library code.

## Motivation

This package is work in progress and aims to merge a whole bunch of disparate `go-whosonfirst-*` packages in to one.

The original design for the Who's On First (WOF) Go packages was to have a lot of small "composable" packages but over time this has made it difficult to reason about all of the (common) functionality available for working with WOF records. It also makes it a chore to apply security updates.

Since these packages were first started Go has gotten better at excluding unused code in imports so while package itself have many dependencies only those used in any given program should be imported in your tools.

### Versioning

#### v5

The "v5" version number reflects breaking changes to the [id](id) and [spatial/hierarchy](spatial/hierarchy) packages, and to the WebAssembly packages.

The WebAssembly packages now live under [wasm](wasm), and their package names have changed to match:

| v4 | v5 |
| --- | --- |
| `export/wasm` | `wasm/export` |
| `format/wasm` | `wasm/format` |
| `placetypes/wasm` | `wasm/placetypes` |
| `validate/wasm` | `wasm/validate` |

See [UPGRADING_V5.md](docs/UPGRADING_V5.md#webassembly-packages) for how to update your code. The last `v4.14.0` release is available in the [v4 branch](https://github.com/whosonfirst/go-whosonfirst/tree/v4).

_A note about this release: The `v5` release was produced with the use and aid of machines. Not for everything, but for `godoc` strings, READMEs, tests and the refactoring of the [spatial/hierarchy](spatial/hierarchy) package and the [cmd/wof](cmd/wof) tool. All of this work has been reviewed by humans. The decision (to use machines to produce this release) involved [a dubious moral calculus](https://www.tbray.org/ongoing/When/202x/2026/11/24/Can-AI-Be-Ethical) but it is the decision that was taken, in the effort to complete a major backwards-incompatible release in a shortened timeframe. Going forward, there is no intention of replacing humans as the principal actors involved in writing or maintaining this codebase._

#### v4

The "v4" version number reflected the largest version number plus one for the set of packages merged in to this one. Many of those packages will not have reached "v3" or even "v2".

Version "4" aimed to introduce the least amount of change as possible to existing package names and method signatures. The goal for version 4 was to only require changes to path imports in existing code and nothing else. Once it has seen actual production use and "baked" for a little while then it might be time to consider a version "5" which could potentially introduce backwards-incompatible changes.

For example the `whosonfirst/go-whosonfirst/v4/iterate` and `whosonfirst/go-whosonfirst/v4/github` packages may be refactored into non-WOF-specific packages. This remains "tomorrow's problem" for the time being.

## Command line tools

From the repository root, build just the [wof command](cmd/wof/README.md) and list its subcommands:

```sh
go install github.com/whosonfirst/go-whosonfirst/cmd/wof@latest
``

Or:

```sh
make cli-wof
./bin/wof -h
```

Run `make cli` to build `wof` and the standalone tools included in the Makefile's `cli` target. Binaries are written to `bin/`. See the [command-line tools](cmd/README.md) for individual commands.

## Packages

| Directory | Description |
| --- | --- |
| [`app`](app/) | Application code for the tools in `cmd`. `app/wof` imports the selected subcommands so they register with `wof` and dispatches the requested command. |
| [`concordances`](concordances/) | Lists distinct keys in `wof:concordances`, which links Who's On First records to identifiers from other datasets. |
| [`database`](database/) | `database/sql` opens SQL databases; its `tables`, `indexer`, `prune`, `spr`, and `writer` subpackages define tables, index and remove records, query standard places results, and write records. Under `database/opensearch`, `client`, `document`, `indexer`, `schema/v2`, and `writer` configure clients, transform and index records, define mappings, and write documents. See [DATABASES.md](docs/DATABASES.md) for indexing records. |
| [`derivatives`](derivatives/) | Registers record providers for generating derivative representations. `derivatives/http` parses requests and `derivatives/http/api` serves responses; `derivatives/image` and `derivatives/svg` render raster images and SVG. |
| [`edtf`](edtf/) | Updates legacy Extended Date/Time Format (EDTF) values in Who's On First records. |
| [`errors`](errors/) | The package at this path is named `derivatives`; it defines `ErrNotImplemented` and `ErrNotFound`. |
| [`export`](export/) | Prepares and validates records for storage. `HasChanges` compares two records without applying defaults. `WriteExportIfChanged` writes only when export changes the record. Both ignore formatting and `wof:lastmodified` differences. `export/properties` prepares individual properties, `export/app/export` provides a CLI runner. |
| [`feature`](feature/) | Defines feature-property errors. `feature/alt` handles alternate geometry records, `feature/constants` defines reserved IDs, and `feature/geometry` and `feature/properties` interpret record geometries and properties. |
| [`fetch`](fetch/) | Retrieves Who's On First records by ID and can recursively fetch their ancestors. |
| [`findingaid`](findingaid/) | Represents the repositories in a finding aid, which maps record IDs to their repositories. `findingaid/provider` supplies iterator sources, `findingaid/producer` builds the mappings (including SQL and document-store writers), `findingaid/resolver` looks them up, and `findingaid/reader` uses them to read records. |
| [`flags`](flags/) | Defines filter interfaces for Who's On First queries. The `custom`, `date`, `existential`, `geometry`, and `placetypes` subpackages implement filters for custom values, dates, record status, geometries, and place types. |
| [`format`](format/) | Formats Who's On First GeoJSON documents for storage. |
| [`geo`](geo/) | Finds a point inside an `orb` geometry. |
| [`geojson`](geojson/) | Configures the JSON encoder and decoder used by `orb`'s GeoJSON package. |
| [`github`](github/) | Groups GitHub API helpers: `github/client` configures clients, `github/organizations` lists and creates organization repositories, `github/repositories` lists changed files in commits, and `github/util` provides a legacy client helper. |
| [`x`](x/) | Experimental packages (`x/graph`, `x/validate/relationships`) that may change without notice. See [Graph databases](docs/DATABASES.md#graph-databases-experimental) and [Relationship validation](docs/VALIDATING_RELATIONSHIPS.md). |
| [`hierarchies`](hierarchies/) | Works with Who's On First record hierarchies, including labeling and merging them. |
| [`http`](http/) | Extracts Who's On First IDs from HTTP requests. `http/webfinger` resolves IDs through WebFinger. |
| [`id`](id/) | Generates Who's On First IDs using `github.com/sfomuseum/id` providers. `NewId(ctx)` uses the provider supplied through the context or the shared `brooklynintegers://` provider. |
| [`iterate`](iterate/) | Defines record iterators and implementations for local sources. The `bucket`, `git` (including `git/github`), `reader`, and `sql` subpackages add blob storage, Git and GitHub, reader-backed, and SQL sources. `iterate/filters` selects records, `iterate/flags` configures iterators from the CLI, `iterate/writer` forwards records to writers, and `iterate/fixtures` supports tests. See [ITERATING.md](docs/ITERATING.md). |
| [`names`](names/) | Processes multilingual record names. `names/tags` parses Who's On First language tags, and `names/utils` converts between those tags and RFC 5646. |
| [`parquet`](parquet/) | Converts Who's On First GeoJSON features to Parquet rows, writes them, finds records by ID in Parquet files, and registers the `parquet://` distribution used by [`wof dist`](wof/dist/). |
| [`placetypes`](placetypes/) | Defines place types and their hierarchical relationships. `placetypes/draw` graphs the relationships with Graphviz, and `placetypes/filter` selects place types. |
| [`properties`](properties/) | Reads machine-readable Who's On First property definitions. `properties/index` catalogs and indexes directories of those definitions. |
| [`reader`](reader/) | Reads records by ID through a `go-reader` backend as bytes, streams, or GeoJSON features. |
| [`sources`](sources/) | Looks up metadata about the data sources cited in Who's On First records. |
| [`spatial`](spatial/) | Defines spatial indexing and filtering interfaces. `spatial/application` configures indexes, `spatial/database` registers backends, and `spatial/filter`, `spatial/query`, `spatial/geo`, and `spatial/maptile` support spatial lookups. `spatial/hierarchy` and `spatial/hierarchy/strategy` resolve hierarchies from query results. `spatial/pmtiles` uses PMTiles with a cache subpackage; `spatial/sqlite` uses SQLite and includes a Well-Known Text parser. Under `spatial/grpc` are request helpers, server code, and generated bindings; under `spatial/www` are HTTP middleware, API handlers, and web assets. `spatial/fixtures` and `spatial/fixtures/microhoods` support tests. See [SPATIAL.md](docs/SPATIAL.md) for the databases and tools. |
| [`spelunker`](spelunker/) | Defines interfaces and types for querying Who's On First records. `spelunker/sql` and `spelunker/opensearch` implement the SQL and OpenSearch backends. See [SPELUNKER.md](docs/SPELUNKER.md) for the Spelunker web application. |
| [`spr`](spr/) | Defines standard places results (SPRs), compact summaries of Who's On First records. `spr/geojson` converts results to GeoJSON, `spr/sort` orders them, `spr/sqlite` queries them from SQLite, and `spr/util` converts a result to a string-valued map. |
| [`tippecanoe`](tippecanoe/) | Filters and transforms records into input for [tippecanoe](https://github.com/felt/tippecanoe). See [`wof-tippecanoe-features`](cmd/wof-tippecanoe-features/). |
| [`travel`](travel/) | Follows record links such as parents, hierarchy entries, and supersession links. `travel/traveler` provides handlers for individual relationship types. |
| [`uri`](uri/) | Parses and constructs record paths and URIs for primary records and alternate geometries. |
| [`validate`](validate/) | Checks record properties and GeoJSON syntax. For collection-wide checks, see [`x/validate/relationships`](x/validate/relationships/) and [Relationship validation](docs/VALIDATING_RELATIONSHIPS.md). |
| [`wasm`](wasm/) | WebAssembly bindings for preparing, formatting and validating records and querying placetypes, for JavaScript and WASI hosts. |
| [`wof`](wof/) | Registers and constructs subcommands for `cmd/wof`. |
| [`writer`](writer/) | Writes GeoJSON features or bytes through a `go-writer` backend, optionally applying a custom exporter. |

## Tests

| Command | Purpose |
| --- | --- |
| `make test` | Run the Go test suite with PMTiles support enabled. |
| `make fuzz` | Run the configured fuzz targets in `uri`, `format` and `export`. Use `make fuzz FUZZTIME=30s` to set the duration per target. |

## Build tags

SQLite (`modernc.org/sqlite`), Postgres, MySQL, and OpenSearch drivers are compiled in by default with no build tags required.

| Tag | Description |
| --- | --- |
| `pmtiles` | Enable the use of a `protomaps/go-pmtiles`-backed spatial database driver. |

The `no_*` build tags in [`app/wof`](app/wof/) exclude individual subcommands from `wof`. For example, to build without `edit`, `show` and `index`:

```sh
go build -tags 'no_edit,no_show,no_index' -o bin/wof ./cmd/wof
```

## Legacy package replacements

For Go imports, prefix the paths below with `github.com/whosonfirst/go-whosonfirst/v5/`. Where a repository was split, choose the subpackage that provides the functionality you need.

| Former repository | Replacement in v5 |
| --- | --- |
| [whosonfirst/wof-cli](https://github.com/whosonfirst/wof-cli) | Command: [`cmd/wof`](cmd/wof/); Go package: [`app/wof`](app/wof/) |
| [whosonfirst/go-reader-findingaid](https://github.com/whosonfirst/go-reader-findingaid) | [`findingaid/reader`](findingaid/reader/) |
| [whosonfirst/go-whosonfirst-concordances](https://github.com/whosonfirst/go-whosonfirst-concordances) | [`concordances`](concordances/) |
| [whosonfirst/go-whosonfirst-database](https://github.com/whosonfirst/go-whosonfirst-database) | [`database/sql`](database/sql/), [`database/opensearch/client`](database/opensearch/client/), [`database/opensearch/indexer`](database/opensearch/indexer/) |
| [whosonfirst/go-whosonfirst-edtf](https://github.com/whosonfirst/go-whosonfirst-edtf) | [`edtf`](edtf/) |
| [whosonfirst/go-whosonfirst-export](https://github.com/whosonfirst/go-whosonfirst-export) | [`export`](export/) |
| [whosonfirst/go-whosonfirst-feature](https://github.com/whosonfirst/go-whosonfirst-feature) | [`feature`](feature/) |
| [whosonfirst/go-whosonfirst-findingaid](https://github.com/whosonfirst/go-whosonfirst-findingaid) | [`findingaid`](findingaid/) |
| [whosonfirst/go-whosonfirst-flags](https://github.com/whosonfirst/go-whosonfirst-flags) | [`flags`](flags/) |
| [whosonfirst/go-whosonfirst-format](https://github.com/whosonfirst/go-whosonfirst-format) | [`format`](format/) |
| [whosonfirst/go-whosonfirst-id](https://github.com/whosonfirst/go-whosonfirst-id) | [`id`](id/) |
| [whosonfirst/go-whosonfirst-image](https://github.com/whosonfirst/go-whosonfirst-image) | [`derivatives/image`](derivatives/image/) |
| [whosonfirst/go-whosonfirst-iterate](https://github.com/whosonfirst/go-whosonfirst-iterate) | [`iterate`](iterate/) |
| [whosonfirst/go-whosonfirst-iterate-bucket](https://github.com/whosonfirst/go-whosonfirst-iterate-bucket) | [`iterate/bucket`](iterate/bucket/) |
| [whosonfirst/go-whosonfirst-iterate-git](https://github.com/whosonfirst/go-whosonfirst-iterate-git) | [`iterate/git`](iterate/git/) |
| [whosonfirst/go-whosonfirst-iterate-reader](https://github.com/whosonfirst/go-whosonfirst-iterate-reader) | [`iterate/reader`](iterate/reader/) |
| [whosonfirst/go-whosonfirst-iterwriter](https://github.com/whosonfirst/go-whosonfirst-iterwriter) | [`iterate/writer`](iterate/writer/) |
| [whosonfirst/go-whosonfirst-names](https://github.com/whosonfirst/go-whosonfirst-names) | [`names`](names/) |
| [whosonfirst/go-whosonfirst-placetypes](https://github.com/whosonfirst/go-whosonfirst-placetypes) | [`placetypes`](placetypes/) |
| [whosonfirst/go-whosonfirst-properties](https://github.com/whosonfirst/go-whosonfirst-properties) | [`properties`](properties/) |
| [whosonfirst/go-whosonfirst-reader](https://github.com/whosonfirst/go-whosonfirst-reader) | [`reader`](reader/) |
| [whosonfirst/go-whosonfirst-sources](https://github.com/whosonfirst/go-whosonfirst-sources) | [`sources`](sources/) |
| [whosonfirst/go-whosonfirst-spatial](https://github.com/whosonfirst/go-whosonfirst-spatial) | [`spatial`](spatial/) |
| [whosonfirst/go-whosonfirst-spatial-grpc](https://github.com/whosonfirst/go-whosonfirst-spatial-grpc) | [`spatial/grpc/request`](spatial/grpc/request/), [`spatial/grpc/server`](spatial/grpc/server/), [`spatial/grpc/spatial`](spatial/grpc/spatial/) |
| [whosonfirst/go-whosonfirst-spatial-pmtiles](https://github.com/whosonfirst/go-whosonfirst-spatial-pmtiles) | [`spatial/pmtiles`](spatial/pmtiles/) |
| [whosonfirst/go-whosonfirst-spatial-sqlite](https://github.com/whosonfirst/go-whosonfirst-spatial-sqlite) | [`spatial/sqlite`](spatial/sqlite/) |
| [whosonfirst/go-whosonfirst-spatial-www](https://github.com/whosonfirst/go-whosonfirst-spatial-www) | [`spatial/www/http`](spatial/www/http/), [`spatial/www/http/api`](spatial/www/http/api/) |
| [whosonfirst/go-whosonfirst-spr](https://github.com/whosonfirst/go-whosonfirst-spr) | [`spr`](spr/) |
| [whosonfirst/go-whosonfirst-spr-geojson](https://github.com/whosonfirst/go-whosonfirst-spr-geojson) | [`spr/geojson`](spr/geojson/) |
| [whosonfirst/go-whosonfirst-sqlite-spr](https://github.com/whosonfirst/go-whosonfirst-sqlite-spr) | [`spr/sqlite`](spr/sqlite/) |
| [whosonfirst/go-whosonfirst-tippecanoe](https://github.com/whosonfirst/go-whosonfirst-tippecanoe) | [`tippecanoe`](tippecanoe/), [`cmd/wof-tippecanoe-features`](cmd/wof-tippecanoe-features/) |
| [whosonfirst/go-whosonfirst-travel](https://github.com/whosonfirst/go-whosonfirst-travel) | [`travel`](travel/) |
| [whosonfirst/go-whosonfirst-uri](https://github.com/whosonfirst/go-whosonfirst-uri) | [`uri`](uri/) |
| [whosonfirst/go-whosonfirst-validate](https://github.com/whosonfirst/go-whosonfirst-validate) | [`validate`](validate/) |
| [whosonfirst/go-whosonfirst-writer](https://github.com/whosonfirst/go-whosonfirst-writer) | [`writer`](writer/) |
