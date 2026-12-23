package writer

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/aaronland/go-json-query"
	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
	wof_writer "github.com/whosonfirst/go-writer/v3"
)

// PathCallback returns a callback which, when a record's path is not a Who's On First filename, replaces it
// with the relative path for the record's wof:id (and src:alt_label) before passing it to 'next'. This is the
// case for iterators, like geojsonl://, which read many records from a single file.
func PathCallback(next IterwriterCallback) IterwriterCallback {

	return func(ctx context.Context, rec *iterate.Record, wr wof_writer.Writer) error {

		_, _, err := uri.ParseURI(rec.Path)

		// "#{N}" suffixes are checked separately since "123.geojsonl#0" would parse as record 123
		if err == nil && !strings.Contains(filepath.Base(rec.Path), "#") {
			return next(ctx, rec, wr)
		}

		body, err := io.ReadAll(rec.Body)

		if err != nil {
			return fmt.Errorf("Failed to read body for %s, %w", rec.Path, err)
		}

		_, err = rec.Body.Seek(0, io.SeekStart)

		if err != nil {
			return fmt.Errorf("Failed to rewind body for %s, %w", rec.Path, err)
		}

		id_rsp := gjson.GetBytes(body, properties.PATH_WOF_ID)

		if !id_rsp.Exists() {
			return fmt.Errorf("Missing wof:id property for %s", rec.Path)
		}

		uri_args := uri.NewDefaultURIArgs()
		alt_label := gjson.GetBytes(body, properties.PATH_SRC_ALT_LABEL).String()

		if alt_label != "" {

			uri_args, err = uri.NewAlternateURIArgsFromAltLabel(alt_label)

			if err != nil {
				return fmt.Errorf("Failed to parse alt label for %s, %w", rec.Path, err)
			}
		}

		rel_path, err := uri.Id2RelPath(id_rsp.Int(), uri_args)

		if err != nil {
			return fmt.Errorf("Failed to derive relative (WOF) path for %s, %w", rec.Path, err)
		}

		wof_rec := *rec
		wof_rec.Path = rel_path

		return next(ctx, &wof_rec, wr)
	}
}

// FilterCallback returns a callback which passes a record to 'next' only if it matches 'query_set' (when not
// nil) and, unless 'alt_geoms' is true, is not an alternate geometry.
func FilterCallback(query_set *query.QuerySet, alt_geoms bool, next IterwriterCallback) IterwriterCallback {

	return func(ctx context.Context, rec *iterate.Record, wr wof_writer.Writer) error {

		if !alt_geoms {

			_, uri_args, err := uri.ParseURI(rec.Path)

			if err != nil {
				return fmt.Errorf("Unable to parse %s, %w", rec.Path, err)
			}

			if uri_args.IsAlternate {
				return nil
			}
		}

		if query_set != nil {

			body, err := io.ReadAll(rec.Body)

			if err != nil {
				return fmt.Errorf("Failed to read body for %s, %w", rec.Path, err)
			}

			matches, err := query.Matches(ctx, query_set, body)

			if err != nil {
				return fmt.Errorf("Failed to derive query matches for %s, %w", rec.Path, err)
			}

			if !matches {
				return nil
			}

			_, err = rec.Body.Seek(0, io.SeekStart)

			if err != nil {
				return fmt.Errorf("Failed to rewind body for %s, %w", rec.Path, err)
			}
		}

		return next(ctx, rec, wr)
	}
}
