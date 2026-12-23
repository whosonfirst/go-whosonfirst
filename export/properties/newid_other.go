//go:build !js

package properties

import (
	"context"

	"github.com/whosonfirst/go-whosonfirst/v5/id"
)

func newWOFId(ctx context.Context) (int64, error) {
	return id.NewId(ctx)
}
