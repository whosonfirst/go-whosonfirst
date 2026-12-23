package server

import (
	"context"
	"flag"
	"fmt"
	"net/url"
	"strings"

	"github.com/mitchellh/copystructure"
	"github.com/sfomuseum/go-flags/flagset"
	"github.com/whosonfirst/go-whosonfirst/v5/derivatives/http"
)

// RunOptions defines options for the derivatives server application.
type RunOptions struct {
	// ServerURI is the aaronland/go-http/v5/server.Server URI used to listen for requests.
	ServerURI string `json:"server_uri"`
	// ProviderURI is the derivatives.Provider URI used to retrieve records.
	ProviderURI string `json:"provider_uri"`
	// URIs are the paths that handlers are registered on.
	URIs *http.URIs `json:"uris"`
	// NavPlaceMaxFeatures is the maximum number of IDs allowed in a navPlace request.
	NavPlaceMaxFeatures int `json:"navplace_max_features"`
	// EnableCORS enables CORS support.
	EnableCORS bool `json:"enable_cors"`
	// CORSAllowedOrigins are the origins allowed to make CORS requests.
	CORSAllowedOrigins []string `json:"cors_allowed_origins"`
	// Verbose enables debug logging.
	Verbose bool `json:"verbose"`
}

// Clone returns a deep copy of o, or an error if the copy fails.
func (o *RunOptions) Clone() (*RunOptions, error) {

	v, err := copystructure.Copy(o)

	if err != nil {
		return nil, fmt.Errorf("Failed to create local run options, %w", err)
	}

	new_opts := v.(*RunOptions)
	return new_opts, nil
}

// RunOptionsFromFlagSet parses fs, applies WHOSONFIRST-prefixed environment variables to its flags
// and returns a RunOptions derived from the result.
func RunOptionsFromFlagSet(ctx context.Context, fs *flag.FlagSet) (*RunOptions, error) {

	flagset.Parse(fs)

	err := flagset.SetFlagsFromEnvVars(fs, "WHOSONFIRST")

	if err != nil {
		return nil, fmt.Errorf("Failed to assign flags from environment variables, %w", err)
	}

	uris := http.DefaultURIs()
	uris.GeoJSON = path_geojson
	uris.GeoJSONAlt = path_geojson_alt
	uris.GeoJSONLD = path_geojsonld
	uris.GeoJSONLDAlt = path_geojsonld_alt
	uris.NavPlace = path_navplace
	uris.NavPlaceAlt = path_navplace_alt
	uris.Select = path_select
	uris.SelectAlt = path_select_alt
	uris.SPR = path_spr
	uris.SPRAlt = path_spr_alt
	uris.SVG = path_svg
	uris.SVGAlt = path_svg_alt
	uris.WKT = path_wkt
	uris.WKTAlt = path_wkt_alt

	if reader_uri != "" && strings.Contains(provider_uri, "{reader_uri}") {
		provider_uri = strings.Replace(provider_uri, "{reader_uri}", url.QueryEscape(reader_uri), 1)
	}

	opts := &RunOptions{
		ServerURI:           server_uri,
		ProviderURI:         provider_uri,
		URIs:                uris,
		NavPlaceMaxFeatures: navplace_max_features,
		EnableCORS:          enable_cors,
		CORSAllowedOrigins:  cors_allowed_origins,
		Verbose:             verbose,
	}

	return opts, nil
}
