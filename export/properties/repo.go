package properties

import (
	"context"

	wof_properties "github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
)

// EnsureRepo returns an error if feature has no valid wof:repo property. It does not modify feature.
func EnsureRepo(ctx context.Context, feature []byte) ([]byte, error) {

	_, err := wof_properties.Repo(feature)

	if err != nil {
		return nil, err
	}

	// Validate placetype?

	return feature, nil
}
