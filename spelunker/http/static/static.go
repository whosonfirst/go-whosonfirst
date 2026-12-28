// Package static provides the embedded static assets for the Spelunker web application.
package static

import (
	"embed"
)

// FS contains the embedded CSS, JavaScript and font assets.
//
//go:embed css/*.css javascript/*.js fonts/*
var FS embed.FS
