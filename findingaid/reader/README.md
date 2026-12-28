# findingaid/reader

Read Who's On First records by ID without knowing which repository holds them. A [finding aid](../README.md) supplies the repository name and the record is then read from that repository.

Importing this package registers the `findingaid://` scheme with [`go-reader`](https://github.com/whosonfirst/go-reader).

## Example

_Error handling omitted for brevity._

```go
package main

import (
	"context"
	"io"
	"os"

	"github.com/whosonfirst/go-reader/v2"
	_ "github.com/whosonfirst/go-whosonfirst/v5/findingaid/reader"
	_ "modernc.org/sqlite"
)

func main() {

	ctx := context.Background()

	r, _ := reader.NewReader(ctx, "findingaid://sqlite?dsn=fa.db")

	fh, _ := r.Read(ctx, "101736545")
	defer fh.Close()

	io.Copy(os.Stdout, fh)
}
```

`Read` and `Exists` accept anything [`uri.ParseURI`](../../uri/) understands, such as an ID, a filename or a path, including those for alternate geometries. `ReaderURI` returns its input unchanged.

## Reader URIs

```
findingaid://{RESOLVER_SCHEME}/{PATH}?{QUERY}&template={TEMPLATE}
findingaid://multi?resolver={RESOLVER_URI}&resolver={RESOLVER_URI}
```

A reader URI describes a [resolver](../resolver/README.md) URI. The resolver's scheme goes where the host would be, and query parameters are passed on to it.

| Reader URI | Resolver |
| --- | --- |
| `findingaid://sqlite?dsn=fa.db` | `sqlite://?dsn=fa.db` |
| `findingaid://parquet/path/to/fa.parquet` | `parquet:///path/to/fa.parquet` |
| `findingaid://parquet?uri=fa.parquet` | `parquet://?uri=fa.parquet` (needed for relative paths) |
| `findingaid://https/example.com/findingaid` | `https://example.com/findingaid` |
| `findingaid://awsdynamodb/findingaid?region={REGION}&partition_key=id&credentials={CREDENTIALS}` | `awsdynamodb://findingaid?...` |
| `findingaid://cache?resolver={URI}&size={N}&ttl={DURATION}` | `cache://?resolver=...` |
| `findingaid://reader?reader={READER_URI}&strategy={fname\|uri}` | `reader://?reader=...` |

As with any URI, parameter values which contain `&`, `?` or `=`, such as another URI, must be URL-escaped.

Importing this package also imports [`resolver`](../resolver/), but not database drivers. A `sqlite` finding aid needs `modernc.org/sqlite`, as in the example above.

### Parameters

These are used by the reader itself:

| Parameter | Description |
| --- | --- |
| `template` | A URI template, with a `{repo}` variable, for the reader of each repository. |
| `reader-cache` | Set to `false` to create a new repository reader for every request. |

The default template is:

```
https://raw.githubusercontent.com/whosonfirst-data/{repo}/master/data/
```

A template may use any `go-reader` scheme your program has imported. For example, to read from local checkouts use `fs:///usr/local/data/{repo}/data`, URL-escaped.

The reader for each repository is created once and reused, along with its rate limit. The `go-reader` HTTP reader allows three requests a second.

### Multiple finding aids

With `multi` the finding aids are tried in order. The next one is only tried if the ID isn't in the current one; any other error is returned immediately. Note that a `reader://` resolver reports a missing record as an error, so put it last.

Each `resolver` value is a URL-escaped resolver URI (not a `findingaid://` URI). To change the template, add `template` to each of them. A `template` parameter on the outer `multi` URI is ignored, while `reader-cache` belongs there.

```go
q := url.Values{}
q.Add("resolver", "sqlite://?dsn=fa.db")
q.Add("resolver", "https://example.com/findingaid")

reader_uri := "findingaid://multi?" + q.Encode()
```

## Command line

`wof findingaid read` writes records to STDOUT using a `findingaid://` reader. See its [documentation](../../wof/findingaid/README.md#wof-findingaid-read). Its `-data-template` flag sets the `template` parameter, so it has no effect with `multi`.

```
$> make cli-wof
$> ./bin/wof findingaid read -reader-uri 'findingaid://sqlite?dsn=fa.db' 101736545
```

## See also

* [`findingaid`](../README.md) for how to build a finding aid.
* [`findingaid/resolver`](../resolver/README.md)
* https://github.com/whosonfirst/go-reader
