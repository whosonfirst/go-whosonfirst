package sql

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"

	"github.com/aaronland/go-pagination"
	"github.com/aaronland/go-pagination/countable"
	"github.com/whosonfirst/go-whosonfirst/v5/database/sql/tables"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	wof_spr "github.com/whosonfirst/go-whosonfirst/v5/spr"
	spr "github.com/whosonfirst/go-whosonfirst/v5/spr/sqlite"
	"golang.org/x/sync/errgroup"
)

// queryCount returns COUNT('col') for the query 'q'. It reuses everything after the first " FROM " keyword
// in 'q', with any trailing " LIMIT " or " ORDER " clauses removed.
func (s *SQLSpelunker) queryCount(ctx context.Context, col string, q string, args ...any) (int64, error) {

	// Conditions may contain subqueries, with their own " FROM " keyword
	parts := strings.SplitN(q, " FROM ", 2)
	parts = strings.Split(parts[1], " LIMIT ")
	parts = strings.Split(parts[0], " ORDER ")

	conditions := parts[0]

	count_query := fmt.Sprintf("SELECT COUNT(%s) FROM %s", col, conditions)

	row := s.queryRow(ctx, count_query, args...)

	var count int64
	err := row.Scan(&count)

	if err != nil {
		slog.Error("Failed to execute count query", "query", count_query, "error", err)
		return 0, fmt.Errorf("Failed to execute count query, %w", err)
	}

	return count, nil
}

// deriveLimitOffset returns the SQL LIMIT and OFFSET values for the page described by 'pg_opts'.
func (s *SQLSpelunker) deriveLimitOffset(pg_opts pagination.Options) (int, int) {

	page_num := countable.PageFromOptions(pg_opts)
	page := int(math.Max(1.0, float64(page_num)))

	per_page := int(math.Max(1.0, float64(pg_opts.PerPage())))
	spill := int(math.Max(1.0, float64(pg_opts.Spill())))

	if spill >= per_page {
		spill = per_page - 1
	}

	offset := 0
	limit := per_page

	offset = (page - 1) * per_page

	return limit, offset
}

// selectSPR returns a SELECT statement for the SPR columns of the `spr` table constrained by 'where'.
func (s *SQLSpelunker) selectSPR(ctx context.Context, where string) string {
	return fmt.Sprintf(`SELECT 
		id, parent_id, name, placetype,
		inception, cessation,
		country, repo,
		latitude, longitude,
		min_latitude, min_longitude,
		max_latitude, max_longitude,
		is_current, is_deprecated, is_ceased,is_superseded, is_superseding,
		supersedes, superseded_by, belongsto,
		is_alt, alt_label,
		lastmodified
	FROM %s WHERE %s`, tables.SPR_TABLE_NAME, where)
}

// querySPR returns the `spr` table records matching 'where', and pagination details. If 'pg_opts'
// is nil then no LIMIT or OFFSET is applied.
func (s *SQLSpelunker) querySPR(ctx context.Context, pg_opts pagination.Options, where string, args ...any) (wof_spr.StandardPlacesResults, pagination.Results, error) {

	if pg_opts != nil {
		limit, offset := s.deriveLimitOffset(pg_opts)
		where = fmt.Sprintf("%s LIMIT %d OFFSET %d", where, limit, offset)
	}

	var pg_results pagination.Results
	var spr_results wof_spr.StandardPlacesResults

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {

		count_q := fmt.Sprintf("SELECT %s.id AS id FROM %s WHERE %s", tables.SPR_TABLE_NAME, tables.SPR_TABLE_NAME, where)
		count, err := s.queryCount(ctx, "id", count_q, args...)

		if err != nil {
			return fmt.Errorf("Failed to derive query count, %w", err)
		}

		var pg_err error

		if pg_opts != nil {
			pg_results, pg_err = countable.NewResultsFromCountWithOptions(pg_opts, count)
		} else {
			pg_results, pg_err = countable.NewResultsFromCount(count)
		}

		if pg_err != nil {
			return fmt.Errorf("Failed to derive pagination results, %w", pg_err)
		}

		return nil
	})

	g.Go(func() error {

		results_q := s.selectSPR(ctx, where)

		rows, err := s.query(ctx, results_q, args...)

		if err != nil {
			slog.Error("Failed to query SPR", "query", results_q, "error", err)
			return fmt.Errorf("Failed to execute query, %w", err)
		}

		defer rows.Close()

		results := make([]wof_spr.StandardPlacesResult, 0)

		for rows.Next() {

			spr_row, err := spr.RetrieveSPRWithRows(ctx, rows)

			if err != nil {
				return fmt.Errorf("Failed to derive SPR from row, %w", err)
			}

			results = append(results, spr_row)
		}

		err = rows.Err()

		if err != nil {
			return fmt.Errorf("Failed to iterate results rows, %w", err)
		}

		err = rows.Close()

		if err != nil {
			return fmt.Errorf("Failed to close results rows for descendants, %w", err)
		}

		spr_results = &spr.SQLiteResults{
			Places: results,
		}

		return nil
	})

	err := g.Wait()

	if err != nil {
		return nil, nil, err
	}

	return spr_results, pg_results, nil
}

// querySearch returns the records whose IDs in the `search` table match 'where'.
func (s *SQLSpelunker) querySearch(ctx context.Context, pg_opts pagination.Options, where string, args ...any) (wof_spr.StandardPlacesResults, pagination.Results, error) {

	q := fmt.Sprintf("SELECT id FROM %s WHERE %s", tables.SEARCH_TABLE_NAME, where)

	return s.querySearchDo(ctx, pg_opts, q, args...)
}

// querySearchWithFilters is like querySearch but joins the `search` table with the `spr` table
// so that 'where' may also constrain `spr` columns.
func (s *SQLSpelunker) querySearchWithFilters(ctx context.Context, pg_opts pagination.Options, where string, args ...any) (wof_spr.StandardPlacesResults, pagination.Results, error) {

	// SELECT search.id AS id FROM search JOIN spr ON search.id = CAST(spr.id AS INTEGER) WHERE search.names_all MATCH 'montreal' LIMIT 10 OFFSET 0;

	q := fmt.Sprintf("SELECT %s.id AS id FROM %s JOIN %s ON %s WHERE %s",
		tables.SEARCH_TABLE_NAME,
		tables.SEARCH_TABLE_NAME,
		tables.SPR_TABLE_NAME,
		s.searchJoin(),
		where,
	)

	return s.querySearchDo(ctx, pg_opts, q, args...)
}

// querySearchDo executes 'q', a query selecting record IDs, and returns the SPR records for those
// IDs along with pagination details.
func (s *SQLSpelunker) querySearchDo(ctx context.Context, pg_opts pagination.Options, q string, args ...any) (wof_spr.StandardPlacesResults, pagination.Results, error) {

	slog.Debug("Do search", "q", q)

	// https://www.sqlite.org/fts5.html

	if pg_opts != nil {
		limit, offset := s.deriveLimitOffset(pg_opts)
		q = fmt.Sprintf("%s LIMIT %d OFFSET %d", q, limit, offset)
	}

	var pg_results pagination.Results
	str_ids := make([]string, 0)

	g, g_ctx := errgroup.WithContext(ctx)

	g.Go(func() error {

		count, err := s.queryCount(g_ctx, fmt.Sprintf("%s.id", tables.SEARCH_TABLE_NAME), q, args...)

		if err != nil {
			return fmt.Errorf("Failed to derive query count, %w", err)
		}

		slog.Debug("Pagination", "query", q, "count", count)

		pg_results, err = countable.NewResultsFromCountWithOptions(pg_opts, count)

		if err != nil {
			return fmt.Errorf("Failed to derive pagination results, %w", err)
		}

		return nil
	})

	g.Go(func() error {

		slog.Debug("Do search", "q", q, "args", args)

		rows, err := s.query(g_ctx, q, args...)

		if err != nil {
			slog.Error("Failed to execute search query", "query", q, "error", err)
			return fmt.Errorf("Failed to execute search query, %w", err)
		}

		defer rows.Close()

		for rows.Next() {

			var id int64
			err := rows.Scan(&id)

			if err != nil {
				return fmt.Errorf("Failed to scan ID, %w", err)
			}

			str_ids = append(str_ids, strconv.FormatInt(id, 10))
		}

		err = rows.Err()

		if err != nil {
			return fmt.Errorf("Failed to iterate search results rows, %w", err)
		}

		err = rows.Close()

		if err != nil {
			return fmt.Errorf("Failed to close results rows for descendants, %w", err)
		}

		return nil
	})

	err := g.Wait()

	if err != nil {
		return nil, nil, err
	}

	// "IN ()" is a syntax error in MySQL and PostgreSQL
	if len(str_ids) == 0 {

		spr_results := &spr.SQLiteResults{
			Places: make([]wof_spr.StandardPlacesResult, 0),
		}

		return spr_results, pg_results, nil
	}

	spr_where := fmt.Sprintf("id IN (%s)", strings.Join(str_ids, ","))

	spr_results, _, err := s.querySPR(ctx, nil, spr_where)

	if err != nil {
		return nil, nil, fmt.Errorf("Failed to retrieve SPR records, %w", err)
	}

	return spr_results, pg_results, nil
}

// assignFilters appends the conditions and arguments for 'filters' to 'where' and 'args'. Only
// country, placetype, is current, is deprecated and tag filters are supported; any other filter is an error.
// The statement the conditions are used in must select from the `spr` table if there is a tag filter.
func (s *SQLSpelunker) assignFilters(where []string, args []any, filters []spelunker.Filter) ([]string, []any, error) {

	for _, f := range filters {

		switch f.Scheme() {
		case spelunker.COUNTRY_FILTER_SCHEME:
			where = append(where, fmt.Sprintf("%s.country = ?", tables.SPR_TABLE_NAME))
			args = append(args, f.Value())
		case spelunker.PLACETYPE_FILTER_SCHEME:
			where = append(where, fmt.Sprintf("%s.placetype = ?", tables.SPR_TABLE_NAME))
			args = append(args, f.Value())
		case spelunker.IS_CURRENT_FILTER_SCHEME:
			where = append(where, fmt.Sprintf("%s.is_current = ?", tables.SPR_TABLE_NAME))
			args = append(args, f.Value())
		case spelunker.IS_DEPRECATED_FILTER_SCHEME:
			v, ok := f.Value().(int)
			if !ok {
				return nil, nil, fmt.Errorf("Invalid value type for %s filter", f.Scheme())
			}
			switch v {
			case 0:
				where = append(where, fmt.Sprintf("%s.is_deprecated != 1", tables.SPR_TABLE_NAME))
			case 1:
				where = append(where, fmt.Sprintf("%s.is_deprecated = 1", tables.SPR_TABLE_NAME))
			default:
				where = append(where, fmt.Sprintf("%s.is_deprecated = -1", tables.SPR_TABLE_NAME))
			}
		case spelunker.TAG_FILTER_SCHEME:
			condition, err := s.tagCondition()
			if err != nil {
				return nil, nil, err
			}
			where = append(where, condition)
			args = append(args, f.Value())
		default:
			return nil, nil, fmt.Errorf("Invalid or unsupported filter scheme, %s", f.Scheme())
		}
	}

	return where, args, nil
}
