# Edit a property without rewriting unchanged records

Suppose a review confirmed a corrected `wof:name`. This function returns the original bytes when the name already matches. Otherwise it updates the name, timestamps the edit and prepares the record for storage. It doesn't write to disk.

```go
import (
	"context"

	"github.com/whosonfirst/go-whosonfirst/v5/export"
)

func renamePlace(ctx context.Context, body []byte, name string) (bool, []byte, error) {

	updates := map[string]any{
		"properties.wof:name": name,
	}

	changed, edited, err := export.AssignPropertiesIfChanged(ctx, body, updates)

	if err != nil {
		return false, nil, err
	}

	if !changed {
		return false, body, nil
	}

	edited, err = export.PrepareTimestamps(ctx, edited)

	if err != nil {
		return false, nil, err
	}

	_, prepared, err := export.Export(ctx, edited)

	if err != nil {
		return false, nil, err
	}

	return true, prepared, nil
}
```

Keep the change flag from the edit. `Export` only knows whether **it** changed the bytes you passed in, not whether you edited them beforehand. For the same reason, `WriteExportIfChanged` is useful for applying defaults to an existing file but can skip a rename that's already complete.

If you receive two complete versions instead, use `export.HasChanges(ctx, original, edited)`. It ignores formatting and `wof:lastmodified`, but not `wof:created`. A name correction doesn't automatically change multilingual `name:*` values.

[Back to the cookbook](../README.md)
