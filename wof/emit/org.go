//go:build !no_iterator_org

package emit

// Experimental: Moving specific imports in to build tags so people can build trimmed-down
// binaries if they want to

import (
	_ "github.com/whosonfirst/go-whosonfirst/v5/iterate/git/github"
)
