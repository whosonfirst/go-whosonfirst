package sql

// Tags are not currently indexed in any SQL tables
// https://github.com/whosonfirst/go-whosonfirst-sql/tree/main/tables
// https://github.com/whosonfirst/go-whosonfirst-sqlite-features/tree/main/tables
//
// Filtering by tag searches the `wof:tags` property of the records stored in the `geojson` table instead.

import (
	"context"
	"fmt"

	"github.com/aaronland/go-pagination"
	"github.com/whosonfirst/go-whosonfirst/v5/database/sql/tables"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	wof_spr "github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// tagCondition returns a WHERE condition, with a single parameter for the tag, matching `spr` table records
// whose `geojson` table record has exactly that value in its `wof:tags` property. Records which are not in
// the `geojson` table never match and the query fails if the table does not exist.
//
// Only the `id` and `body` columns are used because the other columns differ between the table schemas.
func (s *SQLSpelunker) tagCondition() (string, error) {

	var from string
	var id_type string
	var match string

	g := tables.GEOJSON_TABLE_NAME

	switch s.engine {
	case "sqlite", "sqlite3":
		from = fmt.Sprintf(`%s, json_each(%s.body, '$.properties."wof:tags"') AS wof_tags`, g, g)
		id_type = "INTEGER"
		match = "wof_tags.value = ?"
	case "mysql":
		from = g
		id_type = "UNSIGNED"
		// body is a LONGBLOB and the JSON functions reject binary strings
		match = fmt.Sprintf(`JSON_CONTAINS(CONVERT(%s.body USING utf8mb4), JSON_QUOTE(?), '$.properties."wof:tags"')`, g)
	case "postgres":
		from = g
		id_type = "BIGINT"
		match = fmt.Sprintf(`(CAST(%s.body AS jsonb) -> 'properties' -> 'wof:tags') @> to_jsonb(CAST(? AS text))`, g)
	default:
		return "", fmt.Errorf("Tag filters are not supported for the '%s' database engine", s.engine)
	}

	// spr.id is a text column
	condition := fmt.Sprintf("EXISTS (SELECT 1 FROM %s WHERE %s.id = CAST(%s.id AS %s) AND %s)",
		from,
		g,
		tables.SPR_TABLE_NAME,
		id_type,
		match,
	)

	return condition, nil
}

// GetTags is not implemented for SQLSpelunker databases and always returns `spelunker.ErrNotImplemented`.
func (s *SQLSpelunker) GetTags(ctx context.Context) (*spelunker.Faceting, error) {
	return nil, spelunker.ErrNotImplemented
}

// HasTag is not implemented for SQLSpelunker databases and always returns `spelunker.ErrNotImplemented`.
func (s *SQLSpelunker) HasTag(ctx context.Context, pg_opts pagination.Options, tag string, filters []spelunker.Filter) (wof_spr.StandardPlacesResults, pagination.Results, error) {
	return nil, nil, spelunker.ErrNotImplemented
}

// HasTagFaceted is not implemented for SQLSpelunker databases and always returns `spelunker.ErrNotImplemented`.
func (s *SQLSpelunker) HasTagFaceted(ctx context.Context, tag string, filters []spelunker.Filter, facets []*spelunker.Facet) ([]*spelunker.Faceting, error) {
	return nil, spelunker.ErrNotImplemented
}
