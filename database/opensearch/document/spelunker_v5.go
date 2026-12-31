package document

import (
	"context"
	"fmt"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"github.com/whosonfirst/go-whosonfirst/v5/graph"
)

// PrepareSpelunkerV5Document prepares a GeoJSON feature for the v5 index.
func PrepareSpelunkerV5Document(ctx context.Context, body []byte) ([]byte, error) {

	// Keep the original number tokens: a float64 round trip can change long IDs.
	props := gjson.GetBytes(body, "properties")
	geom := gjson.GetBytes(body, "geometry")

	if !props.IsObject() || !geom.Exists() {
		return nil, fmt.Errorf("Expected feature properties and geometry")
	}

	doc := []byte(props.Raw)
	geom_type := geom.Get("type")

	if geom_type.Exists() {
		var err error
		doc, err = sjson.SetBytes(doc, "geom:type", geom_type.String())

		if err != nil {
			return nil, fmt.Errorf("Failed to set geom:type, %w", err)
		}
	}

	return AppendSpelunkerV5Properties(ctx, doc)
}

// AppendSpelunkerV5Properties enriches a bare properties document without
// flattening or replacing the original hierarchy branches.
func AppendSpelunkerV5Properties(ctx context.Context, body []byte) ([]byte, error) {

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	rec, err := graph.NewRecordFromProperties(body)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse graph properties, %w", err)
	}

	doc, err := AppendSpelunkerV2Properties(ctx, body)

	if err != nil {
		return nil, err
	}

	principal := gjson.GetBytes(body, "src:alt_label").String() == "" && gjson.GetBytes(body, "wof:alt_label").String() == ""
	doc, err = sjson.SetBytes(doc, "graph_is_principal", principal)

	if err != nil {
		return nil, fmt.Errorf("Failed to set graph_is_principal, %w", err)
	}

	ids := rec.AncestorIDs()
	if ids == nil {
		ids = []int64{}
	}

	doc, err = sjson.SetBytes(doc, "hierarchy_ids", ids)

	if err != nil {
		return nil, fmt.Errorf("Failed to set hierarchy_ids, %w", err)
	}

	return doc, nil
}
