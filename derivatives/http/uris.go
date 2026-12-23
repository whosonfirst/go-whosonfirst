package http

import (
	"fmt"
	"net/url"
	"reflect"
	"strings"
)

// URIs defines the URL paths for each derivative format. Each format has a primary path (which may contain an "{id}"
// placeholder) and a list of alternate "Alt" paths.
type URIs struct {
	// GeoJSON is the primary path for GeoJSON output.
	GeoJSON string `json:"geojson"`
	// GeoJSONAlt is the list of alternate paths for GeoJSON output.
	GeoJSONAlt []string `json:"geojson_alt"`
	// GeoJSONLD is the primary path for GeoJSON-LD output.
	GeoJSONLD string `json:"geojsonld"`
	// GeoJSONLDAlt is the list of alternate paths for GeoJSON-LD output.
	GeoJSONLDAlt []string `json:"geojsonld_alt"`
	// NavPlace is the primary path for IIIF navPlace output.
	NavPlace string `json:"navplace"`
	// NavPlaceAlt is the list of alternate paths for IIIF navPlace output.
	NavPlaceAlt []string `json:"navplace_alt"`
	// Select is the primary path for property selection queries.
	Select string `json:"select"`
	// SelectAlt is the list of alternate paths for property selection queries.
	SelectAlt []string `json:"select_alt"`
	// SPR is the primary path for standard places response (SPR) output.
	SPR string `json:"spr"`
	// SPRAlt is the list of alternate paths for SPR output.
	SPRAlt []string `json:"spr_alt"`
	// SVG is the primary path for SVG output.
	SVG string `json:"svg"`
	// SVGAlt is the list of alternate paths for SVG output.
	SVGAlt []string `json:"svg_alt"`
	// WKT is the primary path for well-known text output.
	WKT string `json:"wkt"`
	// WKTAlt is the list of alternate paths for well-known text output.
	WKTAlt []string `json:"wkt_alt"`
}

// ApplyPrefix joins 'prefix' to each non-empty string path in u, skipping paths that already start with 'prefix'.
// The "Alt" slice fields are not modified.
func (u *URIs) ApplyPrefix(prefix string) error {

	val := reflect.ValueOf(*u)

	for i := 0; i < val.NumField(); i++ {

		field := val.Field(i)

		if field.Kind() != reflect.String {
			continue
		}

		v := field.String()

		if v == "" {
			continue
		}

		if strings.HasPrefix(v, prefix) {
			continue
		}

		new_v, err := url.JoinPath(prefix, v)

		if err != nil {
			return fmt.Errorf("Failed to assign prefix to %s, %w", v, err)
		}

		// JoinPath escapes the braces in placeholders like "{id}"
		new_v, err = url.PathUnescape(new_v)

		if err != nil {
			return fmt.Errorf("Failed to unescape %s, %w", new_v, err)
		}

		reflect.ValueOf(u).Elem().Field(i).SetString(new_v)
	}

	return nil
}

// DefaultURIs returns the default URIs, rooted at "/id/{id}/" with generic alternates such as "/geojson/".
func DefaultURIs() *URIs {

	// Note that the default path for ID-related URIs is "/id/{id}/foo"
	// mostly so that the URIForId template function will work. More generic
	// catch-all paths are stored in {NAME}Alt URI definitions. For example:
	// GeoJSON: "/id/{id}/geojson" handles: "http://localhost:8080/id/1327010993/geojson"
	// GeoJSONAlt: []string{ "/geojson", } handles: "http://localhost:8080/geojson/132/701/099/3/1327010993.geojson"

	uris_table := &URIs{

		// API/machine-readable

		GeoJSON: "/id/{id}/geojson",
		GeoJSONAlt: []string{
			"/geojson/",
		},
		GeoJSONLD: "/id/{id}/geojsonld",
		GeoJSONLDAlt: []string{
			"/geojsonld/",
		},
		NavPlace: "/id/{id}/navplace",
		NavPlaceAlt: []string{
			"/navplace/",
		},
		Select: "/id/{id}/select",
		SelectAlt: []string{
			"/select/",
		},
		SPR: "/id/{id}/spr",
		SPRAlt: []string{
			"/spr/",
		},
		SVG: "/id/{id}/svg",
		SVGAlt: []string{
			"/svg/",
		},
		WKT: "/id/{id}/wkt",
		WKTAlt: []string{
			"/wkt/",
		},
	}

	return uris_table
}
