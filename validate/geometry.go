package validate

import (
	"encoding/json/v2"
	"fmt"
)

// geometryDocument is the part of a GeoJSON feature read by ValidateGeometry.
type geometryDocument struct {
	// Geometry is the feature's geometry, or nil if it is null or missing.
	Geometry *geometryObject `json:"geometry"`
}

// geometryObject is an undecoded GeoJSON geometry object.
type geometryObject struct {
	// Type is the GeoJSON geometry type.
	Type string `json:"type"`
	// Coordinates is the decoded "coordinates" member, used by all types except GeometryCollection.
	Coordinates any `json:"coordinates"`
	// Geometries holds the members of a GeometryCollection.
	Geometries []geometryObject `json:"geometries"`
}

// ValidateGeometry checks that the geometry of body has a supported type, correctly nested and non-empty coordinate
// arrays (or, for a GeometryCollection, at least one valid geometry) and exactly two numeric values in every position.
// Records with a null or missing geometry are considered valid. This is checked against the raw bytes because GeoJSON
// decoders (notably paulmach/orb) silently turn a malformed position such as `[]` in to `[0,0]`.
func ValidateGeometry(body []byte) error {

	var doc geometryDocument

	// GeoJSON member names are case-sensitive so a mis-cased "type" or "coordinates" is reported
	// as an unsupported geometry rather than being silently accepted.
	err := json.Unmarshal(body, &doc)

	if err != nil {
		return fmt.Errorf("Failed to parse geometry, %w", err)
	}

	if doc.Geometry == nil {
		return nil
	}

	return validateGeometryObject(doc.Geometry)
}

// validateGeometryObject applies the checks described in ValidateGeometry to 'g', recursing in to GeometryCollections.
func validateGeometryObject(g *geometryObject) error {

	depth := -1

	switch g.Type {
	case "Point":
		depth = 0
	case "MultiPoint", "LineString":
		depth = 1
	case "Polygon", "MultiLineString":
		depth = 2
	case "MultiPolygon":
		depth = 3
	case "GeometryCollection":

		if len(g.Geometries) == 0 {
			return fmt.Errorf("GeometryCollection has no geometries")
		}

		for i := range g.Geometries {

			err := validateGeometryObject(&g.Geometries[i])

			if err != nil {
				return fmt.Errorf("Invalid geometry at index %d, %w", i, err)
			}
		}

		return nil
	default:
		return fmt.Errorf("unsupported geometry type '%s'", g.Type)
	}

	if g.Coordinates == nil {
		return fmt.Errorf("%s geometry is missing coordinates", g.Type)
	}

	err := validatePositions(g.Coordinates, depth)

	if err != nil {
		return fmt.Errorf("Invalid %s geometry, %w", g.Type, err)
	}

	return nil
}

// validatePositions checks that 'v' is a 'depth'-level nesting of non-empty arrays of positions (a depth of zero means
// that 'v' is itself a position).
func validatePositions(v any, depth int) error {

	list, ok := v.([]any)

	if !ok {
		return fmt.Errorf("expected an array of coordinates")
	}

	if depth > 0 {

		// Empty geometries would otherwise be assigned a made-up centroid and bounding box
		if len(list) == 0 {
			return fmt.Errorf("coordinates array is empty")
		}

		for _, child := range list {

			err := validatePositions(child, depth-1)

			if err != nil {
				return err
			}
		}

		return nil
	}

	// Who's On First geometries are 2D and the formatter drops any additional values.
	if len(list) != 2 {
		return fmt.Errorf("position has %d values, expected 2", len(list))
	}

	for _, n := range list {

		if _, ok := n.(float64); !ok {
			return fmt.Errorf("position contains a non-numeric value")
		}
	}

	return nil
}
