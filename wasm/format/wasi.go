//go:build wasip1

package format

import (
	wof_format "github.com/whosonfirst/go-whosonfirst/v5/format"
	"github.com/whosonfirst/go-whosonfirst/v5/wasm/internal/abi"
)

// formatFeature formats a Who's On First GeoJSON document. The input is the document and the output is the formatted
// document.
//
//go:wasmexport wof_format
func formatFeature(ptr uint32, length uint32) uint64 {

	return abi.Call(func() ([]byte, error) {

		feature, err := abi.Input(ptr, length)

		if err != nil {
			return nil, err
		}

		return wof_format.FormatBytes(feature)
	})
}
