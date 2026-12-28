package sql

import (
	"context"
	"fmt"
	"strings"

	"github.com/aaronland/go-pagination"
	"github.com/whosonfirst/go-whosonfirst/v5/database/sql/tables"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	wof_spr "github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// VisitingNullIsland retrieves the list of records that are "visiting Null Island" (have a latitude, longitude value of "0.0, 0.0") in a SQLSpelunker database.
func (s *SQLSpelunker) VisitingNullIsland(ctx context.Context, pg_opts pagination.Options, filters []spelunker.Filter) (wof_spr.StandardPlacesResults, pagination.Results, error) {

	where, args, err := s.visitingNullIslandQueryWhere(filters)

	if err != nil {
		return nil, nil, err
	}

	str_where := strings.Join(where, " AND ")
	return s.querySPR(ctx, pg_opts, str_where, args...)
}

// VisitingNullIslandFaceted retrieves faceted properties for records that are "visiting Null Island" (have a latitude, longitude value of "0.0, 0.0") in a SQLSpelunker database.
func (s *SQLSpelunker) VisitingNullIslandFaceted(ctx context.Context, filters []spelunker.Filter, facets []*spelunker.Facet) ([]*spelunker.Faceting, error) {

	q_where, q_args, err := s.visitingNullIslandQueryWhere(filters)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive query where statement, %w", err)
	}

	results := make([]*spelunker.Faceting, len(facets))

	// START OF do this in go routines

	for idx, f := range facets {

		q, err := s.visitingNullIslandQueryFacetStatement(ctx, f, q_where)

		if err != nil {
			return nil, fmt.Errorf("Failed to derive facet statement, %w", err)
		}

		// slog.Info("FACET", "q", q, "args", q_args)

		counts, err := s.facetWithQuery(ctx, q, q_args...)

		if err != nil {
			return nil, fmt.Errorf("Failed to facet columns, %w", err)
		}

		fc := &spelunker.Faceting{
			Facet:   f,
			Results: counts,
		}

		results[idx] = fc
	}

	// END OF do this in go routines

	return results, nil
}

// visitingNullIslandQueryWhere returns the WHERE conditions and arguments for querying records at "0.0, 0.0" constrained by 'filters'.
func (s *SQLSpelunker) visitingNullIslandQueryWhere(filters []spelunker.Filter) ([]string, []any, error) {

	where := []string{
		"latitude = ?",
		"longitude = ?",
	}

	args := []any{
		0.0,
		0.0,
	}

	where, args, err := s.assignFilters(where, args, filters)

	if err != nil {
		return nil, nil, err
	}

	return where, args, nil
}

// visitingNullIslandQueryFacetStatement returns the statement counting the records matching 'where' grouped by 'facet'.
func (s *SQLSpelunker) visitingNullIslandQueryFacetStatement(ctx context.Context, facet *spelunker.Facet, where []string) (string, error) {

	facet_label, err := s.facetLabel(facet)

	if err != nil {
		return "", err
	}

	cols := []string{
		fmt.Sprintf("%s.%s AS %s", tables.SPR_TABLE_NAME, facet_label, facet_label),
		fmt.Sprintf("COUNT(%s.id) AS count", tables.SPR_TABLE_NAME),
	}

	q := s.visitingNullIslandQueryStatement(ctx, cols, where)
	return fmt.Sprintf("%s GROUP BY %s.%s ORDER BY count DESC", q, tables.SPR_TABLE_NAME, facet_label), nil
}

// visitingNullIslandQueryStatement returns a SELECT statement for 'cols' from the `spr` table constrained by 'where'.
func (s *SQLSpelunker) visitingNullIslandQueryStatement(ctx context.Context, cols []string, where []string) string {

	str_cols := strings.Join(cols, ",")
	str_where := strings.Join(where, " AND ")

	return fmt.Sprintf("SELECT %s FROM %s WHERE %s", str_cols, tables.SPR_TABLE_NAME, str_where)

}
