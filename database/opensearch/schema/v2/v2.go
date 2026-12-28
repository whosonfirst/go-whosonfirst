package v2

import (
	"embed"
)

// FS contains the JSON settings and mappings files for the "v2" Spelunker OpenSearch index.
//
//go:embed *.json
var FS embed.FS
