# go-whosonfirst-fetch

Tools for fetching Who's On First records and their ancestors.

## Documentation

[![Go Reference](https://pkg.go.dev/badge/github.com/whosonfirst/go-whosonfirst-fetch.svg)](https://pkg.go.dev/github.com/whosonfirst/go-whosonfirst-fetch)

## Example

```
import (
	"context"

	_ "github.com/whosonfirst/go-reader-whosonfirst-data"
	
	"github.com/whosonfirst/go-reader"
	"github.com/whosonfirst/go-writer"
	"github.com/whosonfirst/go-whosonfirst-fetch/v2"
)

func main() {

	ctx := context.Background()

	r, _ := reader.NewReader(ctx, "whosonfirst-data://")
	wr, _ := writer.NewWriter(ctx, "stdout://)

	fetcher_opts, _ := fetch.DefaultOptions()
	
	fetcher, _ := fetch.NewFetcher(ctx, r, wr, fetcher_opts)

	ids := []int{
		1360695651,
	}

	belongs_to := []string{
		"all",
	}
	
	fetcher.FetchIDs(ctx, ids, belongs_to...)
}
```

_Error handling omitted for the sake of brevity._

The example above would result in the following Who's On First documents being retrieved:

* [136/069/565/1/1360695651.geojson](https://spelunker.whosonfirst.org/id/1360695651)
* [137/769/436/9/1377694369.geojson](https://spelunker.whosonfirst.org/id/1377694369)
* [102/063/913/102063913.geojson](https://spelunker.whosonfirst.org/id/102063913)
* [102/191/581/102191581.geojson](https://spelunker.whosonfirst.org/id/102191581)
* [101/756/499/101756499.geojson](https://spelunker.whosonfirst.org/id/101756499)
* [856/331/11/85633111.geojson](https://spelunker.whosonfirst.org/id/85633111)
* [856/825/53/85682553.geojson](https://spelunker.whosonfirst.org/id/85682553)

## Tools

To build the `wof` tool run the `cli-wof` Makefile target. For example:

```
$> make cli-wof
```

### wof fetch

Fetch one or more Who's on First records and, optionally, their ancestors. See [wof/fetch/README.md](../wof/fetch/README.md) for all the flags. For example:

```
$> ./bin/wof fetch -belongs-to all -writer-uri stdout:// 1360695651 | grep 'wof:name'
    "wof:name":"Berlin Brandenburg Willy Brandt Airport",
    "wof:name":"Germany",
    "wof:name":"Sch\u00f6nefeld",
    "wof:name":"Europe",
    "wof:name":"Sch\u00f6nefeld",
    "wof:name":"Dahme-Spreewald",
    "wof:name":"Brandenburg",
```

Under the hood this tool uses a number of other packages for handling specific tasks:

* It uses the `go-reader` package to read Who's On First records that are fetched.
* It uses the `go-writer` package to write those records.

### Readers

Readers exported by the following packages are available to the `fetch` tool, by default:

* https://github.com/whosonfirst/go-reader
* https://github.com/whosonfirst/go-reader-whosonfirst-data
* https://github.com/whosonfirst/go-reader-http

### Writers

Writers exported by the following packages are available to the `fetch` tool:

* https://github.com/whosonfirst/go-writer

### Alternate readers and writers

As mentioned above the tool supports a limited set of default "readers" and "writers". If you need to add additional readers or writers you'll need to clone the code in [cmd/wof/main.go](../cmd/wof/main.go) and add the relevant `import` statements.

The "guts" of the `fetch` tool live in [wof/fetch/command.go](../wof/fetch/command.go) which allows `cmd/wof/main.go` to be very small in order to make add custom imports easy (or at least fast). 

For example, this is what the code for a custom `wof` tool whose `fetch` command could also read from GitHub and write to a GeoParquet database would look like:

```
package main

import (
	"context"
	"log"

	_ "github.com/whosonfirst/go-reader-http"
	_ "github.com/whosonfirst/go-reader-github"
	_ "github.com/whosonfirst/go-reader-whosonfirst-data"
	_ "github.com/whosonfirst/go-writer-geoparquet/v3"
	
	"github.com/whosonfirst/go-whosonfirst/v5/app/wof"
)

func main() {

	ctx := context.Background()
	err := wof.Run(ctx)

	if err != nil {
		log.Fatal(err)
	}
}
```

## See also

* https://github.com/whosonfirst/go-reader
* https://github.com/whosonfirst/go-reader-whosonfirst-data
* https://github.com/whosonfirst/go-reader-http
* https://github.com/whosonfirst/go-writer
* https://github.com/whosonfirst/go-whosonfirst-findingaid