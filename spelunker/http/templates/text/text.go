// Package text provides functions for working with ".txt" templates.
package text

import (
	"context"
	"embed"
	"text/template"

	sfomuseum_text "github.com/sfomuseum/go-template/text"
)

// FS contains the embedded ".txt" templates.
//
//go:embed *.txt
var FS embed.FS

// LoadTemplates parses the ".txt" templates in `FS`.
func LoadTemplates(ctx context.Context) (*template.Template, error) {

	return sfomuseum_text.LoadTemplates(ctx, FS)
}
