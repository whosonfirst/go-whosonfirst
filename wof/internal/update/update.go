package update

// Move this in to go-whosonfirst-export... TBD

import (
	"context"

	"github.com/paulmach/orb/geojson"
	"github.com/sfomuseum/go-flags/multi"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// UpdateFeatureOptions defines the property and geometry updates applied by UpdateFeature.
type UpdateFeatureOptions struct {
	// StringProperties maps JSON paths to the string values to set.
	StringProperties multi.KeyValueString
	// Int64Properties maps JSON paths to the integer values to set.
	Int64Properties multi.KeyValueInt64
	// Float64Properties maps JSON paths to the floating point values to set.
	Float64Properties multi.KeyValueFloat64
	// BooleanProperties maps JSON paths to the boolean values to set.
	BooleanProperties multi.KeyValueBool
	// Geometry, if not nil, replaces the feature's geometry.
	Geometry *geojson.Geometry
	// IfMissing only sets properties that do not already exist.
	IfMissing bool
}

// UpdateFeature applies 'opts' to the feature 'body' and returns whether anything changed along with the updated body.
// Properties whose existing value already matches are left alone. A non-nil Geometry is always assigned and counted as a change.
func UpdateFeature(ctx context.Context, body []byte, opts *UpdateFeatureOptions) (bool, []byte, error) {

	changed := false

	for _, p := range opts.StringProperties {

		path := p.Key()
		new_value := p.Value()

		update := true

		old_rsp := gjson.GetBytes(body, path)

		if old_rsp.Exists() {

			old_value := old_rsp.String()

			if old_value == new_value {
				update = false
			}

			if update && opts.IfMissing {
				update = false
			}
		}

		if update {

			new_body, err := sjson.SetBytes(body, path, new_value)

			if err != nil {
				return false, nil, err
			}

			body = new_body
			changed = true
		}
	}

	for _, p := range opts.Int64Properties {

		path := p.Key()
		new_value := p.Value()

		update := true

		old_rsp := gjson.GetBytes(body, path)

		if old_rsp.Exists() {

			old_value := old_rsp.Int()

			if old_value == new_value {
				update = false
			}

			if update && opts.IfMissing {
				update = false
			}
		}

		if update {

			new_body, err := sjson.SetBytes(body, path, new_value)

			if err != nil {
				return false, nil, err
			}

			body = new_body
			changed = true
		}
	}

	for _, p := range opts.Float64Properties {

		path := p.Key()
		new_value := p.Value()

		update := true

		old_rsp := gjson.GetBytes(body, path)

		if old_rsp.Exists() {

			old_value := old_rsp.Float()

			if old_value == new_value {
				update = false
			}

			if update && opts.IfMissing {
				update = false
			}
		}

		if update {

			new_body, err := sjson.SetBytes(body, path, new_value)

			if err != nil {
				return false, nil, err
			}

			body = new_body
			changed = true
		}
	}

	for _, p := range opts.BooleanProperties {

		path := p.Key()
		new_value := p.Value()

		update := true

		old_rsp := gjson.GetBytes(body, path)

		if old_rsp.Exists() {

			old_value := old_rsp.Bool()

			if old_value == new_value {
				update = false
			}

			if update && opts.IfMissing {
				update = false
			}
		}

		if update {

			new_body, err := sjson.SetBytes(body, path, new_value)

			if err != nil {
				return false, nil, err
			}

			body = new_body
			changed = true
		}
	}

	if opts.Geometry != nil {

		new_body, err := sjson.SetBytes(body, "geometry", opts.Geometry)

		if err != nil {
			return false, nil, err
		}

		body = new_body
		changed = true
	}

	return changed, body, nil
}
