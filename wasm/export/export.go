package export

import (
	"context"

	wof_export "github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
)

// PrepareWithoutTimestamps prepares 'feature' for storage, as an alternate geometry or regular feature as appropriate,
// without updating its timestamps. WASM builds can not mint new identifiers so 'feature' must have a wof:id property.
func PrepareWithoutTimestamps(ctx context.Context, feature []byte) ([]byte, error) {

	if alt.IsAlt(feature) {
		return wof_export.PrepareAltFeatureWithoutTimestamps(ctx, feature)
	}

	return wof_export.PrepareFeatureWithoutTimestamps(ctx, feature)
}
