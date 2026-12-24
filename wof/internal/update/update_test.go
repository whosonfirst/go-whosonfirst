package update

import (
	"context"
	"testing"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/geojson"
	"github.com/tidwall/gjson"
)

func TestUpdateFeatureProperties(t *testing.T) {

	tests := []struct {
		name       string
		kind       string
		existing   string // raw JSON; empty means the property is absent
		value      string
		if_missing bool
		changed    bool
		want       string
	}{
		{"string added", "string", "", "x", false, true, `"x"`},
		{"string unchanged", "string", `"x"`, "x", false, false, `"x"`},
		{"string replaces number", "string", `5`, "5", false, true, `"5"`},
		{"int unchanged", "int", `5`, "5", false, false, `5`},
		{"int replaces string", "int", `"5"`, "5", false, true, `5`},
		{"int replaces fraction", "int", `5.5`, "5", false, true, `5`},
		{"int zero replaces false", "int", `false`, "0", false, true, `0`},
		{"float unchanged", "float", `1.5`, "1.5", false, false, `1.5`},
		{"float replaces string", "float", `"1.5"`, "1.5", false, true, `1.5`},
		{"bool unchanged", "bool", `false`, "false", false, false, `false`},
		{"bool replaces string", "bool", `"true"`, "true", false, true, `true`},
		{"bool replaces number", "bool", `1`, "true", false, true, `true`},
		{"if missing keeps existing", "int", `"5"`, "6", true, false, `"5"`},
		{"if missing adds absent", "bool", "", "true", true, true, `true`},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			body := `{"properties":{}}`

			if tt.existing != "" {
				body = `{"properties":{"p":` + tt.existing + `}}`
			}

			opts := &UpdateFeatureOptions{IfMissing: tt.if_missing}
			arg := "properties.p=" + tt.value

			var err error

			switch tt.kind {
			case "string":
				err = opts.StringProperties.Set(arg)
			case "int":
				err = opts.Int64Properties.Set(arg)
			case "float":
				err = opts.Float64Properties.Set(arg)
			case "bool":
				err = opts.BooleanProperties.Set(arg)
			}

			if err != nil {
				t.Fatal(err)
			}

			changed, new_body, err := UpdateFeature(context.Background(), []byte(body), opts)

			if err != nil {
				t.Fatal(err)
			}

			if changed != tt.changed {
				t.Errorf("changed = %t, want %t", changed, tt.changed)
			}

			if got := gjson.GetBytes(new_body, "properties.p").Raw; got != tt.want {
				t.Errorf("value = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestUpdateFeatureGeometry(t *testing.T) {

	body := []byte(`{"geometry":{"type":"Point","coordinates":[1,2]},"properties":{}}`)

	opts := &UpdateFeatureOptions{
		Geometry:  geojson.NewGeometry(orb.Point{1, 2}),
		IfMissing: true,
	}

	// Geometry is documented as always assigned, even if identical or IfMissing is set
	changed, new_body, err := UpdateFeature(context.Background(), body, opts)

	if err != nil {
		t.Fatal(err)
	}

	if !changed {
		t.Error("expected geometry assignment to count as a change")
	}

	if got := gjson.GetBytes(new_body, "geometry.coordinates").String(); got != "[1,2]" {
		t.Errorf("coordinates = %s", got)
	}
}
