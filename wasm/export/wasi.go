//go:build wasip1

package export

import (
	"context"

	"github.com/whosonfirst/go-whosonfirst/v5/wasm/internal/abi"
)

// prepareFeature is the WASI form of PrepareWithoutTimestamps. The input is a GeoJSON feature and the output is the
// prepared feature.
//
//go:wasmexport wof_prepare_feature
func prepareFeature(ptr uint32, length uint32) uint64 {

	return abi.Call(func() ([]byte, error) {

		feature, err := abi.Input(ptr, length)

		if err != nil {
			return nil, err
		}

		ctx := context.Background()
		return PrepareWithoutTimestamps(ctx, feature)
	})
}
