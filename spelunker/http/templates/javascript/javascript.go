// Package javascript provides functions for working with ".js" templates.
package javascript

import (
	"context"
	"embed"

	sfomuseum_text "github.com/sfomuseum/go-template/text"
	"text/template"
)

// FS contains the embedded ".js" templates.
//
//go:embed *.js
var FS embed.FS

// LoadTemplates parses the ".js" templates in `FS`.
func LoadTemplates(ctx context.Context) (*template.Template, error) {

	return sfomuseum_text.LoadTemplatesMatching(ctx, "*.js", FS)
}
