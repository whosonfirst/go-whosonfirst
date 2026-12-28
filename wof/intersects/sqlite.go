//go:build !no_spatial_sqlite

package intersects

import (
	_ "github.com/whosonfirst/go-whosonfirst/v5/spatial/sqlite"
)
