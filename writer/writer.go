package writer

import (
	"bytes"
	"context"
	"fmt"

	"github.com/paulmach/orb/geojson"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

// WriteFeature serializes 'f', exports it with the default "whosonfirst://" `export.Exporter` and writes it using 'wr'.
// It returns the record's wof:id, or -1 and an error.
func WriteFeature(ctx context.Context, wr go_writer.Writer, f *geojson.Feature) (int64, error) {

	body, err := f.MarshalJSON()

	if err != nil {
		return -1, fmt.Errorf("Failed to marshal JSON, %w", err)
	}

	return WriteBytes(ctx, wr, body)
}

// WriteFeatureWithExporter serializes 'f', exports it with the custom `export.Exporter` 'ex' and writes it using 'wr'.
// It returns the record's wof:id, or -1 and an error.
func WriteFeatureWithExporter(ctx context.Context, wr go_writer.Writer, ex export.Exporter, f *geojson.Feature) (int64, error) {

	body, err := f.MarshalJSON()

	if err != nil {
		return -1, fmt.Errorf("Failed to marshal JSON, %w", err)
	}

	return WriteBytesWithExporter(ctx, wr, ex, body)
}

// WriteBytes exports 'body' with the default "whosonfirst://" `export.Exporter` and writes it using 'wr'.
// It returns the record's wof:id, or -1 and an error.
func WriteBytes(ctx context.Context, wr go_writer.Writer, body []byte) (int64, error) {

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		return -1, fmt.Errorf("Failed to create new exporter, %w", err)
	}

	return WriteBytesWithExporter(ctx, wr, ex, body)
}

// WriteBytesWithExporter exports 'body' with the custom `export.Exporter` 'ex' and writes the result using 'wr', to the
// relative path derived from its wof:id (and src:alt_label for alternate geometries). It returns the record's wof:id,
// or -1 and an error.
func WriteBytesWithExporter(ctx context.Context, wr go_writer.Writer, ex export.Exporter, body []byte) (int64, error) {

	_, body, err := ex.Export(ctx, body)

	if err != nil {
		return -1, fmt.Errorf("Failed to export data, %w", err)
	}

	id, err := properties.Id(body)

	if err != nil {
		return -1, fmt.Errorf("Failed to derive ID, %w", err)
	}

	// START OF put me in a function somewhere...

	var rel_path string

	if alt.IsAlt(body) {

		alt_label, label_err := properties.AltLabel(body)

		if label_err != nil {
			return -1, fmt.Errorf("Failed to derive alt label, %w", label_err)
		}

		uri_args, args_err := uri.NewAlternateURIArgsFromAltLabel(alt_label)

		if args_err != nil {
			return -1, fmt.Errorf("Failed to derive URI args from label '%s', %w", alt_label, args_err)
		}

		rel_path, err = uri.Id2RelPath(id, uri_args)

	} else {
		rel_path, err = uri.Id2RelPath(id)
	}

	if err != nil {
		return -1, fmt.Errorf("Failed to derive relative path, %w", err)
	}

	// END OF put me in a function somewhere...

	br := bytes.NewReader(body)

	_, err = wr.Write(ctx, rel_path, br)

	if err != nil {
		return -1, fmt.Errorf("Failed to write %s, %w", rel_path, err)
	}

	return id, nil
}
