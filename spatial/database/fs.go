package database

import (
	"context"
	"fmt"
	"io/fs"
)

// IndexDatabaseWithFS will walk the files contained in 'index_fs' indexing each in 'db' with
// IndexDatabaseWithReader. It returns the first error encountered walking, opening or indexing a file.
func IndexDatabaseWithFS(ctx context.Context, db SpatialDatabase, index_fs fs.FS) error {

	walk_func := func(path string, d fs.DirEntry, err error) error {

		// 'd' is nil if the root of 'index_fs' can not be read, so this has to be checked first
		if err != nil {
			return fmt.Errorf("Failed to walk %s, %w", path, err)
		}

		if d.IsDir() {
			return nil
		}

		r, err := index_fs.Open(path)

		if err != nil {
			return fmt.Errorf("Failed to open %s for reading, %w", path, err)
		}

		defer r.Close()

		return IndexDatabaseWithReader(ctx, db, r)
	}

	return fs.WalkDir(index_fs, ".", walk_func)
}
