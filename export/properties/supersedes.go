package properties

import (
	"context"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	wof_properties "github.com/whosonfirst/go-whosonfirst/v4/feature/properties"
)

// EnsureSupersedes sets the wof:supersedes property of feature to an empty list if it is not already present.
func EnsureSupersedes(ctx context.Context, feature []byte) ([]byte, error) {

	supersedes := make([]int64, 0)

	rsp := gjson.GetBytes(feature, wof_properties.PATH_WOF_SUPERSEDES)

	if rsp.Exists() {
		return feature, nil
	}

	feature, err := sjson.SetBytes(feature, wof_properties.PATH_WOF_SUPERSEDES, supersedes)

	if err != nil {
		return nil, SetPropertyFailed(wof_properties.PATH_WOF_SUPERSEDES, err)
	}

	return feature, nil
}

// EnsureSupersededBy sets the wof:superseded_by property of feature to an empty list if it is not already present.
func EnsureSupersededBy(ctx context.Context, feature []byte) ([]byte, error) {

	superseded_by := make([]int64, 0)

	rsp := gjson.GetBytes(feature, wof_properties.PATH_WOF_SUPERSEDED_BY)

	if rsp.Exists() {
		return feature, nil
	}

	feature, err := sjson.SetBytes(feature, wof_properties.PATH_WOF_SUPERSEDED_BY, superseded_by)

	if err != nil {
		return nil, SetPropertyFailed(wof_properties.PATH_WOF_SUPERSEDED_BY, err)
	}

	return feature, nil
}
