//go:build mysql

package app

import (
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/whosonfirst/go-whosonfirst/v5/spelunker/sql"
)
