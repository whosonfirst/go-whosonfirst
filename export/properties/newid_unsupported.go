//go:build js || wasip1

package properties

import (
	"context"
	"errors"
)

// newWOFId always returns an error: the ID provider depends on packages which can not be compiled for WASM (JavaScript
// or WASI) targets.
func newWOFId(ctx context.Context) (int64, error) {
	return 0, errors.New("Minting new wof:id values is not supported on this platform, record must already have a wof:id property")
}
