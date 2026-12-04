package properties

import (
	_ "errors"
	"fmt"
)

// SetPropertyError is the error returned when a property could not be set on a record.
type SetPropertyError struct {
	property string
	error    error
}

// Error returns a message naming the property that could not be set and the underlying error.
func (e *SetPropertyError) Error() string {
	return fmt.Sprintf("Failed to set '%s' property, %v", e.property, e.error)
}

// String returns the same value as Error.
func (e *SetPropertyError) String() string {
	return e.Error()
}

// SetPropertyFailed returns a *SetPropertyError for the property 'prop' wrapping the underlying error 'err'.
func SetPropertyFailed(prop string, err error) error {
	return &SetPropertyError{property: prop, error: err}
}

// RemovePropertyError is the error returned when a property could not be removed from a record.
type RemovePropertyError struct {
	property string
	error    error
}

// Error returns a message naming the property that could not be removed and the underlying error.
func (e *RemovePropertyError) Error() string {
	return fmt.Sprintf("Failed to remove '%s' property, %v", e.property, e.error)
}

// String returns the same value as Error.
func (e *RemovePropertyError) String() string {
	return e.Error()
}

// RemovePropertyFailed returns a *RemovePropertyError for the property 'prop' wrapping the underlying error 'err'.
func RemovePropertyFailed(prop string, err error) error {
	return &RemovePropertyError{property: prop, error: err}
}
