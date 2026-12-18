//go:build postgres

package app

import (
	_ "github.com/lib/pq"
	_ "github.com/whosonfirst/go-whosonfirst/v5/spelunker/sql"
)
