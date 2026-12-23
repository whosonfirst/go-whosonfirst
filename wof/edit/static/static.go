package static

import (
	"embed"
)

// FS contains the embedded static assets for the wof editor.
//
//go:embed css/* javascript/* wasm/* *.html
var FS embed.FS
