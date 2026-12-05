package main

import (
	"encoding/json/v2"
	"flag"
	"fmt"
	"log"
	"os"

	_ "github.com/whosonfirst/go-whosonfirst/v5/spatial/pmtiles"
	_ "github.com/whosonfirst/go-whosonfirst/v5/spatial/sqlite"

	"github.com/paulmach/orb/geojson"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/geo"
)

func main() {

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Computes a point within a GeoJSON geometry and prints it as a GeoJSON feature.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options] path(N) path(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	for _, path := range flag.Args() {

		body, err := os.ReadFile(path)

		if err != nil {
			log.Fatalf("Failed to read %s, %v", path, err)
		}

		f, err := geojson.UnmarshalFeature(body)

		if err != nil {
			log.Fatalf("Failed to unmarsal %s, %v", path, err)
		}

		pt, ok := geo.FindInnerPoint(f.Geometry)

		if !ok {
			log.Fatalf("Failed to derive inner point for %s", path)
		}

		pt_f := geojson.NewFeature(pt)
		pt_f.Properties = map[string]any{
			"hello": "world",
		}

		json.MarshalWrite(os.Stdout, pt_f, json.Deterministic(true))
		os.Stdout.WriteString("\n")
	}

}
