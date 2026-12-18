//go:build sqlite3

package app

import (
	_ "modernc.org/sqlite"
	_ "github.com/whosonfirst/go-whosonfirst/v5/spelunker/sql"
)
