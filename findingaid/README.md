# findingaid

Who's On First (WOF) records are split across many repositories, and a record's ID says nothing about which one holds it. A finding aid is an index which answers that one question: given an ID, what is the name of its repository (`wof:repo`)? It doesn't store the records.

This means an application can fetch any record on demand, for example from GitHub, without keeping a local database of all of them.

## Concepts

```
 Provider ──▶ sources ──▶ Iterator ──▶ Producer ──▶ finding aid
                                                        │
 ID ──▶ findingaid:// Reader ──▶ Resolver ◀─────────────┘
                 │                  │
                 │◀── repo name ────┘
                 ▼
        a second Reader for that repository ──▶ record
```

| Concept | Package | Role |
| --- | --- | --- |
| Provider | [`provider`](provider/) | Lists the sources to index. Optional. |
| Producer | [`producer`](producer/) | Builds a finding aid from the records in those sources. |
| Resolver | [`resolver`](resolver/) | Looks up the repository name for an ID. |
| Reader | [`reader`](reader/) | Looks up the repository and then reads the record from it. |

Providers, producers and resolvers are created from URIs, where the scheme selects the implementation. Each package has `Register...`, `New...` and `Schemes` functions, so you can add your own.

Database drivers aren't all imported by these packages. Your program must import the ones its URIs need, for example `modernc.org/sqlite` for a `sql://sqlite` producer or `gocloud.dev/docstore/awsdynamodb/v2` for DynamoDB.

## Providers

```go
type Provider interface {
	IteratorSources(context.Context) ([]string, error)
	IteratorSourcesWithURITemplate(context.Context, string) ([]string, error)
}
```

The only implementation is `github://{ORGANIZATION}`, which lists an organization's repositories. It accepts the `prefix`, `exclude`, `access_token`, `forked`, `not_forked` and `updated_since` query parameters. `updated_since` is a Unix timestamp or an ISO 8601 duration.

## Producers

```go
type Producer interface {
	PopulateWithIterator(context.Context, string, ...string) error
	Close(context.Context) error
}
```

`PopulateWithIterator` takes an [iterator](../docs/ITERATING.md) URI and sources. Always call `Close` and check its error: some producers don't finish writing until then.

| URI | Output |
| --- | --- |
| `sql://{ENGINE}?dsn={DSN}` | `catalog` (record ID, repository ID) and `sources` (repository ID, name) tables. |
| `awsdynamodb://...` and other Go Cloud docstore schemes | One `id`, `repo_name` document per record. |
| `parquet://{PATH}` | A Parquet file with `id` and `repo` columns, sorted by ID. |
| `csv://?archive={PATH}` | A `.tar.gz` archive containing `catalog.csv` and `sources.csv`. |
| `stdout://` | An `{id} {repo}` line per record. |
| `multi://?producer={URI}&producer={URI}` | Feeds several producers at once from a single iteration. |
| `null://` | Nothing. |

With `multi`, a producer which fails stops receiving records while the others carry on, and all of their errors are returned. Each record is passed to the producers in turn, so the slowest one sets the pace.

### How records are indexed

The producers which write data share one loop:

* The ID is read from `wof:id` in the record, so files don't need WOF filenames. A record without one is an error.
* Alternate geometries are skipped, since they belong to the same repository as their record. A file is treated as alternate if either its name or its `src:alt_label` / `wof:alt_label` property says so.
* The repository is read from `wof:repo`. The `sql`, `csv` and docstore producers accept `?path-repo=` to read it from a different property.

### Duplicate IDs

A warning is logged when an ID is found in more than one repository, followed by a count when the producer is closed. It isn't an error. What gets stored depends on the producer:

| Producer | Result for a conflicting ID |
| --- | --- |
| `sql`, docstore | The last repository seen replaces the others. |
| `parquet` | A row is kept for each, and the resolver returns an error for that ID. |
| `csv`, `stdout` | Every record is written. |

Only duplicates seen by the same producer are detected. Rows left in a database by an earlier run aren't checked.

### Repository IDs

The `sql` and `csv` producers give each repository a numeric ID, which only links the rows of a finding aid; record IDs are always the existing `wof:id`. By default it is a 64-bit [snowflake ID](https://github.com/sfomuseum/id), generated locally with no network access. A `sql` producer reuses any ID already in its database.

A `csv` run assigns new IDs each time, so IDs in one archive mean nothing in another. `wof-findingaid-csv2sql` translates them: a repository which is already in the database keeps its ID there.

### SQL transactions

The `sql` producer commits every 10,000 records, so an interrupted run can lose the last uncommitted batch, and other writers to the same SQLite file may be blocked while a batch is open. `wof-findingaid-csv2sql` loads each archive in one transaction: either all of it is stored or none of it.

### Parquet

Rows are held in memory, then sorted and written by `Close`, in row groups of up to 1,048,576 rows. The `id` column is delta encoded, `repo` is dictionary encoded and both are compressed with zstd. An existing file is only replaced if that succeeds, and nothing is written if populating failed.

Sorting matters because a resolver uses the minimum and maximum ID of each page to decide which ones to read. In an unsorted file most pages may contain any given ID. Files written without sorting or these encodings still work, but should be regenerated to get faster lookups and smaller files.

## Resolvers

```go
type Resolver interface {
	GetRepo(context.Context, int64) (string, error)
	Close() error
}
```

An unknown ID is reported as `resolver.ErrNotFound` (except by `reader://`).

| URI | Looks in |
| --- | --- |
| `sqlite://?dsn={DSN}` (or `sqlite3://`) | A database written by the `sql` producer or `wof-findingaid-csv2sql`. |
| `awsdynamodb://...` and other Go Cloud docstore schemes | A collection written by the docstore producer or `wof-findingaid-csv2docstore`. |
| `parquet:///{PATH}` or `parquet://?uri={PATH_OR_URL}` | A Parquet finding aid, local or over HTTP(S). |
| `http://...`, `https://...` | A web service which returns the repository name for `{URL}/{ID}`. Accepts `timeout`, `max-body-bytes` and `user-agent` parameters. |
| `reader://?reader={READER_URI}&strategy={fname\|uri}` | No index: reads the record itself and returns its `wof:repo`. |
| `multi://?resolver={URI}&resolver={URI}` | Each resolver in turn, until one succeeds. |
| `cache://?resolver={URI}&size={N}&ttl={DURATION}` | Another resolver, keeping its answers in memory. |

Remote Parquet files are read with HTTP range requests if the server supports them. Otherwise the whole file is downloaded in to memory.

`cache` is useful in front of remote resolvers. The `resolver` value must be URL-escaped. It keeps up to `size` answers (default 10,000), discarding the least recently used, for `ttl` (default `5m`; `0` means until discarded). Errors, including unknown IDs, aren't cached.

See [`resolver/README.md`](resolver/README.md) for details.

## Reader

Importing [`reader`](reader/) registers the `findingaid://` scheme with [`go-reader`](https://github.com/whosonfirst/go-reader):

```
findingaid://{RESOLVER_SCHEME}/{PATH}?{QUERY}&template={TEMPLATE}
findingaid://multi?resolver={RESOLVER_URI}&resolver={RESOLVER_URI}
```

The repository name replaces `{repo}` in the template to make the URI of a second reader. The default template points to the `whosonfirst-data` organization on GitHub. With `multi`, each resolver can have its own template.

The reader for each repository is created once and reused. This also reuses its rate limit: the `go-reader` HTTP reader allows three requests a second, which now applies to all the reads from one repository. Add `reader-cache=false` to the `findingaid://` URI to create a reader for every request instead.

See [`reader/README.md`](reader/README.md) for examples.

## Which format?

| Format | Suited to | Trade-off |
| --- | --- | --- |
| SQLite | Local lookups, incremental updates | The file must be local. |
| Parquet | Publishing one static file over HTTP | Rebuilt from scratch, and building needs memory for every row. |
| DynamoDB or another docstore | A shared, hosted index | A service to run and pay for. |
| CSV | Moving data in to a database | Can't be queried directly. |

## Example

Build a Parquet finding aid and look up an ID. Error handling is abbreviated.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/producer"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/resolver"
)

func main() {

	ctx := context.Background()

	p, err := producer.NewProducer(ctx, "parquet:///tmp/findingaid.parquet")

	if err != nil {
		log.Fatal(err)
	}

	err = p.PopulateWithIterator(ctx, "repo://", "/usr/local/data/sfomuseum-data-maps")

	if err != nil {
		log.Fatal(err)
	}

	err = p.Close(ctx)

	if err != nil {
		log.Fatal(err)
	}

	r, err := resolver.NewResolver(ctx, "parquet:///tmp/findingaid.parquet")

	if err != nil {
		log.Fatal(err)
	}

	defer r.Close()

	repo, err := r.GetRepo(ctx, 1746160269)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(repo)
}
```

## Tools

`make cli-wof` builds [`wof findingaid`](../wof/findingaid/), and `make cli-findingaids` builds the other tools.

| Command | Purpose |
| --- | --- |
| [`wof findingaid sources`](../wof/findingaid/README.md#wof-findingaid-sources) | Lists the sources from a provider. |
| [`wof findingaid populate`](../wof/findingaid/README.md#wof-findingaid-populate) | Runs a producer. With `-atomic` it makes a separate finding aid for each source. |
| [`wof findingaid resolve`](../wof/findingaid/README.md#wof-findingaid-resolve) | Looks up IDs with a resolver. |
| [`wof findingaid read`](../wof/findingaid/README.md#wof-findingaid-read) | Reads records with a `findingaid://` reader. |
| [`wof-findingaid-resolverd`](../cmd/wof-findingaid-resolverd/) | Serves a resolver over HTTP. |
| [`wof-findingaid-csv2sql`](../cmd/wof-findingaid-csv2sql/) | Loads CSV archives in to a SQL database. |
| [`wof-findingaid-csv2docstore`](../cmd/wof-findingaid-csv2docstore/) | Loads CSV archives in to a docstore. |
| [`wof-findingaid-create-dynamodb-tables`](../cmd/wof-findingaid-create-dynamodb-tables/) | Creates the DynamoDB table. |
| [`wof-findingaid-create-dynamodb-import`](../cmd/wof-findingaid-create-dynamodb-import/) | Converts CSV archives to a CSV file for DynamoDB's S3 import. |

See [`AWS.md`](AWS.md) for notes on running a finding aid with DynamoDB and Lambda.
