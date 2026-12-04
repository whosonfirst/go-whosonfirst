package validate

import (
	"fmt"

	"github.com/whosonfirst/go-whosonfirst/v5/feature"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
)

// ValidateId returns an error if wof:id exists but can not be read as an integer. A missing wof:id is not an error.
func ValidateId(body []byte) error {

	_, err := properties.Id(body)

	if err != nil && !feature.IsPropertyNotFoundError(err) {
		return fmt.Errorf("Failed to derive wof:id from body, %w", err)
	}

	return nil
}
