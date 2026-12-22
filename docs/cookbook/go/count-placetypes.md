# Count records by placetype in Go

Use an iterator when you need custom processing rather than a file of matching records. This function holds only the counts and the current record in memory. It skips alternate geometries but includes historical places.

```go
import (
	"context"
	"fmt"

	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
)

func countPlacetypes(ctx context.Context, repo string) (map[string]int, error) {

	it, err := iterate.NewIterator(ctx, "repo://")

	if err != nil {
		return nil, err
	}

	defer it.Close()

	counts := make(map[string]int)

	for rec, err := range it.Iterate(ctx, repo) {

		if err != nil {
			return nil, err
		}

		body, err := rec.ReadAllAndClose()

		if err != nil {
			return nil, fmt.Errorf("Failed to read %s, %w", rec.Path, err)
		}

		if alt.IsAlt(body) {
			continue
		}

		placetype, err := properties.Placetype(body)

		if err != nil {
			return nil, fmt.Errorf("Failed to determine placetype for %s, %w", rec.Path, err)
		}

		counts[placetype]++
	}

	return counts, nil
}
```

`ReadAllAndClose` closes each record before the next iteration. Deferring every record's close until the end of a large repository walk can exhaust file descriptors.

[Back to the cookbook](../README.md)
