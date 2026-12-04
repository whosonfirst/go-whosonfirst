package sources

import (
	"embed"
	"encoding/json"
	"errors"
	"log"
)

// FS contains the embedded JSON source specification files.
//
//go:embed *.json
var FS embed.FS

// WOFSource describes an individual Who's On First data source.
type WOFSource struct {
	Id          int64  `json:"id"`
	Fullname    string `json:"fullname"`
	Name        string `json:"name"`
	Prefix      string `json:"prefix"`
	Key         string `json:"key"`
	URL         string `json:"url"`
	License     string `json:"license"`
	Description string `json:"description"`
}

// WOFSourceSpecification maps source keys to their `WOFSource` definitions.
type WOFSourceSpecification map[string]WOFSource

var specification *WOFSourceSpecification

func init() {

	r, err := FS.Open("spec.json")

	if err != nil {
		log.Fatalf("Failed to open spec for reading, %v", err)
	}

	defer r.Close()

	dec := json.NewDecoder(r)
	err = dec.Decode(&specification)

	if err != nil {
		log.Fatalf("Failed to decode spec, %v", err)
	}

}

// Spec returns the source specification loaded from spec.json at package initialization. The error is always nil.
func Spec() (*WOFSourceSpecification, error) {

	return specification, nil
}

// IsValidSource returns true if 'source' matches the prefix or name of any known source.
func IsValidSource(source string) bool {

	for _, details := range *specification {

		switch {
		case details.Prefix == source:
			return true
		case details.Name == source:
			return true
		default:
			// continue
		}
	}

	return false
}

// IsValidSourceId returns true if 'source_id' is the ID of any known source.
func IsValidSourceId(source_id int64) bool {

	for _, details := range *specification {

		if details.Id == source_id {
			return true
		}
	}

	return false
}

// GetSourceByPrefix returns the source whose prefix is 'source', or an error if there is none.
func GetSourceByPrefix(source string) (*WOFSource, error) {

	for _, details := range *specification {

		if details.Prefix == source {
			return &details, nil
		}
	}

	return nil, errors.New("Invalid source")
}

// GetSourceByName returns the source whose name is 'source', or an error if there is none.
func GetSourceByName(source string) (*WOFSource, error) {

	for _, details := range *specification {

		if details.Name == source {
			return &details, nil
		}
	}

	return nil, errors.New("Invalid source")
}

// GetSourceById returns the source whose ID is 'source_id', or an error if there is none.
func GetSourceById(source_id int64) (*WOFSource, error) {

	for _, details := range *specification {

		if details.Id == source_id {
			return &details, nil
		}
	}

	return nil, errors.New("Invalid source")
}
