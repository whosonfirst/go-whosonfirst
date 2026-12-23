package sql

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
)

// facetLabel returns the `spr` table column name for 'f', or an error if 'f' is nil or unsupported.
func (s *SQLSpelunker) facetLabel(f *spelunker.Facet) (string, error) {

	if f == nil {
		return "", fmt.Errorf("Facet is nil")
	}

	switch f.Property {
	case "placetype", "country", "repo", "is_current", "is_deprecated", "is_ceased", "is_superseded", "is_superseding", "is_alt", "alt_label":
		return f.Property, nil
	case "iscurrent":
		return "is_current", nil
	case "isdeprecated":
		return "is_deprecated", nil
	case "isceased":
		return "is_ceased", nil
	case "issuperseded":
		return "is_superseded", nil
	case "issuperseding":
		return "is_superseding", nil
	case "isalt":
		return "is_alt", nil
	case "altlabel":
		return "alt_label", nil
	default:
		return "", fmt.Errorf("Invalid or unsupported facet property '%s'", f.Property)
	}
}

// facetWithQuery executes 'q', which must select a (value, count) pair per row, and returns the results.
func (s *SQLSpelunker) facetWithQuery(ctx context.Context, q string, args ...any) ([]*spelunker.FacetCount, error) {

	rows, err := s.db.QueryContext(ctx, q, args...)

	if err != nil {
		slog.Error("Failed to query facets", "query", q, "args", args, "error", err)
		return nil, fmt.Errorf("Failed to query facets, %w", err)
	}

	defer rows.Close()

	counts := make([]*spelunker.FacetCount, 0)

	for rows.Next() {

		var facet string
		var count int64

		err := rows.Scan(&facet, &count)

		if err != nil {
			slog.Error("Failed to scan facet columns", "query", q, "args", args, "error", err)
			return nil, fmt.Errorf("Failed to scan facet columns, %w", err)
		}

		f := &spelunker.FacetCount{
			Key:   facet,
			Count: count,
		}

		counts = append(counts, f)
	}

	err = rows.Err()

	if err != nil {
		return nil, fmt.Errorf("Failed to iterate results rows for facets, %w", err)
	}

	err = rows.Close()

	if err != nil {
		return nil, fmt.Errorf("Failed to close results rows for facets, %w", err)
	}

	return counts, nil
}
