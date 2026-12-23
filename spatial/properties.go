package spatial

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	_ "log"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// PropertiesResponse is a map of property names to values.
type PropertiesResponse map[string]any

// PropertiesResponseResults is a list of PropertiesResponse, one per place.
type PropertiesResponseResults struct {
	// Properties are the response properties for each place.
	Properties []*PropertiesResponse `json:"places"` // match spr response
}

// PropertiesResponseOptions defines how properties are appended to SPR responses.
type PropertiesResponseOptions struct {
	// Reader is used to read the source record for each result, using its SPR path.
	Reader reader.Reader
	// SourcePrefix is an optional path prefix for keys read from the source record (for example "properties").
	SourcePrefix string
	// TargetPrefix is an optional path prefix for keys set in the response.
	TargetPrefix string
	// Keys are the properties to copy. Keys ending in "*" or ":" are treated as prefixes matching multiple properties.
	Keys []string
}

// PropertiesResponseResultsWithStandardPlacesResults reads the record for each result in "results" and returns the
// SPR of each, as a map, with the properties defined in opts.Keys appended. It returns an error if any record cannot
// be read or processed.
func PropertiesResponseResultsWithStandardPlacesResults(ctx context.Context, opts *PropertiesResponseOptions, results spr.StandardPlacesResults) (*PropertiesResponseResults, error) {

	previous_results := results.Results()

	new_results := make([]*PropertiesResponse, len(previous_results))

	for idx, r := range previous_results {

		path := r.Path()

		fh, err := opts.Reader.Read(ctx, path)

		if err != nil {
			return nil, fmt.Errorf("Failed to open %s for reading, %w", path, err)
		}

		defer fh.Close()

		source, err := io.ReadAll(fh)

		if err != nil {
			return nil, fmt.Errorf("Failed to read body from %s, %w", path, err)
		}

		target, err := json.Marshal(r, json.Deterministic(true))

		if err != nil {
			return nil, fmt.Errorf("Failed to marshal %s, %w", path, err)
		}

		target, err = AppendPropertiesWithJSON(ctx, opts, source, target)

		if err != nil {
			return nil, err
		}

		var props *PropertiesResponse
		err = json.Unmarshal(target, &props)

		if err != nil {
			return nil, fmt.Errorf("Failed to unmarshal props for %s, %w", path, err)
		}

		new_results[idx] = props
	}

	props_rsp := &PropertiesResponseResults{
		Properties: new_results,
	}

	return props_rsp, nil
}

// AppendPropertiesWithJSON copies the properties named in opts.Keys from the JSON "source" in to the JSON "target"
// and returns the updated target. Keys that are not present in source are skipped.
func AppendPropertiesWithJSON(ctx context.Context, opts *PropertiesResponseOptions, source []byte, target []byte) ([]byte, error) {

	var err error

	for _, e := range opts.Keys {

		paths := make([]string, 0)

		if strings.HasSuffix(e, "*") || strings.HasSuffix(e, ":") {

			e = strings.Replace(e, "*", "", -1)

			var props gjson.Result

			if opts.SourcePrefix != "" {
				props = gjson.GetBytes(source, opts.SourcePrefix)
			} else {
				props = gjson.ParseBytes(source)
			}

			for k, _ := range props.Map() {

				if strings.HasPrefix(k, e) {
					paths = append(paths, k)
				}
			}

		} else {
			paths = append(paths, e)
		}

		for _, p := range paths {

			get_path := p
			set_path := p

			if opts.SourcePrefix != "" {
				get_path = fmt.Sprintf("%s.%s", opts.SourcePrefix, get_path)
			}

			if opts.TargetPrefix != "" {
				set_path = fmt.Sprintf("%s.%s", opts.TargetPrefix, p)
			}

			v := gjson.GetBytes(source, get_path)

			/*
				log.Println("GET", get_path)
				log.Println("SET", set_path)
				log.Println("VALUE", v.Value())
			*/

			if !v.Exists() {
				continue
			}

			target, err = sjson.SetBytes(target, set_path, v.Value())

			if err != nil {
				return nil, fmt.Errorf("Failed to set %s, %w", set_path, err)
			}
		}
	}

	return target, nil
}
