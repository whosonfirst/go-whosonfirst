package tippecanoe

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	iterwriter "github.com/whosonfirst/go-whosonfirst/v5/iterate/writer"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
	"github.com/whosonfirst/go-writer/v3"
)

// IterwriterCallbackFuncBuilderOptions defines how records are filtered and transformed before being written.
type IterwriterCallbackFuncBuilderOptions struct {
	// RequirePolygon skips records whose geometry is not a Polygon or MultiPolygon.
	RequirePolygon bool
	// AsSPR replaces the properties of principal (not alternate geometry) records with their standard places result.
	AsSPR bool
	// IncludeAltGeoms signals that alternate geometry records should be written.
	IncludeAltGeoms bool
	// AppendSPRProperties are properties copied from the original record when AsSPR is true. The "properties." prefix is optional.
	AppendSPRProperties []string
	// Forgiving logs records which can't be processed or written, rather than returning an error.
	Forgiving bool
}

// IterwriterCallbackFuncBuilder returns an iterwriter.IterwriterCallback which filters and transforms each record
// according to 'opts' and writes it using its relative Who's On First path.
func IterwriterCallbackFuncBuilder(opts *IterwriterCallbackFuncBuilderOptions) iterwriter.IterwriterCallback {

	return func(ctx context.Context, rec *iterate.Record, wr writer.Writer) error {

		logger := slog.Default().With("path", rec.Path)

		id, uri_args, err := uri.ParseURI(rec.Path)

		if err != nil {
			return fmt.Errorf("Unable to parse %s, %w", rec.Path, err)
		}

		if uri_args.IsAlternate && !opts.IncludeAltGeoms {
			logger.Debug("Is alternate geometry, skipping")
			return nil
		}

		rel_path, err := uri.Id2RelPath(id, uri_args)

		if err != nil {
			return fmt.Errorf("Unable to derive relative (WOF) path for %s, %w", rec.Path, err)
		}

		// fail returns 'err' unless in forgiving mode, in which case it is logged.
		fail := func(err error) error {

			if opts.Forgiving {
				logger.Error("Failed to process record", "error", err)
				return nil
			}

			return err
		}

		var wr_body io.ReadSeeker = rec.Body

		if opts.RequirePolygon || opts.AsSPR {

			body, err := io.ReadAll(rec.Body)

			if err != nil {
				return fail(fmt.Errorf("Failed to read body for %s, %w", rec.Path, err))
			}

			if opts.RequirePolygon {

				switch gjson.GetBytes(body, "geometry.type").String() {
				case "Polygon", "MultiPolygon":
					// pass
				default:
					return nil
				}
			}

			if opts.AsSPR && !uri_args.IsAlternate {

				body, err = asSPR(body, opts.AppendSPRProperties)

				if err != nil {
					return fail(fmt.Errorf("Failed to derive SPR for %s, %w", rec.Path, err))
				}
			}

			wr_body = bytes.NewReader(body)
		}

		_, err = wr.Write(ctx, rel_path, wr_body)

		if err != nil {
			return fail(fmt.Errorf("Failed to write %s, %w", rec.Path, err))
		}

		return nil
	}
}

// asSPR replaces the properties of 'body' with its standard places result, plus any of the 'paths' properties
// which 'body' has.
func asSPR(body []byte, paths []string) ([]byte, error) {

	s, err := spr.WhosOnFirstSPR(body)

	if err != nil {
		return nil, err
	}

	old_props := gjson.GetBytes(body, "properties")

	body, err = sjson.SetBytes(body, "properties", s)

	if err != nil {
		return nil, fmt.Errorf("Failed to update properties with SPR, %w", err)
	}

	for _, path := range paths {

		rel_path := strings.TrimPrefix(path, "properties.")
		p_rsp := old_props.Get(rel_path)

		if !p_rsp.Exists() {
			continue
		}

		body, err = sjson.SetBytes(body, "properties."+rel_path, p_rsp.Value())

		if err != nil {
			return nil, fmt.Errorf("Failed to append %s to properties, %w", rel_path, err)
		}
	}

	return body, nil
}
