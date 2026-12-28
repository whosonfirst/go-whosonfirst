package cache

import (
	"fmt"
	"time"
)

// FEATURES_CACHE_TABLE is the name of the table (or collection) used to store cached features.
const FEATURES_CACHE_TABLE string = "pmtiles_features"

// JSON-encoding features is not ideal given the known performance issues around marshaling
// and unmarshaling JSON but everything else fails at some stage with type issues so this will
// do for now. Note that we are using json-iterator/go as a orb/geojson custom marshaler/unmarshaler
// which is configured by the geojson package (imported in pmtiles/pmtiles.go).

// FeatureCache is a cached, JSON-encoded, feature.
type FeatureCache struct {
	// Created is the Unix time, in seconds, at which the record was created.
	Created int64 `json:"created"`
	// Id is the feature ID (see FeatureIdFromBytes).
	Id string `json:"id"` // this is a string rather than int64 because it might include an alt label
	// Body is the JSON-encoded feature.
	Body string `json:"body"`
}

// NewFeatureCache returns a new FeatureCache for the JSON-encoded feature, with Created set to the current Unix time.
// It returns an error if the feature ID cannot be derived.
func NewFeatureCache(body []byte) (*FeatureCache, error) {

	f_id, err := FeatureIdFromBytes(body)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive feature ID, %w", err)
	}

	now := time.Now()
	ts := now.Unix()

	fc := &FeatureCache{
		Created: ts,
		Id:      f_id,
		Body:    string(body),
	}

	return fc, nil
}
