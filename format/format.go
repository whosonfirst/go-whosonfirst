package format

import (
	"bytes"
	"encoding/json/v2"
	"fmt"

	"github.com/paulmach/orb/geojson"
	"github.com/tidwall/pretty"
)

// indent is the two space indent used in formatted documents.
const indent = "  "

// FormatBytes formats a Who's On First GeoJSON document.
func FormatBytes(b []byte) ([]byte, error) {

	f, err := geojson.UnmarshalFeature(b)

	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal bytes in to Feature, %w", err)
	}

	return FormatFeature(f)
}

// FormatFeature transforms a Feature into a correctly formatted WOF file.
func FormatFeature(feature *geojson.Feature) ([]byte, error) {
	var buf bytes.Buffer

	_, err := buf.WriteString("{\n")
	if err != nil {
		return buf.Bytes(), err
	}

	err = writeKey(&buf, "id", feature.ID, true, false)
	if err != nil {
		return buf.Bytes(), err
	}

	err = writeKey(&buf, "type", "Feature", true, false)
	if err != nil {
		return buf.Bytes(), err
	}

	err = writeKey(&buf, "properties", feature.Properties, true, false)
	if err != nil {
		return buf.Bytes(), err
	}

	err = writeKey(&buf, "bbox", feature.BBox, true, false)
	if err != nil {
		return buf.Bytes(), err
	}

	// See this? It's important. For whatever reason orb/geojson.Feature.Geometry is of
	// type orb.Geometry (rather than orb/geojson.Geometry). Computers...

	err = writeKey(&buf, "geometry", geojson.NewGeometry(feature.Geometry), false, true)
	if err != nil {
		return buf.Bytes(), err
	}

	_, err = buf.WriteString("\n}\n")
	if err != nil {
		return buf.Bytes(), err
	}

	return buf.Bytes(), nil
}

// writeKey writes 'key' and the JSON encoding of 'value' to buf as an indented object member. The value is
// pretty-printed with sorted keys if usePretty is true and compacted otherwise. Unless lastLine is true the member is
// followed by a comma and newline.
func writeKey(buf *bytes.Buffer, key string, value any, usePretty, lastLine bool) error {
	valueJSON, err := json.Marshal(value, json.Deterministic(true))
	if err != nil {
		return err
	}

	if usePretty {
		prefix := indent
		prettyOpts := &pretty.Options{Indent: indent, SortKeys: true, Prefix: prefix}
		valueJSON = pretty.PrettyOptions(valueJSON, prettyOpts)
		// Trim the newline that comes back from pretty, so we can control it last
		valueJSON = valueJSON[:len(valueJSON)-1]
		// Trim the first prefix
		valueJSON = valueJSON[len(indent):]
	} else {
		valueJSON = pretty.Ugly(valueJSON)
	}

	trailing := ",\n"
	if lastLine {
		trailing = ""
	}

	_, err = buf.WriteString(indent)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(buf, "\"%s\": %s%s", key, valueJSON, trailing)
	return err
}
