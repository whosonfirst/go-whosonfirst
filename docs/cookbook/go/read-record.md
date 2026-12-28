# Read a record in Go

This program reads a primary record from standard input and prints its name and repository-relative path. Save it as `main.go` in a separate Go module with `github.com/whosonfirst/go-whosonfirst/v5` installed.

```go
package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

func main() {

	body, err := io.ReadAll(os.Stdin)

	if err != nil {
		log.Fatal(err)
	}

	id, err := properties.Id(body)

	if err != nil {
		log.Fatal(err)
	}

	name, err := properties.Name(body)

	if err != nil {
		log.Fatal(err)
	}

	rel_path, err := uri.Id2RelPath(id)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(name, filepath.Join("data", rel_path))
}
```

From that module, run:

```sh
curl -s https://data.whosonfirst.org/101/736/545/101736545.geojson | go run .
# Montreal data/101/736/545/101736545.geojson
```

## Alternate geometries

In Go, `uri.ParseURI` returns both the ID and the URI arguments. Pass **both** to `uri.Id2RelPath` to preserve the alternate label. When you have the document rather than the filename, use `alt.IsAlt(body)` from `feature/alt`. Don't count alternate files as additional places.

## Related places

| Question | Go helper in `feature/properties` |
| --- | --- |
| Which ancestors occur together in each hierarchy? | `properties.Hierarchies(body)` returns a slice of maps keyed by names such as `locality_id`. |
| Does the record list a particular ancestor anywhere in `wof:belongsto`? | `properties.BelongsTo(body)` returns the flat list of IDs. |
| Which records replace this one? | `properties.SupersededBy(body)` returns successor IDs. There may be more than one. |

[Back to the cookbook](../README.md)
