package microhoods

import (
	"embed"
)

// FS contains the embedded microhood GeoJSON fixtures.
//
//go:embed *.geojson
var FS embed.FS
