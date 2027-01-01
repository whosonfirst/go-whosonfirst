package create

import (
	"context"
	"fmt"
	"strings"

	"github.com/tidwall/sjson"
	go_reader "github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	wof_reader "github.com/whosonfirst/go-whosonfirst/v5/reader"
)

// StubOptions configures CreateStub.
type StubOptions struct {
	// Name is the required wof:name property for the new stub record.
	Name string
	// Placetype is the required wof:placetype property for the new stub record.
	Placetype string
	// Repo is the required wof:repo property for the new stub record.
	Repo string
	// Country is an optional wof:country code for the new stub record.
	Country string
	// ParentID is the wof:parent_id property (defaults to -1 when 0).
	ParentID int64
	// ParentReader, if non-nil and ParentID > 0, loads the parent record to inherit wof:hierarchy and wof:country.
	ParentReader go_reader.Reader
	// ID, if > 0, sets an explicit properties.wof:id on the stub record.
	ID int64
	// Latitude is the latitude of the stub Point geometry.
	Latitude float64
	// Longitude is the longitude of the stub Point geometry.
	Longitude float64
	// SrcGeom is the src:geom property (defaults to "unknown").
	SrcGeom string
	// Properties holds any additional gjson path -> value pairs to assign on the stub record.
	Properties map[string]any
}

// CreateStub constructs an unexported Who's On First stub GeoJSON Feature from opts.
// It does not assign a generated wof:id or run an exporter.
func CreateStub(ctx context.Context, opts *StubOptions) ([]byte, error) {

	if opts == nil {
		return nil, fmt.Errorf("StubOptions is required")
	}

	rec_name := strings.TrimSpace(opts.Name)

	if rec_name == "" {
		return nil, fmt.Errorf("Name is required")
	}

	rec_placetype := strings.TrimSpace(opts.Placetype)

	if rec_placetype == "" {
		return nil, fmt.Errorf("Placetype is required")
	}

	rec_repo := strings.TrimSpace(opts.Repo)

	if rec_repo == "" {
		return nil, fmt.Errorf("Repo is required")
	}

	rec_parent_id := opts.ParentID

	if rec_parent_id == 0 {
		rec_parent_id = -1
	}

	rec_src_geom := strings.TrimSpace(opts.SrcGeom)

	if rec_src_geom == "" {
		rec_src_geom = "unknown"
	}

	body := []byte(`{"type":"Feature","properties":{},"geometry":{"type":"Point","coordinates":[0,0]}}`)

	updates := map[string]any{
		properties.PATH_WOF_NAME:      rec_name,
		properties.PATH_WOF_PLACETYPE: rec_placetype,
		properties.PATH_WOF_REPO:      rec_repo,
		properties.PATH_WOF_PARENTID:  rec_parent_id,
		properties.PATH_SRC_GEOM:      rec_src_geom,
		"geometry.coordinates":        []float64{opts.Longitude, opts.Latitude},
	}

	if opts.ID > 0 {
		updates[properties.PATH_WOF_ID] = opts.ID
	}

	if opts.Country != "" {
		updates[properties.PATH_WOF_COUNTRY] = opts.Country
	}

	if rec_parent_id > 0 && opts.ParentReader != nil {

		parent_body, err := wof_reader.LoadBytes(ctx, opts.ParentReader, rec_parent_id)

		if err != nil {
			return nil, fmt.Errorf("Failed to load parent record %d, %w", rec_parent_id, err)
		}

		parent_hiers := properties.Hierarchies(parent_body)

		if len(parent_hiers) > 0 {
			updates[properties.PATH_WOF_HIERARCHY] = parent_hiers
		}

		if opts.Country == "" {

			parent_country := properties.Country(parent_body)

			if parent_country != "" && parent_country != "XX" {
				updates[properties.PATH_WOF_COUNTRY] = parent_country
			}
		}
	}

	for path, val := range opts.Properties {
		updates[path] = val
	}

	for path, val := range updates {

		new_body, err := sjson.SetBytes(body, path, val)

		if err != nil {
			return nil, fmt.Errorf("Failed to set '%s', %w", path, err)
		}

		body = new_body
	}

	return body, nil
}
