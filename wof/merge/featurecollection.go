package merge

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"

	"github.com/aaronland/go-json-query"
	"github.com/tidwall/gjson"
	go_reader "github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	wof_reader "github.com/whosonfirst/go-whosonfirst/v5/reader"
	cli_reader "github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	cli_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

// FeatureCollectionOptions configures MergeFeatureCollectionWithOptions.
type FeatureCollectionOptions struct {
	// Reader loads records by Who's On First ID.
	Reader go_reader.Reader
	// Writer receives updated records. The caller is responsible for closing it.
	Writer go_writer.Writer
	// Exporter prepares updated records before they are written.
	Exporter export.Exporter
	// LookupKey, if non-empty, maps values at this gjson path to wof:id using LookupIteratorURI and LookupSources.
	LookupKey string
	// LookupIteratorURI selects the iterator used when building the LookupKey map.
	LookupIteratorURI string
	// LookupSources are the sources iterated when building the LookupKey map.
	LookupSources []string
	// IncludeQuerySet, if non-nil, filters records when building the LookupKey map.
	IncludeQuerySet *query.QuerySet
	// CopyPaths are the gjson paths copied from each source feature onto the matching WOF record.
	CopyPaths []string
	// Paths are the local GeoJSON FeatureCollection file paths to read.
	Paths []string
}

func runFeatureCollection(ctx context.Context, args []string) error {

	fs := newFeatureCollectionFlagSet()

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	if fc_reader_uri == "" {
		return fmt.Errorf("-reader-uri is required")
	}

	if fc_writer_uri == "" {
		fc_writer_uri = fc_reader_uri
	}

	ex, err := export.NewExporter(ctx, fc_exporter_uri)

	if err != nil {
		return fmt.Errorf("Failed to create exporter for '%s', %w", fc_exporter_uri, err)
	}

	r, err := cli_reader.NewExpandedReader(ctx, fc_reader_uri)

	if err != nil {
		return fmt.Errorf("Failed to create reader for '%s', %w", fc_reader_uri, err)
	}

	writers := cli_writer.NewWriterSet(fc_access_token_uri, fc_pr_owner, fc_gh_fork)
	wr, err := writers.Writer(ctx, fc_writer_uri)

	if err != nil {
		return fmt.Errorf("Failed to create writer for '%s', %w", fc_writer_uri, err)
	}

	opts := &FeatureCollectionOptions{
		Reader:            r,
		Writer:            wr,
		Exporter:          ex,
		LookupKey:         fc_lookup_key,
		LookupIteratorURI: fc_lookup_iterator_uri,
		LookupSources:     fc_lookup_sources,
		CopyPaths:         fc_paths,
		Paths:             fs.Args(),
	}

	if len(fc_includes) > 0 {

		qs := &query.QuerySet{
			Queries: fc_includes,
			Mode:    fc_include_mode,
		}

		opts.IncludeQuerySet = qs
	}

	err = MergeFeatureCollectionWithOptions(ctx, opts)

	if err != nil {
		return err
	}

	return writers.Close(ctx)
}

// MergeFeatureCollectionWithOptions reads each GeoJSON FeatureCollection in opts.Paths and copies opts.CopyPaths
// onto the matching WOF records.
func MergeFeatureCollectionWithOptions(ctx context.Context, opts *FeatureCollectionOptions) error {

	lookup_map := make(map[string]int64)

	if opts.LookupKey != "" {

		mu := new(sync.Mutex)

		iter, err := iterate.NewIterator(ctx, opts.LookupIteratorURI)

		if err != nil {
			return fmt.Errorf("Failed to create lookup iterator for '%s', %w", opts.LookupIteratorURI, err)
		}

		defer iter.Close()

		for rec, iter_err := range iter.Iterate(ctx, opts.LookupSources...) {

			if iter_err != nil {
				return fmt.Errorf("Lookup iterator returned an error, %w", iter_err)
			}

			body, read_err := rec.ReadAllAndClose()

			if read_err != nil {
				return fmt.Errorf("Failed to read lookup record '%s', %w", rec.Path, read_err)
			}

			if opts.IncludeQuerySet != nil {

				matches, match_err := query.Matches(ctx, opts.IncludeQuerySet, body)

				if match_err != nil {
					return fmt.Errorf("Failed to evaluate include query for '%s', %w", rec.Path, match_err)
				}

				if !matches {
					continue
				}
			}

			id_rsp := gjson.GetBytes(body, properties.PATH_WOF_ID)

			if !id_rsp.Exists() {
				return fmt.Errorf("Missing wof:id property for lookup record '%s'", rec.Path)
			}

			key_rsp := gjson.GetBytes(body, opts.LookupKey)

			if !key_rsp.Exists() {
				continue
			}

			wof_id := id_rsp.Int()
			key := key_rsp.String()

			mu.Lock()
			existing_id, exists := lookup_map[key]

			if exists {
				mu.Unlock()
				return fmt.Errorf("Lookup key '%s' already mapped to %d (trying to assign %d)", key, existing_id, wof_id)
			}

			lookup_map[key] = wof_id
			mu.Unlock()
		}
	}

	for _, fc_path := range opts.Paths {

		fc_body, err := os.ReadFile(fc_path)

		if err != nil {
			return fmt.Errorf("Failed to read '%s', %w", fc_path, err)
		}

		features_rsp := gjson.GetBytes(fc_body, "features")

		for idx, feat := range features_rsp.Array() {

			var wof_id int64

			if opts.LookupKey != "" {

				key_rsp := feat.Get(opts.LookupKey)

				if !key_rsp.Exists() {
					return fmt.Errorf("Feature %d in '%s' missing '%s'", idx, fc_path, opts.LookupKey)
				}

				key := key_rsp.String()
				id, exists := lookup_map[key]

				if !exists {
					return fmt.Errorf("No WOF record found for lookup key '%s'", key)
				}

				wof_id = id

			} else {

				id_rsp := feat.Get(properties.PATH_WOF_ID)

				if !id_rsp.Exists() {
					return fmt.Errorf("Feature %d in '%s' missing properties.wof:id", idx, fc_path)
				}

				wof_id = id_rsp.Int()
			}

			body, err := wof_reader.LoadBytes(ctx, opts.Reader, wof_id)

			if err != nil {
				slog.Warn("Failed to load record, skipping", "id", wof_id, "error", err)
				continue
			}

			updates := make(map[string]any)

			for _, copy_path := range opts.CopyPaths {

				val_rsp := feat.Get(copy_path)

				if !val_rsp.Exists() {
					slog.Warn("Missing path in source feature, skipping", "path", copy_path, "id", wof_id)
					continue
				}

				updates[copy_path] = val_rsp.Value()
			}

			has_changed, new_body, err := export.AssignPropertiesIfChanged(ctx, body, updates)

			if err != nil {
				return fmt.Errorf("Failed to assign properties for %d, %w", wof_id, err)
			}

			if !has_changed {
				continue
			}

			_, exported_body, err := export.ExportEdited(ctx, opts.Exporter, body, new_body)

			if err != nil {
				return fmt.Errorf("Failed to export updated record %d, %w", wof_id, err)
			}

			err = cli_writer.SetOriginal(ctx, opts.Writer, body)

			if err != nil {
				return fmt.Errorf("Failed to prepare writer for %d, %w", wof_id, err)
			}

			_, err = wof_writer.WriteBytes(ctx, opts.Writer, exported_body)

			if err != nil {
				return fmt.Errorf("Failed to write updated record %d, %w", wof_id, err)
			}
		}
	}

	return nil
}
