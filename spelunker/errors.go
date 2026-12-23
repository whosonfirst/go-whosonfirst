package spelunker

import (
	"errors"
)

// ErrNotImplemented is the error signaling that a method or feature is not implemented.
var ErrNotImplemented = errors.New("Not implemented")

// ErrNotFound is the error signaling that a record has not been indexed or is not present.
var ErrNotFound = errors.New("Not found")
