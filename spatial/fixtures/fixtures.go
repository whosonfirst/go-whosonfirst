package fixtures

import (
	"embed"
)

// FS contains the embedded GeoJSON fixtures.
//
//go:embed *.geojson
var FS embed.FS
