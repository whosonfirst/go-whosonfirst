package label

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"os"
	"strconv"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/geojson"
	"github.com/sfomuseum/go-csvdict/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/geo"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
)

// LabelCentroidCommand calculates a label point from a feature's geometry.
type LabelCentroidCommand struct {
	// Command is the embedded interface; it is never assigned and Run is implemented by LabelCentroidCommand.
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.MustRegisterCommand(ctx, "label-centroid", NewLabelCentroidCommand)
}

// NewLabelCentroidCommand returns a new LabelCentroidCommand; 'cmd' is ignored.
func NewLabelCentroidCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &LabelCentroidCommand{}
	return c, nil
}

// Run reads one GeoJSON feature from a file or STDIN and writes its label centroid to STDOUT.
func (c *LabelCentroidCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()
	fs.Parse(args)

	if fs.NArg() != 1 {
		return fmt.Errorf("Expected a single GeoJSON file path or - for STDIN")
	}

	path := fs.Arg(0)
	body, err := reader.BytesFromURI(ctx, path)

	if err != nil {
		return fmt.Errorf("Failed to open %s for reading, %w", path, err)
	}

	f, err := geojson.UnmarshalFeature(body)

	if err != nil {
		return fmt.Errorf("Failed to unmarshal GeoJSON feature for %s, %w", path, err)
	}

	pt, ok := geo.FindInnerPoint(f.Geometry)

	if !ok {
		return fmt.Errorf("Failed to derive label centroid for %s", path)
	}

	if as_geojson {

		pt = orb.Round(pt).(orb.Point)
		label := geojson.NewFeature(pt)
		label.Properties["lbl:latitude"] = pt.Y()
		label.Properties["lbl:longitude"] = pt.X()

		err = json.MarshalWrite(os.Stdout, label, json.Deterministic(true))

		if err != nil {
			return fmt.Errorf("Failed to write GeoJSON feature for %s, %w", path, err)
		}

		return nil
	}

	out := map[string]string{
		"uri":       path,
		"source":    "label-centroid",
		"latitude":  strconv.FormatFloat(pt.Y(), 'g', -1, 64),
		"longitude": strconv.FormatFloat(pt.X(), 'g', -1, 64),
	}

	csv_wr, err := csvdict.NewWriter(os.Stdout)

	if err != nil {
		return fmt.Errorf("Failed to create new CSV writer, %w", err)
	}

	err = csv_wr.WriteRow(out)

	if err != nil {
		return fmt.Errorf("Failed to write CSV row for %s, %w", path, err)
	}

	csv_wr.Flush()
	return csv_wr.Error()
}
