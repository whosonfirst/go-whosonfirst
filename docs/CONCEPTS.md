# Concepts

Most programs in this module move Who's On First (WOF) records from one place to another. Four abstractions do that work:

| Concept | Question it answers | Interface | Defined in |
| --- | --- | --- | --- |
| Iterator | "Give me every record in these sources." | `iterate.Iterator` | [`iterate`](ITERATING.md) |
| Reader | "Give me the record at this path." | `reader.Reader` | [`whosonfirst/go-reader`](https://github.com/whosonfirst/go-reader) |
| Writer | "Store this record at this path." | `writer.Writer` | [`whosonfirst/go-writer`](https://github.com/whosonfirst/go-writer) |
| Database | "Index these records so I can query them." | Several (see [Databases](#databases)) | [`database`](../database/), [`spatial`](../spatial/), [`spelunker`](../spelunker/) |

```
                 ┌──────────┐   Record{Path, Body}   ┌──────────┐
 sources ──────▶ │ Iterator │ ─────────────────────▶ │  Writer  │ ──▶ files, stdout, Parquet, ...
 (repos, files,  └──────────┘           │            └──────────┘
  archives, DBs)                        │                  │
                                        │ indexers         │ some writers index
                                        ▼                  ▼
                                   ┌───────────────────────────┐
                                   │         Database          │ ──▶ queries (spatial, search, facets)
                                   └───────────────────────────┘
                                        │
                                        ▼ some databases can be read from
                                   ┌──────────┐
                                   │  Reader  │ ──▶ one record at a time
                                   └──────────┘
```

## The common currency

The unit passed between all of these is a WOF record: a GeoJSON `Feature` with `wof:` properties, handled as raw bytes or a stream. There is no shared record object with every property parsed. Code reads the properties it needs, for example with the [`properties`](../properties/) package. Query results are the exception: they are returned as [standard places results](#standard-places-results), a parsed summary of a record.

A record's location is normally derived from its `wof:id`. The [`uri`](../uri/) package turns an ID in to a relative path, and parses filenames back in to IDs:

```
101736545                          ──▶ 101/736/545/101736545.geojson
101736545 (alternate, "quattroshapes") ──▶ 101/736/545/101736545-alt-quattroshapes.geojson
```

Readers and writers work with these relative paths. Where the records actually live is decided by the URI used to create the reader or writer.

## Standard places results

A "standard places result" (SPR) is the minimum set of information needed to describe a place: enough to list it, plot it, filter it and find the full record. The idea comes from Flickr's [standard photos response](https://code.flickr.net/2008/08/19/standard-photos-response-apis-for-civilized-age), which does the same for photos.

It is defined by two interfaces in the [`spr`](../spr/) package. `spr.StandardPlacesResult` describes one place and `spr.StandardPlacesResults` is a list of them, returned by its `Results` method.

| About | Methods |
| --- | --- |
| Identity | `Id`, `ParentId`, `Name`, `Placetype`, `Country` |
| Location of the record | `Repo`, `Path`, `URI` |
| Position | `Latitude`, `Longitude`, `MinLatitude`, `MinLongitude`, `MaxLatitude`, `MaxLongitude` |
| Dates | `Inception`, `Cessation`, `LastModified` |
| Existential flags | `IsCurrent`, `IsCeased`, `IsDeprecated`, `IsSuperseded`, `IsSuperseding` |
| Relationships | `BelongsTo`, `Supersedes`, `SupersededBy` |

An SPR does not include the geometry, only a centroid and bounding box, or any other properties. To get those, read the record with a [reader](#readers) using `Path`.

### Creating one

`spr.WhosOnFirstSPR` derives an SPR from the bytes of a record:

```go
body, err := wof_reader.LoadBytes(ctx, r, 101736545)

s, err := spr.WhosOnFirstSPR(body)

fmt.Println(s.Name(), s.Placetype(), s.Latitude(), s.Longitude())
```

It returns an error for alternate geometries, which lack most of these properties. Use `spr.WhosOnFirstAltSPR` for those. It fills the gaps with placeholders: the placetype is `alt`, the parent ID is `-1` and the flags are unknown.

### Where you will see them

* Spatial databases return `StandardPlacesResults` from point-in-polygon and intersects queries, and [filters](../spatial/filter/) are applied to SPRs.
* [Spelunkers](#spelunkers-querying) return them for lookups, lists and searches.
* The `spr` table in [`database/sql/tables`](../database/sql/tables/) stores one per row, and [`spr/sqlite`](../spr/sqlite/) turns rows back in to results.
* [`wof emit`](../wof/emit/README.md) writes them with `-format spr`, `spr-geojson` (as the properties of a Feature) or `csv`.

### Serialization

The interfaces do not define an exchange format, and implementations are not required to provide one. `WhosOnFirstSPR` results encode to JSON like this (shortened):

```json
{
  "wof:id": 101736545,
  "wof:parent_id": 890458661,
  "wof:name": "Montreal",
  "wof:placetype": "locality",
  "wof:country": "CA",
  "wof:repo": "whosonfirst-data-admin-ca",
  "wof:path": "101/736/545/101736545.geojson",
  "mz:uri": "https://data.whosonfirst.org/101/736/545/101736545.geojson",
  "mz:latitude": 45.572744,
  "mz:longitude": -73.586295,
  "mz:is_current": 1,
  "edtf:inception": "1642-05-17",
  "wof:belongsto": [102191575, 85633041, 136251273, 890458661]
}
```

Don't assume every implementation encodes the same way. For example, `wof:id` and `wof:parent_id` are strings in results read from SQL tables, and alternate geometry results have fewer keys. In Go, use the methods.

Other differences between implementations:

* Results read from SQL tables have an empty `URI`. Their `Path` is derived from the ID alone, so for an alternate geometry it is the path of the main record.
* `Inception` and `Cessation` return `nil` for alternate geometry results created by `WhosOnFirstAltSPR`.

### Working with results

* [`spr/sort`](../spr/sort/) orders results by `name://`, `placetype://` or `inception://`. Additional sorters break ties.
* [`spr/geojson`](../spr/geojson/) reads the record for each result and returns them all as a GeoJSON FeatureCollection.
* [`spr/util`](../spr/util/) converts a result to a `map[string]string`, as used for CSV output.

## URIs and registration

Iterators, readers, writers, spatial databases and spelunkers are all created from a URI. The scheme selects an implementation:

```go
it, err := iterate.NewIterator(ctx, "repo://")
r, err := reader.NewReader(ctx, "repo:///usr/local/data/whosonfirst-data-admin-ca")
wr, err := writer.NewWriter(ctx, "stdout://")
db, err := database.NewSpatialDatabase(ctx, "sqlite://sqlite?dsn=wof.db")
```

Implementations register their schemes in an `init` function. A scheme only exists if its package has been imported, often with a blank import:

```go
import _ "github.com/whosonfirst/go-whosonfirst/v5/database/sql/writer" // wof-sql://
```

SQL-backed implementations also need a `database/sql` driver. Importing `github.com/whosonfirst/go-whosonfirst/v5/database/sql` registers the `sqlite` driver.

## Iterators

An iterator walks one or more sources and yields `iterate.Record` values:

```go
type Record struct {
	Path string
	Body io.ReadSeekCloser
}
```

The URI passed to `NewIterator` says *how* to walk. The strings passed to `Iterate` say *what* to walk:

```go
it, err := iterate.NewIterator(ctx, "repo://?include=properties.wof:placetype=region")

if err != nil {
	return err
}

defer it.Close()

for rec, err := range it.Iterate(ctx, "/usr/local/data/whosonfirst-data-admin-ca") {

	if err != nil {
		return err
	}

	err = process(ctx, rec) // your code

	rec.Body.Close()

	if err != nil {
		return err
	}
}
```

The consumer closes each `Body`.

| Scheme | Sources are | `Record.Path` is |
| --- | --- | --- |
| `repo://` | WOF data repositories (their `data` folder is walked) | a file path |
| `directory://`, `cwd://` | folders | a file path |
| `file://`, `filelist://` | files, or lists of files | a file path |
| `geojsonl://`, `featurecollection://` | files holding many records | the source file plus a `#{N}` suffix |
| `parquet://` | Parquet files, local or over HTTP | the WOF relative path |
| `reader://?reader={URI}` | record paths, fetched with a Reader | the WOF relative path |
| `sql://{ENGINE}` | DSNs of databases with a `geojson` table | the literal string `STDIN` |
| `git://` | Git repositories | a filename within the repository |
| `null://` | ignored | (yields nothing) |

The `git`, `reader` and `sql` iterators are in subpackages of `iterate`, as are iterators for GitHub and [Go Cloud](https://gocloud.dev/howto/blob/) buckets.

### Filtering and concurrency

There are two sets of options, and they do not apply to the same iterators:

* `include` and `exclude` query parameters match on the *contents* of a record. Support is implemented by each iterator. The GitHub organization iterator is different: its `exclude` parameter filters repository names.
* Parameters starting with `_` (`_exclude_alt`, `_include`, `_exclude`, `_dedupe`, `_retry`, `_max_procs` and so on) come from a wrapper created by `iterate.NewConcurrentIterator`. It is applied by the `directory`, `cwd` and `repo` iterators, `iterate.NewFSIterator` and the bucket iterators which use it. Other iterators ignore these parameters.

The wrapper walks several sources at once, so don't depend on the order of records.

## Readers

A reader fetches one record at a time by path:

```go
Read(ctx, path) (io.ReadSeekCloser, error)
Exists(ctx, path) (bool, error)
ReaderURI(ctx, path) string
```

The [`reader`](../reader/) package in this module is a set of helpers on top of this interface which take an ID instead of a path: `LoadReadCloser`, `LoadBytes` and `LoadFeature`.

```go
f, err := reader.LoadFeature(ctx, r, 101736545)
```

Available readers include:

* `go-reader` itself: `repo`, `cwd`, `fs`, `http(s)`, `sql`, `stdin`, `null`, and `multi` to try several in turn.
* [`findingaid/reader`](../findingaid/reader/): looks up which repository holds an ID, then fetches the record from it (see [Finding aids](#finding-aids)).
* Spatial databases: `sqlite` and `pmtiles` are also registered as readers.

Code which needs *related* records, such as a parent or ancestors, takes a reader. That way it works whether those records are local files, on the web or in a database.

## Writers

A writer stores a stream at a path:

```go
Write(ctx, path, io.ReadSeeker) (int64, error)
WriterURI(ctx, path) string
Flush(ctx) error
Close(ctx) error
SetLogger(ctx, *log.Logger) error
```

`go-writer` provides `repo`, `cwd`, `fs`, `stdout`, `io` and `null` writers, and `writer.NewMultiWriter` to send each record to several. Other implementations in or used by this module:

| Scheme | Package | Writes to |
| --- | --- | --- |
| `wof-sql://` | [`database/sql/writer`](../database/sql/writer/) | SQL tables |
| `opensearch://` | [`database/opensearch/writer`](../database/opensearch/writer/) | An OpenSearch index |
| `sqlite://` | [`spatial/sqlite`](../spatial/sqlite/) | A spatial database |
| `parquet://` | [`parquet`](../parquet/) | A single Parquet file |
| `jsonl://`, `featurecollection://` | `go-writer-jsonl`, `go-writer-featurecollection` | A single JSON lines or GeoJSON file |

Some things to keep in mind:

* **Not every writer uses the path.** File-like writers use it to decide where to put the record. Database and single-file writers identify records from their contents and ignore it. The return value also varies, and may be `0` or a row count rather than a number of bytes.
* **Always call `Close`, and check its error.** Some writers buffer data: a Parquet file is not complete, and bulk OpenSearch writes may not be sent, until the writer is closed.
* **Writers store what they are given.** To format and update a record the WOF way (for example, its `wof:lastmodified` date) use the [`writer`](../writer/) package in this module. `writer.WriteBytes` and `writer.WriteFeature` run the record through an [exporter](../export/), derive the path from the result and then call `Write`. Use them for records you are editing, not for copies which should be unchanged.

## Connecting iterators to writers

Copying records is a loop over an iterator which calls `Write`. [`iterate/writer`](../iterate/writer/) has callbacks for the body of that loop, and [`app/iterate/writer`](../app/iterate/writer/) runs the whole loop (it is what `wof iter-writer` uses).

The one thing to get right is the path. `Record.Path` depends on the iterator, so it is not necessarily a WOF relative path:

* `DefaultIterwriterCallback` parses `Record.Path` as a WOF filename and writes to the corresponding relative path.
* `PathCallback` wraps another callback. If `Record.Path` isn't a WOF filename (as with `geojsonl://` or `sql://`) it derives one from the record's contents first.

This example copies the records in a repository in to a SQLite database, then reads one back:

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/whosonfirst/go-reader/v2"
	_ "github.com/whosonfirst/go-whosonfirst/v5/database/sql"
	_ "github.com/whosonfirst/go-whosonfirst/v5/database/sql/writer"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	iterwriter "github.com/whosonfirst/go-whosonfirst/v5/iterate/writer"
	wof_reader "github.com/whosonfirst/go-whosonfirst/v5/reader"
	"github.com/whosonfirst/go-writer/v3"
)

func main() {

	ctx := context.Background()

	it, err := iterate.NewIterator(ctx, "repo://?_exclude_alt=true")

	if err != nil {
		log.Fatal(err)
	}

	defer it.Close()

	wr, err := writer.NewWriter(ctx, "wof-sql://sqlite?dsn=wof.db&geojson=true")

	if err != nil {
		log.Fatal(err)
	}

	cb := iterwriter.PathCallback(iterwriter.DefaultIterwriterCallback(false))

	for rec, err := range it.Iterate(ctx, "/usr/local/data/whosonfirst-data-admin-ca") {

		if err != nil {
			log.Fatal(err)
		}

		err = cb(ctx, rec, wr)
		rec.Body.Close()

		if err != nil {
			log.Fatal(err)
		}
	}

	err = wr.Close(ctx)

	if err != nil {
		log.Fatal(err)
	}

	r, err := reader.NewReader(ctx, "sql://sqlite/geojson/id/body?dsn=wof.db&parse-uri=true")

	if err != nil {
		log.Fatal(err)
	}

	f, err := wof_reader.LoadFeature(ctx, r, 101736545)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(f.Properties["wof:name"])
}
```

`parse-uri=true` tells the `sql` reader to turn the path it is given back in to an ID, which is what the `geojson` table is keyed on. A lookup by ID can't choose between a record and its alternate geometries, which is why they are excluded here.

## Databases

There is no single "database" interface. There are three layers, for three jobs.

### SQL and OpenSearch indexes (writing)

[`database/sql`](../database/sql/) stores records in a set of tables ([`database/sql/tables`](../database/sql/tables/)), each holding one view of a record: its raw GeoJSON, standard places result, names, ancestors, spatial index, search text and so on. You choose the tables you need.

There are two ways to fill them:

* The `wof-sql://` writer, which indexes one record per `Write`. It is convenient anywhere a writer is expected.
* [`database/sql/indexer`](../database/sql/indexer/), which runs an iterator itself, loads records concurrently and commits them in batches. Prefer it for large imports. It can also use a *reader* to fetch and index related records which were not in the sources.

[`database/opensearch`](../database/opensearch/) does the equivalent for OpenSearch, with its own schema, indexer and writer.

### Spatial databases (writing, reading and spatial queries)

`database.SpatialDatabase`, in [`spatial/database`](../spatial/database/), combines all the ideas above. It is a `reader.Reader`, a `writer.Writer` and a `spatial.SpatialIndex`, which adds `IndexFeature`, `RemoveFeature`, point-in-polygon and intersects queries.

Implementing the interface does not mean supporting every method:

| Implementation | Indexing | Notes |
| --- | --- | --- |
| [`sqlite`](../spatial/sqlite/) | `IndexFeature` or `Write` | Persistent |
| `rtree` | `IndexFeature` only (`Write` returns an error) | In memory |
| [`pmtiles`](../spatial/pmtiles/) | None | Read-only tiles. Requires the `pmtiles` build tag. |

To load a spatial database from an iterator use `database.IndexDatabaseWithIterator` or `IndexDatabaseWithIterators`. These only index records with `Polygon` or `MultiPolygon` geometries.

Because a spatial database is also a reader, and reading from the SQLite or in-memory implementations reconstructs a record from what was indexed, don't assume that what you read is identical to what you wrote.

### Spelunkers (querying)

`spelunker.Spelunker`, in [`spelunker`](../spelunker/), is a query interface for browsing and search: records by ID, descendants, facets, placetypes, concordances, full text search and so on. It has SQL and OpenSearch implementations. It has no write methods, so the data is loaded beforehand with the indexers or writers described above.

## Finding aids

WOF data is split across many repositories, and a record's ID says nothing about which one holds it. A finding aid is an index which answers that one question: ID in, repository name (`wof:repo`) out. It doesn't store the records.

It connects the other concepts: an iterator is used to build it, and a reader is used to consume it.

```
 Provider ──▶ sources ──▶ Iterator ──▶ Producer ──▶ finding aid
                                                        │
 ID ──▶ findingaid:// Reader ──▶ Resolver ◀─────────────┘
                 │                  │
                 │◀── repo name ────┘
                 ▼
        a second Reader for that repository ──▶ record
```

### Building

A [`producer.Producer`](../findingaid/producer/) populates a finding aid. Its `PopulateWithIterator` method takes an iterator URI and sources, and runs the loop itself. Alternate geometries are skipped, since they live in the same repository as their record. IDs come from `wof:id` in each record, so iterator paths don't need to be WOF filenames.

A warning is logged for any ID found in more than one repository during a producer's run. With `-atomic` each source has its own producer, so duplicates across sources aren't detected.

The `parquet` producer holds its rows in memory and writes them, sorted by ID, when it is closed. Sorting lets a lookup read only a small part of the file. Identical rows are written once, but an ID with conflicting repositories keeps them all and the resolver returns an error for it.

A [`provider.Provider`](../findingaid/provider/) is optional and supplies the list of sources. The `github` provider lists the repositories in a GitHub organization.

```
go run ./cmd/wof findingaid populate -producer-uri 'sql://sqlite?dsn=fa.db' /usr/local/data/whosonfirst-data-admin-ca
```

### Resolving

A [`resolver.Resolver`](../findingaid/resolver/) has one lookup method, `GetRepo(ctx, id)`, and returns `resolver.ErrNotFound` for unknown IDs. What a producer writes determines which resolver can read it:

| Producer | Resolver |
| --- | --- |
| `sql://sqlite?dsn=...` | `sqlite://?dsn=...` |
| Go Cloud docstore schemes, such as `awsdynamodb://` | the same scheme |
| `parquet://` | `parquet://`, for a local path or (with `?uri=`) an HTTP(S) URL |
| `csv://` | None. Load the CSV files with `wof-findingaid-csv2sql` or `wof-findingaid-csv2docstore` first. |

The producers also include `stdout`, `null` and `multi`, which feeds several producers from one iteration.

There are also resolvers which need no producer of their own:

* `http(s)://` asks a web service, such as [`wof-findingaid-resolverd`](../cmd/wof-findingaid-resolverd/) (which serves any other resolver) or `https://data.whosonfirst.org/findingaid`.
* `reader://` fetches the record with a reader and returns its `wof:repo`.
* `multi://` tries several resolvers in turn.
* `cache://?resolver={URI}` keeps another resolver's answers in memory.

### Reading

The `findingaid://` reader combines a resolver with a *URI template*. For each request it resolves the ID to a repository name, expands `{repo}` in the template to get a reader URI, and reads the record with that reader. The template decides where records come from: GitHub, a web server or local checkouts.

```go
import _ "github.com/whosonfirst/go-whosonfirst/v5/findingaid/reader"

r, err := reader.NewReader(ctx, "findingaid://sqlite?dsn=fa.db&template=repo:///usr/local/data/{repo}")

f, err := wof_reader.LoadFeature(ctx, r, 101736545)
```

The resolver is written in a slightly different form inside a `findingaid://` URI:

| Reader URI | Resolver used |
| --- | --- |
| `findingaid://sqlite?dsn=fa.db` | SQLite |
| `findingaid://awsdynamodb/{TABLE}?partition_key=id&region={REGION}&credentials={CREDENTIALS}` | DynamoDB |
| `findingaid://https/data.whosonfirst.org/findingaid` | HTTP |
| `findingaid://parquet/path/to/fa.parquet` | Parquet, local |
| `findingaid://parquet?uri=https://example.com/fa.parquet` | Parquet, local or remote |
| `findingaid://multi?resolver={URI}&resolver={URI}` | Each in turn, until one knows the ID |

In the `multi` form each `{URI}` is a resolver URI, escaped, and may carry its own `template`. Without a template, records are read from the `whosonfirst-data` repositories on GitHub.

A remote Parquet finding aid is read with HTTP range requests, fetching only what each lookup needs. If the server doesn't support them the whole file is downloaded and kept in memory.

A finding aid is a snapshot. Records added or moved to another repository after it was built won't be found, or will be looked for in the wrong place, until it is rebuilt.

## Other outputs

Some outputs don't fit a single writer. A `distribution.Distribution` ([`distribution`](../distribution/)) produces a set of related files from several sources. It hands out a `writer.Writer` for each source, so the same iterator loop can feed it, and `Commit` then completes the files and describes them. See [`wof dist`](../wof/dist/README.md).

## Which one do I need?

| I want to... | Use |
| --- | --- |
| Process every record in a repository | An iterator |
| Fetch a few records by ID | A reader, with the helpers in [`reader`](../reader/) |
| Fetch records by ID without knowing their repository | A finding aid and the `findingaid://` reader |
| Save records I have edited | [`writer.WriteBytes`](../writer/) with a writer |
| Convert or copy a whole repository | An iterator and a writer |
| Find which places contain a point | A spatial database |
| Search and browse records | An indexed database and a spelunker |
| Summarize a record without passing around the whole Feature | [`spr.WhosOnFirstSPR`](../spr/) |
