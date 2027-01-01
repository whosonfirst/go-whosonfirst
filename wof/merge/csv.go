package merge

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strconv"

	"github.com/sfomuseum/go-csvdict/v2"
	go_reader "github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	wof_reader "github.com/whosonfirst/go-whosonfirst/v5/reader"
	cli_reader "github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	cli_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

// CSVOptions configures MergeCSVWithOptions.
type CSVOptions struct {
	// Reader loads records by Who's On First ID.
	Reader go_reader.Reader
	// Writer receives updated records. The caller is responsible for closing it.
	Writer go_writer.Writer
	// Exporter prepares updated records before they are written.
	Exporter export.Exporter
	// LookupKey is the CSV column containing the Who's On First ID.
	LookupKey string
	// StringFields are CSV columns assigned as string properties under "properties.<field>".
	StringFields []string
	// IntFields are CSV columns assigned as int properties under "properties.<field>".
	IntFields []string
	// Int64Fields are CSV columns assigned as int64 properties under "properties.<field>".
	Int64Fields []string
	// Paths are the local CSV file paths to read.
	Paths []string
}

func runCSV(ctx context.Context, args []string) error {

	fs := newCSVFlagSet()

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	if csv_reader_uri == "" {
		return fmt.Errorf("-reader-uri is required")
	}

	if csv_writer_uri == "" {
		csv_writer_uri = csv_reader_uri
	}

	ex, err := export.NewExporter(ctx, csv_exporter_uri)

	if err != nil {
		return fmt.Errorf("Failed to create exporter for '%s', %w", csv_exporter_uri, err)
	}

	r, err := cli_reader.NewExpandedReader(ctx, csv_reader_uri)

	if err != nil {
		return fmt.Errorf("Failed to create reader for '%s', %w", csv_reader_uri, err)
	}

	writers := cli_writer.NewWriterSet(csv_access_token_uri, csv_pr_owner, csv_gh_fork)
	wr, err := writers.Writer(ctx, csv_writer_uri)

	if err != nil {
		return fmt.Errorf("Failed to create writer for '%s', %w", csv_writer_uri, err)
	}

	opts := &CSVOptions{
		Reader:       r,
		Writer:       wr,
		Exporter:     ex,
		LookupKey:    csv_lookup_key,
		StringFields: csv_str_fields,
		IntFields:    csv_int_fields,
		Int64Fields:  csv_int64_fields,
		Paths:        fs.Args(),
	}

	err = MergeCSVWithOptions(ctx, opts)

	if err != nil {
		return err
	}

	return writers.Close(ctx)
}

// MergeCSVWithOptions reads each CSV file in opts.Paths and merges configured fields into matching WOF records.
func MergeCSVWithOptions(ctx context.Context, opts *CSVOptions) error {

	for _, path := range opts.Paths {

		csv_r, err := csvdict.NewReaderFromPath(path)

		if err != nil {
			return fmt.Errorf("Failed to create CSV reader for '%s', %w", path, err)
		}

		for {

			row, err := csv_r.Read()

			if err == io.EOF {
				break
			}

			if err != nil {
				return fmt.Errorf("Failed to read CSV row from '%s', %w", path, err)
			}

			str_id, exists := row[opts.LookupKey]

			if !exists {
				return fmt.Errorf("Row in '%s' missing '%s' key", path, opts.LookupKey)
			}

			wof_id, err := strconv.ParseInt(str_id, 10, 64)

			if err != nil {
				return fmt.Errorf("Failed to parse '%s' as WOF ID, %w", str_id, err)
			}

			body, err := wof_reader.LoadBytes(ctx, opts.Reader, wof_id)

			if err != nil {
				slog.Warn("Failed to load record, skipping", "id", wof_id, "error", err)
				continue
			}

			updates := make(map[string]any)

			for _, field := range opts.StringFields {

				str_v, ok := row[field]

				if !ok {
					slog.Warn("Missing CSV column, skipping", "field", field, "id", wof_id)
					continue
				}

				prop_path := fmt.Sprintf("properties.%s", field)
				updates[prop_path] = str_v
			}

			for _, field := range opts.IntFields {

				str_v, ok := row[field]

				if !ok {
					slog.Warn("Missing CSV column, skipping", "field", field, "id", wof_id)
					continue
				}

				v, conv_err := strconv.Atoi(str_v)

				if conv_err != nil {
					return fmt.Errorf("Failed to convert '%s' (%s) to int, %w", field, str_v, conv_err)
				}

				prop_path := fmt.Sprintf("properties.%s", field)
				updates[prop_path] = v
			}

			for _, field := range opts.Int64Fields {

				str_v, ok := row[field]

				if !ok {
					slog.Warn("Missing CSV column, skipping", "field", field, "id", wof_id)
					continue
				}

				v, conv_err := strconv.ParseInt(str_v, 10, 64)

				if conv_err != nil {
					return fmt.Errorf("Failed to convert '%s' (%s) to int64, %w", field, str_v, conv_err)
				}

				prop_path := fmt.Sprintf("properties.%s", field)
				updates[prop_path] = v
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
