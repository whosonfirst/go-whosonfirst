package database

// Implement the whosonfirst/go-whosonfirst/v5/spatial.SpatialIndex interface.

import (
	"context"
)

// IndexFeature does nothing and returns nil.
func (db *NullSpatialDatabase) IndexFeature(context.Context, []byte) error {
	return nil
}

// RemoveFeature does nothing and returns nil.
func (db *NullSpatialDatabase) RemoveFeature(context.Context, string) error {
	return nil
}

// Disconnect does nothing and returns nil.
func (db *NullSpatialDatabase) Disconnect(context.Context) error {
	return nil
}
