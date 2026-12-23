package client

import (
	"context"
	"flag"

	"github.com/sfomuseum/go-flags/flagset"
)

// RunOptions defines options for the gRPC spatial client application.
type RunOptions struct {
	// Host is the host of the gRPC server.
	Host string `json:"host"`
	// Port is the port of the gRPC server.
	Port int `json:"port"`
	// Stdout writes results to STDOUT.
	Stdout bool `json:"stdout"`
	// Null writes results to io.Discard.
	Null bool `json:"null"`
	// Latitude is the latitude of the point to query.
	Latitude float64 `json:"latitude"`
	// Longitude is the longitude of the point to query.
	Longitude float64 `json:"longitude"`
	// Placetypes restricts results to these placetypes.
	Placetypes []string `json:"placetypes,omitempty"`
	// Geometries selects which geometries are queried: "all", "alt" or "default".
	Geometries string `json:"geometries,omitempty"`
	// AlternateGeometries restricts results to these alternate geometry labels.
	AlternateGeometries []string `json:"alternate_geometries,omitempty"`
	// IsCurrent restricts results by existential flag (-1, 0, 1).
	IsCurrent []int64 `json:"is_current,omitempty"`
	// IsCeased restricts results by existential flag (-1, 0, 1).
	IsCeased []int64 `json:"is_ceased,omitempty"`
	// IsDeprecated restricts results by existential flag (-1, 0, 1).
	IsDeprecated []int64 `json:"is_deprecated,omitempty"`
	// IsSuperseded restricts results by existential flag (-1, 0, 1).
	IsSuperseded []int64 `json:"is_superseded,omitempty"`
	// IsSuperseding restricts results by existential flag (-1, 0, 1).
	IsSuperseding []int64 `json:"is_superseding,omitempty"`
	// InceptionDate is an EDTF date string used to filter results by inception.
	InceptionDate string `json:"inception_date,omitempty"`
	// CessationDate is an EDTF date string used to filter results by cessation.
	CessationDate string `json:"cessation_date,omitempty"`
	// Properties are the Who's On First properties to append to each result.
	Properties []string `json:"properties,omitempty"`
	// Sort lists the sort URIs used to order results.
	Sort []string `json:"sort,omitempty"`
}

// RunOptionsFromFlagSet parses fs, applies WHOSONFIRST-prefixed environment variables to its flags
// and returns a RunOptions derived from the result.
func RunOptionsFromFlagSet(ctx context.Context, fs *flag.FlagSet) (*RunOptions, error) {

	flagset.Parse(fs)

	err := flagset.SetFlagsFromEnvVars(fs, "WHOSONFIRST")

	if err != nil {
		return nil, err
	}

	opts := &RunOptions{
		Host:                host,
		Port:                port,
		Stdout:              stdout,
		Null:                null,
		Latitude:            latitude,
		Longitude:           longitude,
		Placetypes:          placetypes,
		Geometries:          geometries,
		AlternateGeometries: alt_geoms,
		IsCurrent:           is_current,
		IsCeased:            is_ceased,
		IsDeprecated:        is_deprecated,
		IsSuperseded:        is_superseded,
		IsSuperseding:       is_superseding,
		InceptionDate:       inception,
		CessationDate:       cessation,
		Properties:          props,
		Sort:                sort_uris,
	}

	return opts, nil
}
