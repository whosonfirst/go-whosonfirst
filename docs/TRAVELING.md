# Traveling

_Note: This document was originally written by machines. It has been reviewed and approved by humans._

The [travel](../travel) and [travel/traveler](../travel/traveler) packages follow relationships between Who's On First records.

There are two ways to think about moving through Who's On First data:

* **Going outward from a single record** (`travel.Traveler`): start with one record (or ID) and follow the IDs stored *inside* it—its parent, its hierarchy ancestors, the records it supersedes, and the records that supersede it.
* **Finding records that point to a target ID** (`travel/traveler.BelongsToTraveler`): parent records do not list their children, so to find descendants you walk through one or more data sources with an [iterator](ITERATING.md) and check which records reference the target ID.

## Contents

* [Going outward with `travel.Traveler`](#going-outward-with-traveltraveler)
* [Finding descendants with `BelongsToTraveler`](#finding-descendants-with-belongstotraveler)
* [Command-line tool](#command-line-tool)

## Going outward with `travel.Traveler`

A Who's On First record contains several properties that store the IDs of related records:

| Property | Option on `TravelOptions` | Meaning |
| --- | --- | --- |
| `wof:parent_id` | `ParentID` | The record's immediate parent. Negative values (`-1`, `-2`, etc.) are special placeholders and are skipped. |
| `wof:hierarchy` | `Hierarchy` | One or more maps of ancestor placetype keys to IDs. The record's own ID is skipped. |
| `wof:supersedes` | `Supersedes` | Older records that this record replaces. |
| `wof:superseded_by` | `SupersededBy` | Newer records that replace this record. |

When you call `TravelID` or `TravelFeature`:

1. The traveler invokes your `Callback` function with the record's raw GeoJSON bytes and a step number.
2. If `Singleton` is `true` (the default), each record ID is visited at most once. If your callback returns an error, that visit is rolled back so the record can be retried later.
3. For each enabled relationship, the traveler loads the related record using `Options.Reader` and calls `TravelFeature` on it concurrently.
4. Any errors returned while following relationships are joined with `errors.Join` and returned to the caller.
5. If `ctx` is canceled, `TravelFeature` and `TravelID` return `ctx.Err()`.

Because callbacks can run concurrently, use `tr.GetStep()` rather than reading `tr.Step` directly while a traversal is in progress.

### Example: walking a record's parent chain

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/travel"
)

func main() {

	ctx := context.Background()

	r, err := reader.NewReader(ctx, "repo:///usr/local/data/whosonfirst-data-admin-us")

	if err != nil {
		log.Fatalf("Failed to create reader, %v", err)
	}

	opts, err := travel.DefaultTravelOptions()

	if err != nil {
		log.Fatalf("Failed to create travel options, %v", err)
	}

	opts.Reader = r
	opts.ParentID = true

	opts.Callback = func(ctx context.Context, body []byte, step int64) error {

		id, err := properties.Id(body)

		if err != nil {
			return err
		}

		name, err := properties.Name(body)

		if err != nil {
			return err
		}

		fmt.Printf("[%d] %d %s\n", step, id, name)
		return nil
	}

	tr, err := travel.NewTraveler(opts)

	if err != nil {
		log.Fatalf("Failed to create traveler, %v", err)
	}

	err = tr.TravelID(ctx, 102087579)

	if err != nil {
		log.Fatalf("Failed to travel record, %v", err)
	}
}
```

## Finding descendants with `BelongsToTraveler`

Because a parent record does not store a list of its children, `travel.Traveler` cannot walk downward. `travel/traveler.BelongsToTraveler` solves the reverse problem:

1. It opens an [iterator](ITERATING.md) using `IteratorURI` and walks every record in the source URIs you pass to `Travel`.
2. Alternate geometry records are skipped. When `uri.IsAltFile` cannot parse a non-filename path (for example from `geojsonl://` or `sql://`), it falls back to checking `properties.src:alt_label`.
3. By default it checks `properties.wof:belongsto` against the IDs in `BelongsTo`. You can also opt in to checking `wof:parent_id` and `wof:hierarchy`:

| Field | Default | Purpose |
| --- | --- | --- |
| `Callback` | default printer | Called with `(ctx, body, matched_id)`. |
| `PathCallback` | `nil` | If set, called instead of `Callback` with `(ctx, path, body, matched_id)`. |
| `IteratorURI` | `"repo://"` | Configures which iterator reads the source URIs. |
| `BelongsTo` | empty | The list of target Who's On First IDs to match. |
| `Once` | `false` | If `true`, invoke the callback at most once per record even if multiple IDs in `BelongsTo` match. |
| `MatchParentID` | `false` | If `true`, also match each record's `properties.wof:parent_id` (skipping negative IDs). |
| `MatchHierarchy` | `false` | If `true`, also match IDs in `properties.wof:hierarchy`. |

The iterator is closed automatically when `Travel` returns, and each record body is read and closed with `rec.ReadAllAndClose()`.

### Example: finding records belonging to California

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/travel/traveler"
)

func main() {

	ctx := context.Background()

	california := int64(85688637)

	t := traveler.BelongsToTraveler{
		IteratorURI:    "repo://",
		BelongsTo:      []int64{california},
		Once:           true,
		MatchParentID:  true,
		MatchHierarchy: false,
		PathCallback: func(ctx context.Context, path string, body []byte, matched_id int64) error {

			id, err := properties.Id(body)

			if err != nil {
				return err
			}

			name, err := properties.Name(body)

			if err != nil {
				return err
			}

			fmt.Printf("%s: %s (%d) matches %d\n", path, name, id, matched_id)
			return nil
		},
	}

	err := t.Travel(ctx, "/usr/local/data/whosonfirst-data-admin-us")

	if err != nil {
		log.Fatalf("Failed to travel belongs-to records, %v", err)
	}
}
```

### Walking multiple levels (wave / BFS)

Iterators do not guarantee the order records are returned, so a grandchild might be seen before its parent. When you need to propagate changes from top to bottom (for example in a `wof propagate` command), run `BelongsToTraveler` in waves:

1. Start with a slice of updated IDs (`frontier`) and a `visited` map to avoid cycles.
2. Run `BelongsToTraveler` with `BelongsTo: frontier` and `Once: true`.
3. In the callback, skip any ID already in `visited`, update the record, mark it visited, and append its ID to `next_frontier`.
4. Replace `frontier` with `next_frontier` and repeat until `frontier` is empty.

## Command-line tool

The [`wof travel`](../wof/travel/README.md) subcommand wraps both travelers:

* `wof travel id` uses `travel.Traveler` to follow parent, hierarchy, and supersession links from one or more IDs.
* `wof travel belongsto` uses `travel/traveler.BelongsToTraveler` to find records belonging to one or more IDs in a set of sources.
