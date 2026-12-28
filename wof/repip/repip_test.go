package repip

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/paulmach/orb"
	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/filter"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy/strategy"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// emptyDatabase is a SpatialDatabase in which nothing contains any point.
type emptyDatabase struct {
	database.SpatialDatabase
}

type emptyResults struct{}

func (emptyResults) Results() []spr.StandardPlacesResult { return nil }

func (emptyDatabase) PointInPolygon(context.Context, *orb.Point, ...spatial.Filter) (spr.StandardPlacesResults, error) {
	return emptyResults{}, nil
}

// The country is XY because that is what a record without a parent resolves to
const test_record = `{"type":"Feature","properties":{"wof:id":1,"wof:name":"Test","wof:placetype":"locality","wof:country":"XY","wof:repo":"test","wof:parent_id":-1,"src:geom":"test"},"geometry":{"type":"Point","coordinates":[1,2]}}`

func TestRunWithOptions(t *testing.T) {

	ctx := context.Background()

	resolver, err := hierarchy.NewPointInPolygonHierarchyResolver(ctx, &hierarchy.PointInPolygonHierarchyResolverOptions{
		Database: emptyDatabase{},
	})

	if err != nil {
		t.Fatal(err)
	}

	assign := func(parent_id int64) strategy.Strategy {
		return strategy.StrategyFunc(func(context.Context, *strategy.Context) (*strategy.Resolution, error) {
			return &strategy.Resolution{ParentId: &parent_id}, nil
		})
	}

	tests := []struct {
		name      string
		parent_id int64
		placetype string
		stdout    bool
		in_file   int64 // expected wof:parent_id in the file afterwards
		in_stdout bool
	}{
		{"in place", 2, "", false, 2, false},
		{"stdout leaves file alone", 2, "", true, -1, true},
		{"no change writes nothing", -1, "", true, -1, false},
		// The placetype override is saved even if the resolver changes nothing else
		{"placetype override without change", -1, "region", false, -1, false},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			path := filepath.Join(t.TempDir(), "1.geojson")

			err := os.WriteFile(path, []byte(test_record), 0644)

			if err != nil {
				t.Fatal(err)
			}

			opts := &RunOptions{
				URIs:         []string{path},
				Resolver:     resolver,
				Strategy:     assign(tt.parent_id),
				Placetype:    tt.placetype,
				Stdout:       tt.stdout,
				InputFilters: &filter.SPRInputs{},
			}

			r, w, err := os.Pipe()

			if err != nil {
				t.Fatal(err)
			}

			original_stdout := os.Stdout
			os.Stdout = w

			run_err := RunWithOptions(ctx, opts)

			os.Stdout = original_stdout
			w.Close()

			output, err := io.ReadAll(r)

			if err != nil {
				t.Fatal(err)
			}

			if run_err != nil {
				t.Fatal(run_err)
			}

			body, err := os.ReadFile(path)

			if err != nil {
				t.Fatal(err)
			}

			if got := gjson.GetBytes(body, "properties.wof:parent_id").Int(); got != tt.in_file {
				t.Errorf("parent ID in file = %d, want %d", got, tt.in_file)
			}

			want_placetype := "locality"

			if tt.placetype != "" {
				want_placetype = tt.placetype
			}

			// With -stdout the file is left alone
			if tt.stdout {
				want_placetype = "locality"
			}

			if got := gjson.GetBytes(body, "properties.wof:placetype").String(); got != want_placetype {
				t.Errorf("placetype in file = %s, want %s", got, want_placetype)
			}

			if (len(output) > 0) != tt.in_stdout {
				t.Errorf("unexpected STDOUT output: %q", output)
			}
		})
	}
}
