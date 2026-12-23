package sql

import (
	"context"
	db_sql "database/sql"
	"fmt"
	"strings"

	"github.com/whosonfirst/go-whosonfirst/v5/database/opensearch/document"
	"github.com/whosonfirst/go-whosonfirst/v5/database/sql/tables"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	wof_spr "github.com/whosonfirst/go-whosonfirst/v5/spr"
	spr "github.com/whosonfirst/go-whosonfirst/v5/spr/sqlite"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// GetRecordForId retrieves properties (or more specifically the "document") for a given ID in a SQLSpelunker database.
// The document is derived from the GeoJSON record for 'id'; 'uri_args' is ignored.
func (s *SQLSpelunker) GetRecordForId(ctx context.Context, id int64, uri_args *uri.URIArgs) ([]byte, error) {

	// TBD - replace this with a dedicated "spelunker" table
	// https://github.com/whosonfirst/go-whosonfirst-sql/blob/spelunker/tables/spelunker.sqlite.schema

	q := fmt.Sprintf("SELECT body FROM %s WHERE id = ?", tables.GEOJSON_TABLE_NAME)
	body, err := s.getById(ctx, q, id)

	if err != nil {
		return nil, fmt.Errorf("Failed to retrieve record, %w", err)
	}

	return document.PrepareSpelunkerV2Document(ctx, body)
}

// GetSPRForId retrieves the `spr.StandardPlacesResult` instance for a given ID in a SQLSpelunker database.
// 'uri_args' is ignored.
func (s *SQLSpelunker) GetSPRForId(ctx context.Context, id int64, uri_args *uri.URIArgs) (wof_spr.StandardPlacesResult, error) {

	cols := s.sprQueryColumnsAll(ctx)

	q := fmt.Sprintf("SELECT %s FROM %s WHERE id = ?", strings.Join(cols, ", "), tables.SPR_TABLE_NAME)

	args := []any{
		id,
	}

	rsp := s.db.QueryRowContext(ctx, q, args...)
	return spr.RetrieveSPRWithRow(ctx, rsp)
}

// GetFeatureForId retrieves the GeoJSON Feature record for a given ID in a SQLSpelunker database. If 'uri_args'
// is not nil and describes an alternate geometry then the record with the matching alt label is returned.
// `spelunker.ErrNotFound` is returned if there is no matching record.
func (s *SQLSpelunker) GetFeatureForId(ctx context.Context, id int64, uri_args *uri.URIArgs) ([]byte, error) {

	q := fmt.Sprintf("SELECT body FROM %s WHERE id = ?", tables.GEOJSON_TABLE_NAME)

	args := []any{
		id,
	}

	if uri_args != nil && uri_args.IsAlternate {

		alt_geom := uri_args.AltGeom
		label, err := alt_geom.String()

		if err != nil {
			return nil, fmt.Errorf("Failed to derive label from alt geom, %w", err)
		}

		q = fmt.Sprintf("%s AND alt_label = ?", q)
		args = append(args, label)
	}

	return s.getById(ctx, q, args...)
}

// getById returns the single column value selected by 'q', or `spelunker.ErrNotFound` if there are no rows.
func (s *SQLSpelunker) getById(ctx context.Context, q string, args ...any) ([]byte, error) {

	var body []byte

	rsp := s.db.QueryRowContext(ctx, q, args...)

	err := rsp.Scan(&body)

	switch {
	case err == db_sql.ErrNoRows:
		return nil, spelunker.ErrNotFound
	case err != nil:
		return nil, fmt.Errorf("Failed to execute get by id query, %w", err)
	default:
		return body, nil
	}
}
