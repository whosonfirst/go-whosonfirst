package index

import (
	"context"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	"github.com/whosonfirst/go-whosonfirst/v5/properties"
)

// CatalogPropertiesOptions is a struct containing configuration data for the `CatalogProperties` method.
type CatalogPropertiesOptions struct {
	// Lookup is a `sync.Map` instance in which the fully-qualified name ("prefix:name") of each property found is stored as a key. It must not be nil.
	Lookup *sync.Map
}

// CatalogProperties crawls one or more directories containing Who's On First style property definition
// (".json") files and catalogs each property in opts.Lookup. Files that can't be parsed are logged and skipped.
func CatalogProperties(ctx context.Context, opts *CatalogPropertiesOptions, paths ...string) error {

	for _, root := range paths {

		dir_fs := os.DirFS(root)

		err := fs.WalkDir(dir_fs, ".", func(path string, info fs.DirEntry, err error) error {

			if err != nil {
				return err
			}

			if info.IsDir() {
				return nil
			}

			if filepath.Ext(path) != ".json" {
				return nil
			}

			prop, err := properties.NewPropertyFromFile(filepath.Join(root, path))

			if err != nil {
				slog.Warn("Failed to parse as properties file", "path", path, "error", err)
				return nil
			}

			opts.Lookup.Store(prop.String(), true)
			return nil
		})

		if err != nil {
			return err
		}
	}

	return nil
}
