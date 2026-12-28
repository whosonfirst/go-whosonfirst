# Iterating

_Note: This document was originally written by machines. It has been reviewed and approved by humans._

The [iterate](../iterate) package reads collections of Who's On First records from directories, files, Git repositories, databases and other sources. You choose a source with a URI and read its records with a Go [iterator](https://pkg.go.dev/iter).

* [Example](#example)
* [Concepts](#concepts)
* [Iterators](#iterators)
* [Filtering records](#filtering-records)
* [Concurrency, retries and path rules](#concurrency-retries-and-path-rules)
* [Writing your own iterator](#writing-your-own-iterator)
* [Tools and related packages](#tools-and-related-packages)

## Example

```go
package main

import (
	"context"
	"flag"
	"log"

	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
)

func main() {

	iterator_uri := flag.String("iterator-uri", "repo://", "A registered iterate.Iterator URI.")
	flag.Parse()

	ctx := context.Background()

	it, err := iterate.NewIterator(ctx, *iterator_uri)

	if err != nil {
		log.Fatalf("Failed to create iterator, %v", err)
	}

	defer it.Close()

	for rec, err := range it.Iterate(ctx, flag.Args()...) {

		if err != nil {
			log.Fatalf("Failed to iterate, %v", err)
		}

		body, err := rec.ReadAllAndClose()

		if err != nil {
			log.Fatalf("Failed to read %s, %v", rec.Path, err)
		}

		log.Printf("%s is %d bytes", rec.Path, len(body))
	}
}
```

## Concepts

Every iterator implements the `Iterator` interface:

```go
type Iterator interface {
	// Iterate returns an iter.Seq2[*Record, error] for each record encountered in one or more URIs.
	Iterate(context.Context, ...string) iter.Seq2[*Record, error]
	// Seen returns the total number of records processed so far.
	Seen() int64
	// IsIterating returns a boolean value indicating whether records are still being processed.
	IsIterating() bool
	// Close performs any implementation specific tasks before terminating the iterator.
	Close() error
}
```

There are two kinds of URI:

* The **iterator URI**, passed to `iterate.NewIterator`, selects the kind of iterator and configures it (`repo://?include=...`).
* The **source URIs**, passed to `Iterate`, say what to read. What they mean depends on the iterator.

Each `Record` has a `Path` and a `Body` (an `io.ReadSeekCloser`). You are responsible for closing `Body`, either directly or by calling `ReadAllAndClose`.

`iterate.IteratorSchemes()` returns the schemes registered in your program.

## Iterators

| Scheme | Source URIs | `Record.Path` | Import (below `github.com/whosonfirst/go-whosonfirst/v5`) |
| --- | --- | --- | --- |
| `repo://` | Who's On First repository directories | Path relative to `data/` | `iterate` |
| `directory://` | Directories | Path relative to the directory | `iterate` |
| `cwd://` | None (the current working directory is always used) | Path relative to the directory | `iterate` |
| `file://` | Files | The source URI | `iterate` |
| `filelist://` | Files listing one path per line | The listed path | `iterate` |
| `featurecollection://` | GeoJSON `FeatureCollection` files | `{URI}#{INDEX}` | `iterate` |
| `geojsonl://` | Line-separated GeoJSON files | `{URI}#{LINE}` (counting from 0) | `iterate` |
| `parquet://` | Parquet files, local or `http(s)://` | Who's On First relative path | `iterate` |
| `null://` | Ignored | No records | `iterate` |
| [`bucket-{SCHEME}://`](#bucket) | Paths in the bucket | Path in the bucket | `iterate/bucket` |
| [`git://`](#git) | Repository clone URLs | Path in the repository | `iterate/git` |
| [`githubapi://`](#githubapi) | Paths in the repository | Path in the repository | `iterate/git/github` |
| [`githuborg://`](#githuborg) | GitHub organizations | Path in each repository | `iterate/git/github` |
| [`reader://`](#reader) | Who's On First IDs or URIs | Who's On First relative path | `iterate/reader` |
| [`sql://`](#sql) | Database DSNs | The string `STDIN` | `iterate/sql` |

Apart from those in the `iterate` package itself, iterators are registered by importing their package for its side effects:

```go
import (
	_ "github.com/whosonfirst/go-whosonfirst/v5/iterate/git"
)
```

The `file://`, `filelist://`, `featurecollection://` and `geojsonl://` iterators accept `STDIN` as a source URI, to read from standard input.

The `directory://`, `repo://` and `cwd://` iterators yield every file they find, not only `.geojson` files.

### fs

To iterate an [fs.FS](https://pkg.go.dev/io/fs#FS) instance use `NewFSIterator`. It is not registered, since an `fs.FS` can not be expressed as a URI. The source URIs are the roots to walk:

```go
it, err := iterate.NewFSIterator(ctx, "fs://", your_fs)

if err != nil {
	return err
}

for rec, err := range it.Iterate(ctx, ".") {
	// ...
}
```

### parquet

Reads records from Parquet files, like those produced by [wof emit -format parquet](../wof/emit), and yields them as GeoJSON. Besides [filters](#filtering-records) it accepts these parameters, which apply to remote files:

| Name | Type | Notes |
| --- | --- | --- |
| `timeout` | duration | How long to wait for response headers. Default is `30s`; `0` disables the timeout. |
| `max-bytes` | int | The largest file to download. Default is no limit. |

### bucket

Reads from [gocloud.dev/blob](https://gocloud.dev/howto/blob/) buckets. Each provider's scheme is prefixed with `bucket-` to avoid collisions, so `file://` becomes `bucket-file://`. The source URIs are paths in the bucket:

```go
it, err := iterate.NewIterator(ctx, "bucket-file:///usr/local/data/whosonfirst-data-admin-ca")

for rec, err := range it.Iterate(ctx, "data") {
	// ...
}
```

Only the `fileblob` provider is loaded by default; import any others yourself. If a provider is registered after the `bucket` package is initialized, call `bucket.RegisterSchemes(ctx)` before creating the iterator.

The iterator URI is also used to open the bucket. The [filter](#filtering-records) and [`_` parameters](#concurrency-retries-and-path-rules) are removed first; any others are passed to the provider, which may reject parameters it does not recognize.

### git

```
git://{PATH}?{PARAMETERS}
```

Clones each repository and reads the `.geojson` files at the tip of a branch. `{PATH}` is an optional directory to clone into; if it is empty repositories are cloned into memory. The parameters are [filters](#filtering-records) and:

| Name | Type | Notes |
| --- | --- | --- |
| `branch` | string | The branch to read. Default is the repository's default branch. |
| `depth` | int | The number of commits to fetch. Default is 1. |
| `preserve` | bool | Do not remove repositories cloned to disk. Default is false. |

```go
it, err := iterate.NewIterator(ctx, "git:///tmp?preserve=true")

for rec, err := range it.Iterate(ctx, "https://github.com/sfomuseum-data/sfomuseum-data-architecture.git") {
	// ...
}
```

### githubapi

```
githubapi://{GITHUB_OWNER}/{GITHUB_REPO}?{PARAMETERS}
```

Reads files from a repository using the GitHub API. The source URIs are files or directories in the repository, for example `data`. The parameters are [filters](#filtering-records) and:

| Name | Type | Notes |
| --- | --- | --- |
| `access_token` | string | Required. A [GitHub API access token](https://docs.github.com/en/rest/authentication). |
| `branch` | string | The branch to read. |
| `concurrent` | bool | Fetch directory contents concurrently. Requests are still rate-limited, but you are more likely to reach GitHub's limits. |

### githuborg

```
githuborg://{PATH}?{PARAMETERS}
```

Lists an organization's repositories using the GitHub API and then reads them with the [git](#git) iterator. `{PATH}` and the parameters are the same as for `git://`, plus `dedupe` (bool) to skip records which occur in more than one repository.

The source URIs take the form:

```
{ORGANIZATION}://?prefix={PREFIX}&exclude={PREFIX}&access_token={TOKEN}
```

`prefix` and `exclude` match the start of repository names and may be repeated.

```go
it, err := iterate.NewIterator(ctx, "githuborg://?dedupe=true")

for rec, err := range it.Iterate(ctx, "sfomuseum-data://?prefix=sfomuseum-data-maps") {
	// ...
}
```

Source URIs also accept the following parameters to retry repositories which fail:

| Name | Type | Default | Notes |
| --- | --- | --- | --- |
| `retry` | bool | false | Try a repository again if reading it fails. |
| `max_retries` | int | 3 | The total number of attempts, including the first. |
| `retry_after` | int | 10 | Seconds to wait, multiplied by the attempt number. `0` disables retries. |

Records read before a failure are not yielded a second time.

### reader

```
reader://?reader={READER_URI}&{PARAMETERS}
```

Reads individual records with a [go-reader](https://github.com/whosonfirst/go-reader) instance. `{READER_URI}` is a URL-encoded reader URI, and the other parameters are [filters](#filtering-records). Import the package for your reader's scheme if go-reader does not provide it by default.

```go
it, err := iterate.NewIterator(ctx, "reader://?reader=fs%3A%2F%2F%2Fusr%2Flocal%2Fdata%2Fwhosonfirst-data-admin-ca%2Fdata")

for rec, err := range it.Iterate(ctx, "101736545") {
	// ...
}
```

### sql

```
sql://{ENGINE}?{PARAMETERS}
```

Reads records from the `geojson` table of a database. `{ENGINE}` is `sqlite`, `mysql` or `postgres`, all of which are compiled in without build tags. The source URIs are DSNs. The parameters are [filters](#filtering-records) and `processes` (int), the number of records processed at once, which defaults to the number of CPUs. Records are yielded in no particular order.

```go
it, err := iterate.NewIterator(ctx, "sql://sqlite")

for rec, err := range it.Iterate(ctx, "whosonfirst.db") {
	// ...
}
```

See [DATABASES.md](DATABASES.md) for how to create the database.

## Filtering records

Iterators accept `include` and `exclude` parameters, which filter records by their contents. The exception is `null://`, which yields nothing. Each value takes the form:

```
{PATH}={REGULAR EXPRESSION}
```

Paths use the [tidwall/gjson](https://github.com/tidwall/gjson) dot notation and regular expressions use [Go syntax](https://pkg.go.dev/regexp/syntax). For example:

```
repo://?include=properties.wof:placetype=region
```

Parameters may be repeated:

```
repo://?include=properties.wof:placetype=region&include=properties.wof:name=(?i)new.*
```

By default all the `include` queries must match for a record to be yielded, and all the `exclude` queries must match for it to be skipped. Set `include_mode` or `exclude_mode` to `ANY` to require only one match. The default is `ALL`.

Characters with a special meaning in URIs, such as `&`, `#` and `+`, need to be URL-encoded. For example a `+` must be written as `%2B`.

## Concurrency, retries and path rules

The `directory://`, `repo://`, `cwd://`, [bucket](#bucket) and [fs](#fs) iterators also accept the following parameters. **The other iterators ignore them.**

| Name | Type | Default | Notes |
| --- | --- | --- | --- |
| `_max_procs` | int | Number of CPUs | How many source URIs to process at once. |
| `_include` | regexp | | Only yield records whose `Path` matches. |
| `_exclude` | regexp | | Skip records whose `Path` matches. |
| `_exclude_alt` | bool | false | Skip alternate geometry files. |
| `_dedupe` | bool | false | Skip records which have already been yielded. |
| `_retry` | bool | false | Retry a source URI if reading it fails. |
| `_max_retries` | int | 1 | The total number of attempts, including the first. Only used if `_retry` is true. |
| `_retry_after` | int | 10 | Seconds to wait, multiplied by the attempt number. `0` disables retries. Only used if `_retry` is true. |
| `_with_stats` | bool | true | Log statistics while iterating. |
| `_stats_interval` | int | 60 | Seconds between statistics messages. |
| `_stats_level` | string | `INFO` | The `log/slog` level for statistics: `DEBUG`, `INFO`, `WARN` or `ERROR`. |

For example, to skip text files and alternate geometries:

```
directory://?_exclude=\.txt$&_exclude_alt=true
```

`_exclude_alt` and `_dedupe` rely on Who's On First filenames. Records with other names are skipped with a warning.

When there is more than one source URI, records from different sources may be interleaved. An error stops the iteration of the source in which it occurred (after any retries) but not of the others.

## Writing your own iterator

Implement the `Iterator` interface and register a constructor for your scheme:

```go
package custom

import (
	"context"
	"iter"

	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
)

func init() {
	iterate.MustRegisterIterator(context.Background(), "custom", NewCustomIterator)
}

type CustomIterator struct{}

func NewCustomIterator(ctx context.Context, uri string) (iterate.Iterator, error) {
	it := &CustomIterator{}
	return iterate.NewConcurrentIterator(ctx, uri, it)
}

func (it *CustomIterator) Iterate(ctx context.Context, uris ...string) iter.Seq2[*iterate.Record, error] {
	return func(yield func(*iterate.Record, error) bool) {
		// Yield records with iterate.NewRecord here
	}
}

// Seen is tracked by the concurrent iterator wrapping this one.
func (it *CustomIterator) Seen() int64 {
	return 0
}

func (it *CustomIterator) IsIterating() bool {
	return false
}

func (it *CustomIterator) Close() error {
	return nil
}
```

`iterate.NewIterator` returns whatever your constructor returns. Wrapping your iterator with `iterate.NewConcurrentIterator`, as above, adds support for the [`_` parameters](#concurrency-retries-and-path-rules). The wrapper calls your `Iterate` method with one source URI at a time, possibly from several goroutines at once. Filtering with `include` and `exclude` is up to your implementation; see the [filters](../iterate/filters) package and `iterate.ApplyFilters`.

## Tools and related packages

* [wof count](../wof/count) counts the records in one or more sources.

  ```
  $> go run ./cmd/wof count /usr/local/data/whosonfirst-data-admin-ca
  ```

* [wof emit](../wof/emit) writes records as GeoJSON, CSV, SPR or Parquet data.
* [wof iter-writer](../wof/iterwriter) copies records to a [go-writer](https://github.com/whosonfirst/go-writer) target.
* [wof-tippecanoe-features](../cmd/wof-tippecanoe-features) writes records as input for [tippecanoe](https://github.com/felt/tippecanoe).
* [iterate/writer](../iterate/writer) provides the callbacks used to send iterator records to a writer.
* [iterate/flags](../iterate/flags) provides command line flags whose values take the form `{ITERATOR_URI}#{SOURCE}|{SOURCE}`.
