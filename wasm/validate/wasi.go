//go:build wasip1

package validate

import (
	wof_validate "github.com/whosonfirst/go-whosonfirst/v5/validate"
	"github.com/whosonfirst/go-whosonfirst/v5/wasm/internal/abi"
)

// validateFeature validates a GeoJSON feature using validate.DefaultValidateOptions. The input is the feature and, if it
// is valid, the output is empty.
//
//go:wasmexport wof_validate
func validateFeature(ptr uint32, length uint32) uint64 {

	return abi.Call(func() ([]byte, error) {

		feature, err := abi.Input(ptr, length)

		if err != nil {
			return nil, err
		}

		opts := wof_validate.DefaultValidateOptions()
		err = wof_validate.ValidateWithOptions(feature, opts)

		if err != nil {
			return nil, err
		}

		return nil, nil
	})
}
