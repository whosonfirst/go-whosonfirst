// Package golang provides functions for working with ".golang" templates.
package golang

import (
	"context"
	"embed"

	sfomuseum_text "github.com/sfomuseum/go-template/text"
	"text/template"
)

// FS contains the embedded ".golang" templates.
//
//go:embed *.golang
var FS embed.FS

// LoadTemplates parses the ".golang" templates in `FS`.
func LoadTemplates(ctx context.Context) (*template.Template, error) {

	return sfomuseum_text.LoadTemplatesMatching(ctx, "*.golang", FS)
}
