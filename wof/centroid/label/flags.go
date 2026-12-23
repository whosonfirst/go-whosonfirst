package label

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
)

// as_geojson is the value of the -geojson flag.
var as_geojson bool

// DefaultFlagSet returns the flag.FlagSet for the "label-centroid" command.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("label-centroid")

	fs.BoolVar(&as_geojson, "geojson", false, "Emit the label centroid as a GeoJSON Point feature instead of CSV.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Calculate a label centroid from the geometry of a GeoJSON feature. Use - to read from STDIN.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s label-centroid [options] path\n", os.Args[0])
		fs.PrintDefaults()
	}

	return fs
}
