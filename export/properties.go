package export

import (
	"bytes"
	"context"
	"encoding/json/v2"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"github.com/whosonfirst/go-whosonfirst/v5/export/properties"
	wof_properties "github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
)

// EnsureProperties ensures that all the properties in 'to_ensure' are present in 'body', assigning them
// if necessary.
func EnsureProperties(ctx context.Context, body []byte, to_ensure map[string]any) ([]byte, error) {

	to_assign := make(map[string]any)

	for path, v := range to_ensure {

		rsp := gjson.GetBytes(body, path)

		if rsp.Exists() {
			continue
		}

		to_assign[path] = v
	}

	return AssignProperties(ctx, body, to_assign)
}

// AssignProperties writes all the properties in 'to_assign' to 'body'.
func AssignProperties(ctx context.Context, body []byte, to_assign map[string]any) ([]byte, error) {

	var err error

	for path, v := range to_assign {

		body, err = sjson.SetBytes(body, path, v)

		if err != nil {
			return nil, properties.SetPropertyFailed(path, err)
		}
	}

	return body, nil
}

// AssignPropertiesIfChanged writes all the properties in 'to_assign' to 'body' if they are absent or contain a new value.
// Changes to properties.wof:lastmodified are ignored.
func AssignPropertiesIfChanged(ctx context.Context, body []byte, to_assign map[string]any) (bool, []byte, error) {

	var err error
	changed := false

	for path, v := range to_assign {

		if path == wof_properties.PATH_WOF_LASTMODIFIED {
			continue
		}

		rsp := gjson.GetBytes(body, path)

		if rsp.Exists() {

			old, err := json.Marshal(rsp.Value(), json.Deterministic(true))

			if err != nil {
				return changed, nil, err
			}

			newVal, err := json.Marshal(v, json.Deterministic(true))

			if err != nil {
				return changed, nil, err
			}

			if bytes.Equal(old, newVal) {
				continue
			}
		}

		body, err = sjson.SetBytes(body, path, v)

		if err != nil {
			return changed, nil, properties.SetPropertyFailed(path, err)
		}

		changed = true
	}

	return changed, body, nil
}

// RemovePropertiesIfChanged filters 'to_remove' to ensure they are present in 'body' before removing them.
func RemovePropertiesIfChanged(ctx context.Context, body []byte, to_remove []string) (bool, []byte, error) {

	props := make([]string, 0)

	for _, path := range to_remove {

		rsp := gjson.GetBytes(body, path)

		if rsp.Exists() {
			props = append(props, path)
		}
	}

	if len(props) == 0 {
		return false, body, nil
	}

	new_body, err := RemoveProperties(ctx, body, props)

	if err != nil {
		return true, nil, err
	}

	return true, new_body, err
}

// RemoveProperties removes all the properties in 'to_remove' from 'body'.
func RemoveProperties(ctx context.Context, body []byte, to_remove []string) ([]byte, error) {

	var err error

	for _, path := range to_remove {

		body, err = sjson.DeleteBytes(body, path)

		if err != nil {
			return nil, properties.RemovePropertyFailed(path, err)
		}
	}

	return body, nil
}
