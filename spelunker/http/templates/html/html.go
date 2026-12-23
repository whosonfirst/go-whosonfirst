// Package html provides functions for working with ".html" templates.
package html

import (
	"context"
	"embed"

	sfomuseum_html "github.com/sfomuseum/go-template/html"
	"html/template"
)

// FS contains the embedded ".html" templates.
//
//go:embed *.html
var FS embed.FS

// LoadTemplates parses the ".html" templates in `FS`.
func LoadTemplates(ctx context.Context) (*template.Template, error) {

	return sfomuseum_html.LoadTemplates(ctx, FS)
}
