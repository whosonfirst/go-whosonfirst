# sql

The `sql` package implements the [`Spelunker`](../spelunker.go) interface for Who's On First data indexed in SQL databases with [database/sql](https://pkg.go.dev/database/sql) drivers.

To run the web application with a SQL database see the [Spelunker documentation](../../docs/SPELUNKER.md).

## Drivers

| Engine | Driver name | Package | Notes |
| --- | --- | --- | --- |
| SQLite | `sqlite` | [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) | The most used and tested engine. |
| MySQL | `mysql` | [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql) | Experimental. |
| PostgreSQL | `postgres` | [lib/pq](https://github.com/lib/pq) | Experimental. There is no `search` table, so full-text search is not supported and `wof index sql -spelunker-tables` can not be used. |

All three drivers are built in to the Spelunker command line tools. No build tags are required.

## Usage

Instances are created with a URI in the form of:

```
sql://{DATABASE_ENGINE}?dsn={DATABASE_ENGINE_DSN}
```

Where `{DATABASE_ENGINE}` is a registered (imported) `database/sql` driver name and `{DATABASE_ENGINE_DSN}` is that driver's DSN string for connecting to the database. This package does not import any drivers so your code needs to:

```
import (
	"context"

	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	_ "github.com/whosonfirst/go-whosonfirst/v5/spelunker/sql"
	_ "modernc.org/sqlite"
)

sp, err := spelunker.NewSpelunker(context.Background(), "sql://sqlite?dsn=example.db")
```

## Indexing

Create the tables used by this package with [`wof index sql`](../../wof/index/):

```
$> ./bin/wof index sql \
	-spelunker-tables \
	-database-uri 'sql://sqlite?dsn=spelunker.db' \
	/usr/local/data/whosonfirst-data-admin-ca
```

The table schemas are defined in [`database/sql/tables`](../../database/sql/tables/). See [table presets](../../docs/DATABASES.md#table-presets) for the tables which are created.

## Things the `database/sql` Spelunker implementation does NOT do yet

These methods return `spelunker.ErrNotImplemented`:

* The tag methods: `GetTags`, `HasTag` and `HasTagFaceted`.
* The alternate placetype methods: `GetAlternatePlacetypes`, `HasAlternatePlacetype` and `HasAlternatePlacetypeFaceted`.

## Filtering by tag

Tags are not indexed in any table, so the `tag` filter searches the `wof:tags` property (exact match) of the GeoJSON records in the `geojson` table. This means:

* The `geojson` table needs to be populated. Records which are not in it never match and queries fail if the table does not exist.
* JSON support is required (SQLite's `json_each`, MySQL's JSON functions, Postgres' `jsonb`).
* It is slower than filtering on indexed columns, particularly when it is the only constraint on a large database.

Results can not be faceted by tag.

## Full-text search

Search behaves a little differently depending on the database engine:

* SQLite matches every term, and the words of a punctuated term (for example `stratford-upon-avon`) must be adjacent.
* MySQL matches every word, in any order. Words shorter than three characters and InnoDB stopwords (for example "of" and "the") are ignored, unless they end in `*`, so a query made up of only such words matches nothing. This assumes the default `innodb_ft_min_token_size` and stopword list.
* PostgreSQL is not supported: there is no `search` table schema for it.

## Tests

The MySQL search test is skipped unless the `WOF_TEST_MYSQL_DSN` environment variable is set, for example to `root@unix(/tmp/mysql.sock)/`. It creates, and drops, its own database.
