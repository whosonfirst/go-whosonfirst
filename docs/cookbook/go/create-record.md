# Create a stub record in Go

Use [`feature/create.CreateStub`](../../../feature/create/) to build a new, unexported Who's On First GeoJSON Feature without depending on CLI flags or interactive prompting. You can then optionally resolve its parent and hierarchy with a spatial database, export it with [`export`](../../../export/), and write it with [`writer`](../../../writer/).

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	feature_create "github.com/whosonfirst/go-whosonfirst/v5/feature/create"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
	"github.com/whosonfirst/go-writer/v3"
)

func main() {

	ctx := context.Background()

	parent_r, err := reader.NewReader(ctx, "repo:///usr/local/data/whosonfirst-data-admin-ca")

	if err != nil {
		log.Fatalf("Failed to create parent reader, %v", err)
	}

	stub_opts := &feature_create.StubOptions{
		Name:         "Example Place",
		Placetype:    "venue",
		Repo:         "whosonfirst-data-admin-ca",
		ParentID:     101736545,
		ParentReader: parent_r,
		Latitude:     45.5017,
		Longitude:    -73.5673,
		Properties: map[string]any{
			"properties.example:tag": "demo",
		},
	}

	body, err := feature_create.CreateStub(ctx, stub_opts)

	if err != nil {
		log.Fatalf("Failed to create stub record, %v", err)
	}

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		log.Fatalf("Failed to create exporter, %v", err)
	}

	_, exported_body, err := ex.Export(ctx, body)

	if err != nil {
		log.Fatalf("Failed to export record, %v", err)
	}

	wr, err := writer.NewWriter(ctx, "stdout://")

	if err != nil {
		log.Fatalf("Failed to create writer, %v", err)
	}

	_, err = wof_writer.WriteBytes(ctx, wr, exported_body)

	if err != nil {
		log.Fatalf("Failed to write record, %v", err)
	}

	err = wr.Close(ctx)

	if err != nil {
		log.Fatalf("Failed to close writer, %v", err)
	}

	fmt.Println("Done")
}
```

## Resolving parent and hierarchy from a spatial database

`feature/create.StubOptions` intentionally does **not** include spatial resolution options. Keeping `feature/create` free of `spatial/database` and `spatial/hierarchy` dependencies keeps the package lightweight and suitable for a future `wasm/create` package (`js/wasm` / `wasip1`), where spatial databases and parent readers are not available.

When running natively, pass the stub bytes returned by `CreateStub` through a `hierarchy.PointInPolygonHierarchyResolver` before calling `ex.Export`:

```go
package main

import (
	"context"
	"log"

	"github.com/whosonfirst/go-whosonfirst/v5/export"
	feature_create "github.com/whosonfirst/go-whosonfirst/v5/feature/create"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/filter"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy/strategy"
	_ "github.com/whosonfirst/go-whosonfirst/v5/spatial/sqlite"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
	"github.com/whosonfirst/go-writer/v3"
)

func main() {

	ctx := context.Background()

	stub_opts := &feature_create.StubOptions{
		Name:      "Example Venue",
		Placetype: "venue",
		Repo:      "whosonfirst-data-admin-ca",
		Latitude:  45.5017,
		Longitude: -73.5673,
	}

	body, err := feature_create.CreateStub(ctx, stub_opts)

	if err != nil {
		log.Fatalf("Failed to create stub record, %v", err)
	}

	spatial_db, err := database.NewSpatialDatabase(ctx, "sqlite://sqlite?dsn=spatial.db")

	if err != nil {
		log.Fatalf("Failed to create spatial database, %v", err)
	}

	defer spatial_db.Disconnect(ctx)

	resolver_opts := &hierarchy.PointInPolygonHierarchyResolverOptions{
		Database: spatial_db,
	}

	resolver, err := hierarchy.NewPointInPolygonHierarchyResolver(ctx, resolver_opts)

	if err != nil {
		log.Fatalf("Failed to create hierarchy resolver, %v", err)
	}

	strat, err := strategy.NewStrategy(ctx, strategy.DefaultStrategyURI)

	if err != nil {
		log.Fatalf("Failed to create strategy, %v", err)
	}

	inputs := &filter.SPRInputs{}

	_, body, err = resolver.ResolveAndUpdate(ctx, inputs, strat, body)

	if err != nil {
		log.Fatalf("Failed to resolve parent and hierarchy, %v", err)
	}

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		log.Fatalf("Failed to create exporter, %v", err)
	}

	_, exported_body, err := ex.Export(ctx, body)

	if err != nil {
		log.Fatalf("Failed to export record, %v", err)
	}

	wr, err := writer.NewWriter(ctx, "stdout://")

	if err != nil {
		log.Fatalf("Failed to create writer, %v", err)
	}

	_, err = wof_writer.WriteBytes(ctx, wr, exported_body)

	if err != nil {
		log.Fatalf("Failed to write record, %v", err)
	}

	err = wr.Close(ctx)

	if err != nil {
		log.Fatalf("Failed to close writer, %v", err)
	}
}
```

## Notes

* `CreateStub` requires `Name`, `Placetype`, and `Repo`. `ParentID` defaults to `-1` and `SrcGeom` defaults to `"unknown"`.
* Omit `ParentReader` (or leave `ParentID` as `0`/`-1`) if you don't need to inherit `wof:hierarchy` and `wof:country` from an existing record.
* For spatial database URIs and strategies, see [SPATIAL.md](../../SPATIAL.md).
* For command-line usage, see [Create a stub record](../cli/create-record.md).
