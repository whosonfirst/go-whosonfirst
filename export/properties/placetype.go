package properties

import (
	"context"

	wof_properties "github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
)

// EnsurePlacetype returns an error if feature has no wof:placetype property; the value is not validated. It does not modify feature.
func EnsurePlacetype(ctx context.Context, feature []byte) ([]byte, error) {

	_, err := wof_properties.Placetype(feature)

	if err != nil {
		return nil, err
	}

	return feature, nil
}
