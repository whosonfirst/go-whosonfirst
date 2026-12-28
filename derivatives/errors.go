package derivatives

import (
	"errors"
)

// ErrNotImplemented is returned when a requested operation is not implemented.
var ErrNotImplemented = errors.New("Not implemented")

// ErrNotFound is returned when a requested record can not be found.
var ErrNotFound = errors.New("Not found")
