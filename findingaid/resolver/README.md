# findingaid/resolver

Look up the name of the repository (`wof:repo`) which holds a Who's On First record. Resolvers query [finding aids](../README.md) built with [`findingaid/producer`](../producer/).

To go on and read the record itself use [`findingaid/reader`](../reader/README.md).

## Example

_Error handling omitted for brevity._

```go
package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/resolver"
	_ "modernc.org/sqlite"
)

func main() {

	ctx := context.Background()

	r, _ := resolver.NewResolver(ctx, "sqlite://?dsn=fa.db")
	defer r.Close()

	repo, err := r.GetRepo(ctx, 101736545)

	if errors.Is(err, resolver.ErrNotFound) {
		fmt.Println("Unknown ID")
		return
	}

	fmt.Println(repo)
}
```

## Interface

```go
type Resolver interface {
	GetRepo(context.Context, int64) (string, error)
	Close() error
}
```

`GetRepo` returns `ErrNotFound` for an unknown ID, except as noted for `reader://`.

Use `RegisterResolver` to add an implementation and `Schemes` to list the registered ones.

## Resolvers

Database drivers aren't imported by this package. Your program must import the ones it needs.

### sqlite

```
sqlite://?dsn={DSN}
sqlite3://?dsn={DSN}
```

Queries the `catalog` and `sources` tables written by the `sql` producer or `wof-findingaid-csv2sql`. Requires `modernc.org/sqlite`.

### awsdynamodb

```
awsdynamodb://{TABLE}?region={REGION}&partition_key=id&credentials={CREDENTIALS}
```

Reads documents with `id` and `repo_name` fields, as written by the docstore producer or `wof-findingaid-csv2docstore`. See [aaronland/gocloud](https://github.com/aaronland/gocloud) for the parameters and [`AWS.md`](../AWS.md) for notes on deployment.

Other [Go Cloud docstore](https://gocloud.dev/howto/docstore/) schemes can be added with `resolver.RegisterResolver(ctx, "{SCHEME}", resolver.NewDocstoreResolver)`, after importing their driver.

### parquet

```
parquet:///{PATH}
parquet://?uri={PATH_OR_URL}
```

Reads a Parquet file with `id` and `repo` columns. Use the `uri` form for relative paths and for HTTP(S) URLs, escaping a URL which has its own query string.

Remote files are read with HTTP range requests if the server supports them. Otherwise the whole file is downloaded in to memory.

An ID listed with more than one repository is an error.

### http, https

```
http://{HOST}/{PATH}
https://{HOST}/{PATH}
```

Requests `{URL}/{ID}` and expects the repository name as the response body. A `404 Not Found` response means an unknown ID, and a body which isn't a repository name is an error. A server of records, such as `https://data.whosonfirst.org`, isn't a finding aid: use it with the [`reader`](#reader) resolver instead. [`wof-findingaid-resolverd`](../../cmd/wof-findingaid-resolverd/) is a server for this.

| Parameter | Default | Description |
| --- | --- | --- |
| `timeout` | `30s` | Time limit for a request. `0` disables it. |
| `max-body-bytes` | `1048576` | Largest response accepted. `0` disables the limit. |
| `user-agent` | | The `User-Agent` header to send. |

### reader

```
reader://?reader={READER_URI}&strategy={STRATEGY}
```

Uses no finding aid: it reads the record with a [`go-reader`](https://github.com/whosonfirst/go-reader) and returns its `wof:repo` property. `strategy` says where the record is:

| Strategy | Path |
| --- | --- |
| `fname` (default) | `{ID}.geojson` |
| `uri` | The nested WOF path, for example `101/736/545/101736545.geojson` |

A missing record is returned as a read error, not `ErrNotFound`.

### multi

```
multi://?resolver={URI}&resolver={URI}
```

Tries each resolver in order until one succeeds. It returns `ErrNotFound` only if they all do; otherwise it returns the last other error.

### cache

```
cache://?resolver={URI}&size={N}&ttl={DURATION}
```

Keeps the answers of another resolver in memory, which is useful in front of remote ones.

| Parameter | Default | Description |
| --- | --- | --- |
| `resolver` | | The resolver to cache. Required. |
| `size` | `10000` | Number of answers to keep, discarding the least recently used. |
| `ttl` | `5m` | How long to keep each one. `0` means until discarded. |

Errors, including unknown IDs, aren't cached.

### Nesting URIs

A `resolver` or `reader` value is itself a URI, so URL-escape it:

```go
q := url.Values{}
q.Set("resolver", "https://example.com/findingaid?timeout=5s")
q.Set("ttl", "1h")

resolver_uri := "cache://?" + q.Encode()
```

## Command line

`wof findingaid resolve` looks up one or more IDs. See its [documentation](../../wof/findingaid/README.md#wof-findingaid-resolve).

```
$> make cli-wof
$> ./bin/wof findingaid resolve -resolver-uri 'sqlite://?dsn=fa.db' -id 101736545
```
