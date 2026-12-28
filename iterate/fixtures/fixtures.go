package fixtures

import (
	"embed"
)

// FS contains the embedded fixture data files.
//
//go:embed data/*
var FS embed.FS
