package validate

import (
	"fmt"

	"github.com/whosonfirst/go-whosonfirst/v4/feature/properties"
)

// ValidateIsCurrent returns an error if mz:is_current can not be derived from 'body'.
func ValidateIsCurrent(body []byte) error {

	_, err := properties.IsCurrent(body)

	if err != nil {
		return fmt.Errorf("Failed to derive mz:is_current from body, %w", err)
	}

	return nil
}
