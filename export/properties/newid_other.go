//go:build !js && !wasip1

package properties

import (
	"context"

	"github.com/whosonfirst/go-whosonfirst/v5/id"
)

// newWOFId returns a new Who's On First ID from id.NewId.
func newWOFId(ctx context.Context) (int64, error) {
	return id.NewId(ctx)
}
