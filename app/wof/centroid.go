//go:build !no_centroid

package wof

// Experimental: Moving specific imports in to build tags so people can build trimmed-down
// binaries if they want to

import (
	_ "github.com/whosonfirst/go-whosonfirst/v5/wof/centroid"
)
