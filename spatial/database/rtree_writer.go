package database

// Implement the whosonfirst/go-writer/v3.Writer interface.

import (
	"context"
	"fmt"
	"io"
	"log"
)

// Write is not implemented and always returns an error.
func (r *RTreeSpatialDatabase) Write(ctx context.Context, key string, fh io.ReadSeeker) (int64, error) {
	return 0, fmt.Errorf("Not implemented")
}

// WriterURI returns str_uri unchanged.
func (r *RTreeSpatialDatabase) WriterURI(ctx context.Context, str_uri string) string {
	return str_uri
}

// Flush does nothing and returns nil.
func (r *RTreeSpatialDatabase) Flush(ctx context.Context) error {
	return nil
}

// Close does nothing and returns nil.
func (r *RTreeSpatialDatabase) Close(ctx context.Context) error {
	return nil
}

// SetLogger does nothing and returns nil.
func (r *RTreeSpatialDatabase) SetLogger(ctx context.Context, logger *log.Logger) error {
	return nil
}
