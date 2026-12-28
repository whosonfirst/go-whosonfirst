package util

import (
	"encoding/json/v2"
	"strconv"
	"strings"

	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// SPRToMap converts 's' to a `map[string]string` instance, keyed by the JSON property names of 's'. Lists are
// encoded as comma-separated IDs, null values as empty strings and objects as JSON.
func SPRToMap(s spr.StandardPlacesResult) (map[string]string, error) {

	attrs := make(map[string]string)

	enc, err := json.Marshal(s, json.Deterministic(true))

	if err != nil {
		return attrs, err
	}

	var tmp map[string]any

	err = json.Unmarshal(enc, &tmp)

	if err != nil {
		return attrs, err
	}

	for k, v := range tmp {

		var str_v string

		switch t := v.(type) {

		case int64:
			str_v = strconv.FormatInt(t, 10)
		case float64:
			str_v = strconv.FormatFloat(t, 'f', -1, 64)
		case string:
			str_v = t
		case bool:
			str_v = strconv.FormatBool(t)
		case nil:
			str_v = ""
		case []any:

			ids := make([]string, 0)

			for _, i := range t {

				var i64 int64

				switch it := i.(type) {

				case float64:
					i64 = int64(it)
				case int64:
					i64 = it
				default:
					i64 = 0
				}

				ids = append(ids, strconv.FormatInt(i64, 10))
			}

			str_v = strings.Join(ids, ",")

		default:

			enc_v, err := json.Marshal(t, json.Deterministic(true))

			if err != nil {
				return attrs, err
			}

			str_v = string(enc_v)
		}

		attrs[k] = str_v
	}

	return attrs, nil
}
