# database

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
| Spelunker | `-spelunker-tables` | `spr`, `spelunker`, `geojson` (with alternate geometries), `concordances`, `ancestors`, `search` |
| Spatial | `-spatial-tables` | `rtree`, `geojson`, `properties`, `spr` |
| Both | `-spelunker-tables -spatial-tables` | All of the above, sharing `spr` and `geojson` |
| All | `-all` | All the tables except `search` and `geometries` |

You can also select tables individually: `-ancestors`, `-concordances`, `-geojson`, `-geometries`, `-names`, `-properties`, `-rtree`, `-search`, `-spelunker`, `-spr` and `-supersedes`.

Keep the Spelunker and spatial tables in separate databases if you want to deploy those services independently, or combine them to have one file and no duplicated data. Indexing the `search` table can take a long time for large data sources.

### Engine support

SQLite is the most used and tested engine. Support for MySQL and PostgreSQL should be considered experimental.

| Engine | Limitations |
| --- | --- |
| SQLite | `-geometries` requires SpatiaLite, which the built-in driver does not provide. |
| MySQL | There is no `rtree` table, so `-rtree`, `-spatial-tables` and `-all` are not supported. |
| PostgreSQL | There are no `rtree` or `search` tables, so `-rtree`, `-search`, `-spelunker-tables` and `-all` are not supported. `-spatial-tables` uses the `geometries` table, which requires PostGIS, instead of `rtree`. |

MySQL `geojson` and `spelunker` tables created by earlier releases have an `alt` column and lack the `source`, `is_alt` and `alt_label` columns, so records can not be indexed in to them. Existing tables are not migrated: drop them and index your data again.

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

`-create-index` creates the index, using the bundled [v2 Spelunker mappings and settings](../database/opensearch/schema/v2/), before indexing. By default failed writes are logged and do not stop indexing; pass `-forgiving=false` to change that.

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

## History

These packages merge code from, and supersede, the following:

* [whosonfirst/go-whosonfirst-database](https://github.com/whosonfirst/go-whosonfirst-database)
* [whosonfirst/go-whosonfirst-database-sql](https://github.com/whosonfirst/go-whosonfirst-database-sql)
* [whosonfirst/go-whosonfirst-database-sqlite](https://github.com/whosonfirst/go-whosonfirst-database-sqlite)
* [whosonfirst/go-whosonfirst-mysql](https://github.com/whosonfirst/go-whosonfirst-mysql)
* [whosonfirst/go-whosonfirst-opensearch](https://github.com/whosonfirst/go-whosonfirst-opensearch)
* [whosonfirst/go-whosonfirst-elasticsearch](https://github.com/whosonfirst/go-whosonfirst-elasticsearch)

## See also

* [sfomuseum/go-database](https://github.com/sfomuseum/go-database/)
