package www

// NOTE: This will eventually be replaced by aaronland/go-http/v5/opengraph

// https://ogp.me/

// OpenGraph describes a struct containing OpenGraph metadata to pass down to
// templates and include as HTML <meta> tags
type OpenGraph struct {
	// Type is the "og:type" value.
	Type string
	// SiteName is the "og:site_name" value.
	SiteName string
	// Title is the "og:title" value.
	Title string
	// Description is the "og:description" value.
	Description string
	// Image is the "og:image" URL, which may be empty.
	Image string
}
