package properties

import (
	"context"
	"testing"

	"github.com/tidwall/gjson"
)

func TestEnsureInceptionOpenInterval(t *testing.T) {

	tests := []struct {
		edtf  string
		lower string
		upper string
	}{
		{"2019/..", "2019-01-01", ""},
		{"2019/", "2019-01-01", ""},
		{"../2019", "", "2019-12-31"},
		{"/2019", "", "2019-12-31"},
	}

	for _, test := range tests {

		// Stale bounds from a previous value must not survive
		feature := []byte(`{"properties":{"edtf:inception":"` + test.edtf + `","date:inception_lower":"1900-01-01","date:inception_upper":"1900-01-01"}}`)

		body, err := EnsureInception(context.Background(), feature)

		if err != nil {
			t.Fatalf("Failed to ensure inception for '%s', %v", test.edtf, err)
		}

		lower := gjson.GetBytes(body, `properties.date:inception_lower`).String()
		upper := gjson.GetBytes(body, `properties.date:inception_upper`).String()

		if lower != test.lower || upper != test.upper {
			t.Errorf("Unexpected bounds for '%s': '%s', '%s'", test.edtf, lower, upper)
		}
	}
}
