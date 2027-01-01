# database

_Note: This document was originally written by machines. It has been reviewed and approved by humans._

Packages and tools for indexing Who's On First records in SQL and OpenSearch databases.

| Package | Description |
| --- | --- |
| [`sql`](../database/sql/) | Imports the SQLite, MySQL and PostgreSQL drivers. |
| [`sql/tables`](../database/sql/tables/) | Table definitions and schemas. |
| [`sql/indexer`](../database/sql/indexer/) | Indexes the records from an iterator in batches. |
| [`sql/prune`](../database/sql/prune/) | Removes all the records from tables. |
| [`sql/spr`](../database/sql/spr/) | Queries standard places results (SPR). |
| [`sql/writer`](../database/sql/writer/) | A `go-writer` implementation which writes records to tables one at a time. |
| [`opensearch/client`](../database/opensearch/client/) | Configures OpenSearch clients. |
| [`opensearch/document`](../database/opensearch/document/) | Transforms records in to OpenSearch documents. |
| [`opensearch/indexer`](../database/opensearch/indexer/) | Indexes the records from an iterator. |
| [`opensearch/schema`](../database/opensearch/schema/) | Index mappings and settings. |
| [`opensearch/writer`](../database/opensearch/writer/) | A `go-writer` implementation which writes records to an index. |

## Building

Run these commands from the root of the repository. Binaries are written to `bin/`.

```sh
make cli-wof         # the wof command, used to index records
make cli-database    # the wof-sql-* and wof-opensearch-* tools
```

SQLite ([modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite)), MySQL ([go-sql-driver/mysql](https://github.com/go-sql-driver/mysql)), PostgreSQL ([lib/pq](https://github.com/lib/pq)) and OpenSearch support are built in. No build tags are required.

## Indexing records

Use `wof index sql` or `wof index opensearch`. These replace the retired `wof-sql-index`, `wof-sql-iterwriter`, `wof-spelunker-index` and `wof-opensearch-index` commands.

Both commands read records with an [iterator](ITERATING.md), `repo://` by default. Use `-iterator-uri` to choose another one. Flags must come before the source paths.

## SQL databases

Databases are identified by a URI in the form of `sql://{ENGINE}?dsn={DSN}` where `{ENGINE}` is `sqlite`, `mysql` or `postgres` and `{DSN}` is specific to that driver. For example `sql://sqlite?dsn=whosonfirst.db`.

### wof index sql

```sh
./bin/wof index sql \
  -spelunker-tables \
  -database-uri 'sql://sqlite?dsn=spelunker.db' \
  /usr/local/data/whosonfirst-data-admin-ca
```

Records are loaded concurrently (see `-processes`) and committed in batches by a single writer. Run `./bin/wof index sql -h` for all the options.

### Table presets

| Preset | Flags | Tables |
| --- | --- | --- |
| Spelunker | `-spelunker-tables` | `spr`, `geojson` (with alternate geometries), `concordances`, `ancestors`, `search` |
| Spatial | `-spatial-tables` | `rtree`, `geojson`, `properties`, `spr` |
| Spelunker and spatial | `-spelunker-tables -spatial-tables` | Both sets, sharing `spr` and `geojson` |
| [Graph (experimental)](#graph-databases-experimental) | `-graph-tables` | `spr`, `geojson`, `ancestors`, `supersedes` |
| All | `-all` | All the tables except `search` and `geometries` |

You can also select tables individually: `-ancestors`, `-concordances`, `-geojson`, `-geometries`, `-names`, `-properties`, `-rtree`, `-search`, `-spr` and `-supersedes`.

Keep the Spelunker and spatial tables in separate databases if you want to deploy those services independently, or combine them to have one file and no duplicated data. Indexing the `search` table can take a long time for large data sources.

### Graph databases (experimental)

**Graph databases are experimental.** The [graph API](../graph/) and its indexing requirements may change. A graph database here is a way to query relationships declared by Who's On First records. It does not require a separate graph engine, a spatial index or a running Spelunker. Implementations use [memory](../graph/memory/), [SQL](../graph/sql/) or [OpenSearch](../graph/opensearch/).

Use the memory implementation when you want to inspect a selection of source documents. Use SQL to explore a previously indexed collection one neighborhood at a time without loading the whole collection into the viewer. SQLite is the tested starting point. The SQL implementation also has MySQL and PostgreSQL query paths; treat those as experimental.

#### OpenSearch graph compatibility

**Try the existing index first.** `graph_opensearch.NewDatabase(ctx, "opensearch://localhost:9200/places")` opens one index. `graph_opensearch.NewDatabaseWithClient(ctx, client, "places")` borrows an existing `*opensearchapi.Client`. Both require permission to read mappings and search. `db.Capabilities()` returns a copy of the detected capabilities. Reopen after adding hierarchy roles, changing mappings or switching an alias. Use a stable index with one principal per ID for consistent pagination.

| Index | Principal records | Reverse hierarchy membership |
| --- | --- | --- |
| Compatible v2 | Exclude nonempty `src:alt_label` or `wof:alt_label`; missing, null and empty labels are principal | Match any mapped role under `wof:hierarchy`, excluding the requested record itself |
| v5 | Filter `graph_is_principal: true` | Match `hierarchy_ids` directly |
| Custom | Use the same rules based on actual mappings, not the index name | Both derived fields must be present together or both absent |
| Partial migration | Opening fails for an incomplete pair or documents missing the principal marker | Finish regenerating documents before reopening |

The adapter requires `_source` with the original relationship declarations and an indexed integer `wof:id` with numeric sorting. Parent, supersession and hierarchy IDs can be integers or canonical decimal strings in exact `keyword` fields, including dynamic `.keyword` subfields. Analyzed text alone, floating-point identifiers and non-searchable hierarchy objects are not supported. On a dynamically mapped v2 index, missing fields mean no indexed values yet. The fallback discovers custom roles such as `gallery_id`; it never substitutes `wof:belongsto`. A large number of roles can reach the server's Boolean clause limit. Use v5 in that case.

`SchemaVersion` is zero when `_meta.version` is absent. Metadata describes the intended schema, not the contents of every record. The principal-marker check cannot detect stale derived values or distinguish a missing `hierarchy_ids` from an indexed empty array. The adapter does not repair source data or recover precision lost during earlier indexing.

#### Building an OpenSearch graph index

The [v5 schema](../database/opensearch/schema/v5/) is an opt-in revision of the Spelunker document format, not an OpenSearch server version. Create a fresh index from source features:

```sh
./bin/wof index opensearch -create-index -forgiving=false \
  -client-uri 'opensearch://localhost:9200/places-v5?schema=v5' \
  /usr/local/data/whosonfirst-data-admin-ca
```

Use `schema=v5` on **every write**, including updates without `-create-index`. The default remains v2. Copying v2 documents with `_reindex` alone does not derive the new fields. Rebuild from source before switching readers; incompatible field types cannot be changed in place.

`document.PrepareSpelunkerV5Document` retains v2 name, concordance and placetype enrichments and original hierarchy branches in `_source`. The mappings explicitly use `long` for `wof:id`, `wof:parent_id`, `wof:belongsto`, `wof:supersedes`, `wof:superseded_by` and `hierarchy_ids`. The last field contains distinct nonnegative IDs from all hierarchy branches except the record itself. It does not use `wof:belongsto`. The boolean `graph_is_principal` excludes alternate geometries without filtering out historical places.

The v5 mapping also declares numeric hierarchy roles (`wof:hierarchy.*_id`), timestamps and eight EDTF range bounds, signed numeric `mz:` status flags and exact repository, country, placetype-name and geometry metadata fields. Both `media:properties` and the older `media:properites` spelling are mapped. Adding `_meta` or a template does not rewrite existing documents. Templates affect newly mapped fields only. Mapping changes alone cannot populate the graph fields; they require document regeneration. No new `wof:` existential flags are inferred.

The adapter implements `graph.Database`, not `graph.FeatureReader`. A host can supply a separate GeoJSON endpoint. Neither `wof experimental graph` nor the Spelunker server selects this adapter automatically.

#### V5 existential flags and facets

V5 uses the same property helpers as the SQL Standard Places Response (SPR). It preserves `mz:is_current` exactly as supplied, including its absence. The indexer never repairs inconsistent status or infers reciprocal relationships from other documents.

| Indexed field | Interpretation |
| --- | --- |
| `mz:is_ceased` | Missing or unknown cessation is `-1`, open (`..`) is `0`, and a known cessation is `1`. |
| `mz:is_deprecated` | Missing or `-` is `0`, unknown is `-1`, and a known deprecation is `1`. |
| `mz:is_superseded` | `1` if `wof:superseded_by` is nonempty, otherwise `0`. |
| `mz:is_superseding` | `1` if `wof:supersedes` is nonempty, otherwise `0`. Both supersession flags can be true. |
| `mz:is_alt` | `1` for a nonempty `src:alt_label` or `wof:alt_label`, otherwise `0`. `graph_is_principal` is the inverse. |

Unlike v2's binary lifecycle enrichment, v5 distinguishes unknown from false. Empty dates and legacy `u` and `uuuu` are unknown. An alternate's `alt_label` keyword contains the resolved label. The original label fields remain unchanged. Conflicting labels or source values inconsistent with the derived fields cause an indexing error.

For existing facet queries, `wof:is_ceased`, `wof:is_superseded`, `wof:is_superseding` and `wof:is_alt` are OpenSearch field aliases for the corresponding `mz:` fields. They are not additional `_source` properties. OpenSearch cannot write through aliases, so v5 rejects source records declaring those names. Audit custom datasets before migration and use `-forgiving=false` to surface conflicts. `wof:alt_label` is a real source field, not an alias; use `alt_label` for aggregation across both naming conventions.

Regenerate documents in a fresh v5 index to populate these fields. Adding mappings alone cannot change old binary values, and an existing concrete field cannot be replaced in place by an alias.

#### Building a SQL graph index

Choose **one** of these examples. Both use the normal SQL indexer and produce the same four tables:

```sh
./bin/wof index sql -graph-tables \
  -database-uri 'sql://sqlite?dsn=graph.db' \
  /usr/local/data/whosonfirst-data-admin-ca

./bin/wof index sql -graph-tables \
  -database-uri 'sql://sqlite?dsn=canada.db' \
  -iterator-uri parquet:// /usr/local/data/whosonfirst-data-admin-ca.parquet
```

`-graph-tables` combines with other presets. It does not change what `-spatial-tables` or `-spelunker-tables` selects on its own. The SQL create and prune tools also accept the flag, and the SQL writer accepts `graph-tables=true`. Creating empty tables is **not** the same as indexing the records.

The graph preset in `wof index sql` skips editor backups ending in `~` and checks principal records with the graph parser before writing them. Valid decimal strings in historical supersession arrays are accepted; malformed identifiers must not silently turn into Earth (ID `0`). The usual SQL indexer and SPR requirements still apply, including a usable geometry, name, placetype, repository and parent ID. A partial source selection is fine: a referenced place need not be present.

| Table | What it answers | What it cannot tell you on its own |
| --- | --- | --- |
| `spr` | Which records declare this exact `wof:parent_id`? How many? | Whether this ID occurs in another hierarchy branch. |
| `ancestors` | Which records mention this ID in `wof:hierarchy`? | Which roles appeared together in a particular branch. |
| `supersedes` | Which records declare a predecessor or successor involving this ID? | Whether a missing reciprocal claim is an error or the other record is outside the index. |
| `geojson` | What did the record actually declare, including all hierarchy branches? What is its geometry? | Whether another source supplied a competing copy of the same principal ID. |

For example, a place with parent `-4` may have two hierarchies mentioning two different counties. It is a hierarchy member of both, but it is not a direct child of either. A value found only in `wof:belongsto` does not make it a hierarchy member. Negative parent IDs are sentinels, not places. ID `0` is a valid parent. `GetMembers` excludes the record's own ID and returns a member once even if several branches refer to the same ancestor.

Supersession queries preserve the declaring record. If record `1` declares `wof:superseded_by: [2]` and record `2` declares `wof:supersedes: [1]`, the result contains `(1, 1, 2)` and `(2, 1, 2)` in `(ID, SupersededID, SupersededByID)` order. These are two assertions about one chronological transition, not a cycle. Repeated identical triples collapse. Inspect the original arrays for details such as which property declared a self-link.

#### Browsing a graph

Open the Canadian index from the example above with [wof experimental graph](../wof/experimental/README.md):

```sh
./bin/wof experimental graph -database-uri 'sql://sqlite?dsn=canada.db' -id 1108955767
```

Omit `-id` to start with ID lookup. To browse without building a database, pass iterator sources instead of `-database-uri`. Experimental commands may change without notice, with no guarantee of backwards compatibility between releases.

#### Querying from Go

The same `graph.Database` methods work with either backend. This example retrieves one page of immediate children. Call `GetMembers` instead to query hierarchy membership.

```go
// Imports: "context", "errors", "fmt",
// "github.com/whosonfirst/go-whosonfirst/v5/x/graph" and
// graph_sql "github.com/whosonfirst/go-whosonfirst/v5/x/graph/sql".
func listChildren(ctx context.Context, db graph.Database, id int64) error {

    children, err := db.GetChildren(ctx, id, graph.Page{Limit: 25})

    if err != nil {
        return fmt.Errorf("Failed to query children, %w", err)
    }

    for _, child := range children {
        fmt.Println(child.ID, child.Name)
    }

    return nil
}

func example(ctx context.Context) (err error) {

    db, err := graph_sql.NewDatabase(ctx, "sql://sqlite?dsn=canada.db")

    if err != nil {
        return err
    }
    defer func() {
        err = errors.Join(err, db.Close())
    }()

    return listChildren(ctx, db, 101736545)
}
```

Pages have a positive `Limit` and a zero-based `Offset`. Results are sorted by numeric WOF ID and include historical records but not alternate geometries. `CountChildren` counts only direct children. `GetRecord` returns `graph.ErrNotFound` for an unresolved ID. Reverse queries can still find assertions about that ID. `GetSupersessionDeclarations` returns all declarations involving the requested endpoint, not just those made by it.

`graph_sql.NewDatabase` opens an existing SQLite file read-only. `graph_sql.NewDatabaseWithConnection(ctx, conn)` borrows an existing `*sql.DB`; the caller retains ownership. SQL reads the stored feature to reconstruct a `graph.Record`, not just the SPR columns. Complete GeoJSON retrieval is a separate, optional `graph.FeatureReader` capability.

For an in-memory query, call `g, err := graph.Load(ctx, "repo://", sources, nil)`, check `err`, then pass `memory.NewDatabase(g)` to `listChildren`. Build the graph before sharing it and treat returned records as read-only. Equivalent copies share one representative. Conflicting IDs return `graph.ErrConflict` and do not contribute ambiguous reverse links. Use `g.Records(id)` to inspect all source documents. **SQL indexes one principal record per ID**, so use the source graph, not an SQL index, to audit conflicting documents.

The [viewer](../graph/app/) accepts `app.Options{Database: db}` instead of iterator sources. It borrows the database, starts with ID lookup instead of scanning for roots, and does not expose a reload operation. It uses the database as its feature reader when available, or accepts a separate `FeatureReader`. Without either, graph navigation still works and a host can supply feature URLs.

The browser fetches the complete feature once from `id/{id}/geojson`, relative to the viewer's mount point. The map and properties sidebar share that response. This does not change how SQL reconstructs graph records.

To reuse a host's existing GeoJSON endpoint, use `app.Options{Database: db, GeoJSONURI: "/id/{id}/geojson"}`. The template must contain `{id}`. The browser contacts the host directly and the viewer does not register a local GeoJSON handler.

#### Existing SQL databases

Opening a graph database checks for the required columns, not the completeness of their contents. If a table is missing or stale, index the same source selection with `-graph-tables`. Use a fresh database for an exact snapshot if source records have been removed. Do not assume that adding an empty `supersedes` table means that there are no supersession relationships.

New `supersedes` tables include indexes for both traversal directions. Existing tables remain usable without them. For an existing default-named table, check which indexes are already present and run only the missing statements once:

```sql
CREATE INDEX supersedes_by_superseded ON supersedes (superseded_id, superseded_by_id);
CREATE INDEX supersedes_by_superseded_by ON supersedes (superseded_by_id, superseded_id);
```

### Engine support

SQLite is the most used and tested engine. Support for MySQL and PostgreSQL should be considered experimental.

| Engine | Limitations |
| --- | --- |
| SQLite | `-geometries` requires SpatiaLite, which the built-in driver does not provide. |
| MySQL | There is no `rtree` table, so `-rtree`, `-spatial-tables` and `-all` are not supported. |
| PostgreSQL | There are no `rtree` or `search` tables, so `-rtree`, `-search`, `-spelunker-tables` and `-all` are not supported. `-spatial-tables` uses the `geometries` table, which requires PostGIS, instead of `rtree`. |

MySQL `geojson` tables created by earlier releases (prior to `v5`) have an `alt` column and lack the `source`, `is_alt` and `alt_label` columns, so records can not be indexed in to them. Existing tables are not migrated: drop them and index your data again.

### Creating and pruning tables

`wof index sql` creates any tables it needs. These tools accept the same table flags and `-database-uri`:

| Tool | Description |
| --- | --- |
| [`wof-sql-create`](../cmd/wof-sql-create/) | Creates tables without indexing any records. |
| [`wof-sql-prune`](../cmd/wof-sql-prune/) | Removes **all** the records from the selected tables. |

```sh
./bin/wof-sql-create -spatial-tables -database-uri 'sql://sqlite?dsn=spatial.db'
./bin/wof-sql-prune -spatial-tables -database-uri 'sql://sqlite?dsn=spatial.db'
```

### Writing records from Go

Import [`database/sql/writer`](../database/sql/writer/) to register the `wof-sql://` scheme with [go-writer](https://github.com/whosonfirst/go-writer). The writer URI takes the same engine and DSN, with tables selected by query parameters:

```
wof-sql://sqlite?dsn=spatial.db&spatial-tables=true
```

This scheme is not registered in the `wof` command.

## OpenSearch

### Client URIs

`wof index opensearch` and the Go packages identify an index with a URI in the form of:

```
opensearch://{HOST}:{PORT}/{INDEX}?{PARAMETERS}
```

| Parameter | Description |
| --- | --- |
| `username`, `password` | Credentials for authenticated connections. |
| `aws-credentials-uri` | An [aaronland/go-aws](https://github.com/aaronland/go-aws) credentials URI used to sign requests to Amazon OpenSearch Service. |
| `require-tls` | Use HTTPS. Otherwise connections use HTTP unless the port is 443. |
| `insecure` | Don't verify TLS certificates. |
| `debug` | Log requests and responses to STDOUT. |

### wof index opensearch

```sh
./bin/wof index opensearch \
  -client-uri 'opensearch://localhost:9200/whosonfirst?require-tls=true&insecure=true&username=admin&password={PASSWORD}' \
  -create-index \
  /usr/local/data/whosonfirst-data-admin-ca
```

`-create-index` uses the bundled [v2 Spelunker mappings and settings](../database/opensearch/schema/v2/) by default. Set `schema=v5` in the client URI for a [graph-compatible index](#building-an-opensearch-graph-index). By default failed writes are logged and do not stop indexing; pass `-forgiving=false` to change that.

### Managing indices

These tools are configured with flags rather than a client URI: `-opensearch-endpoint` (default `https://localhost:9200`), `-opensearch-username`, `-opensearch-password`, `-opensearch-insecure` and `-opensearch-aws-credentials-uri`. Most also take `-opensearch-index`.

| Tool | Description |
| --- | --- |
| [`wof-opensearch-create-index`](../cmd/wof-opensearch-create-index/) | Create an index. |
| [`wof-opensearch-delete-index`](../cmd/wof-opensearch-delete-index/) | Delete an index. |
| [`wof-opensearch-list-indices`](../cmd/wof-opensearch-list-indices/) | List indices. |
| [`wof-opensearch-indices-stats`](../cmd/wof-opensearch-indices-stats/) | Retrieve index statistics. |
| [`wof-opensearch-get-mapping`](../cmd/wof-opensearch-get-mapping/) | Retrieve the field mappings for an index. |
| [`wof-opensearch-put-mapping`](../cmd/wof-opensearch-put-mapping/) | Update the field mappings for an index. |
| [`wof-opensearch-put-settings`](../cmd/wof-opensearch-put-settings/) | Update the settings for an index. |
| [`wof-opensearch-query`](../cmd/wof-opensearch-query/) | Query an index. |
| [`wof-opensearch-sign-request`](../cmd/wof-opensearch-sign-request/) | Sign a request using AWS credentials. Not built by `make cli-database`. |

```sh
./bin/wof-opensearch-query \
  -opensearch-username admin \
  -opensearch-password '{PASSWORD}' \
  -opensearch-insecure \
  -opensearch-index whosonfirst \
  -opensearch-query-id 101736545
```

## Other ways to index records

| Tool / Package | Use case |
| --- | --- |
| [`spatial/database`](../spatial/database/), [`spatial/sqlite`](../spatial/sqlite/), [`spatial/pmtiles`](../spatial/pmtiles/) | Spatial databases for point-in-polygon and intersects queries: an in-memory R-tree, SQLite, or PMTiles on demand. |
| [`wof iter-writer`](../wof/iterwriter/) with a `parquet://` writer | Export records to Parquet files. |

## See also

* [sfomuseum/go-database](https://github.com/sfomuseum/go-database/)
