package edtf

import (
	"fmt"
	"strings"

	"github.com/sfomuseum/go-edtf"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// UpdateBytes replaces the legacy values "open" and "uuuu" in the "edtf:" properties of 'body' with edtf.OPEN and
// edtf.UNKNOWN. It reports whether any values changed and returns the resulting document, or an error if 'body' has no
// properties or a value can't be assigned.
func UpdateBytes(body []byte) (bool, []byte, error) {

	props := gjson.GetBytes(body, "properties")

	if !props.Exists() {
		return false, nil, fmt.Errorf("Missing properties")
	}

	changed := false

	for k, v := range props.Map() {

		if !strings.HasPrefix(k, "edtf:") {
			continue
		}

		path := fmt.Sprintf("properties.%s", k)

		var err error

		switch v.String() {
		case "open":

			body, err = sjson.SetBytes(body, path, edtf.OPEN)

			if err != nil {
				return false, nil, fmt.Errorf("Failed to assign %s, %w", path, err)
			}

			changed = true

		case "uuuu":

			body, err = sjson.SetBytes(body, path, edtf.UNKNOWN)

			if err != nil {
				return false, nil, fmt.Errorf("Failed to assign %s, %w", path, err)
			}

			changed = true

		default:
			// https://github.com/whosonfirst/go-whosonfirst-edtf/issues
			// pass
		}
	}

	return changed, body, nil
}
