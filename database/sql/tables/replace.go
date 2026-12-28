package tables

import (
	database_sql "github.com/sfomuseum/go-database/sql"
)

// replaceVerb returns the statement, for drivers other than Postgres, which inserts a row or replaces the
// existing row with the same unique key. MySQL does not understand SQLite's "INSERT OR REPLACE".
func replaceVerb(db_driver string) string {

	if db_driver == database_sql.MYSQL_DRIVER {
		return "REPLACE"
	}

	return "INSERT OR REPLACE"
}
