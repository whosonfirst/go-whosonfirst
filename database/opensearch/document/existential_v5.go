package document

import (
	"context"
	"fmt"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
)

// SpelunkerV5AltLabel resolves the two source label conventions from bare
// properties. The writer and the indexed document must agree on identity.
func SpelunkerV5AltLabel(body []byte) (string, error) {

	label := ""
	keys := []string{"src:alt_label", "wof:alt_label"}

	for _, key := range keys {

		value := gjson.GetBytes(body, key)

		if value.Type == gjson.Null || value.Raw == `""` {
			continue
		}

		if value.Type != gjson.String {
			return "", fmt.Errorf("Expected a string for %s", key)
		}

		candidate := value.String()

		if label != "" && candidate != label {
			return "", fmt.Errorf("Conflicting src:alt_label and wof:alt_label")
		}

		label = candidate
	}

	return label, nil
}

// AppendSpelunkerV5ExistentialDetails derives index fields from a single bare
// properties document. It never infers current status or reciprocal links.
func AppendSpelunkerV5ExistentialDetails(ctx context.Context, body []byte) ([]byte, error) {

	err := ctx.Err()

	if err != nil {
		return nil, err
	}

	aliases := []string{
		"wof:is_ceased",
		"wof:is_superseded",
		"wof:is_superseding",
		"wof:is_alt",
	}

	for _, alias := range aliases {

		value := gjson.GetBytes(body, alias)

		if value.Exists() {
			return nil, fmt.Errorf("Source property %s conflicts with a v5 OpenSearch field alias", alias)
		}
	}

	label, err := SpelunkerV5AltLabel(body)

	if err != nil {
		return nil, err
	}

	// The SPR property helpers expect a Feature, not a properties object.
	feature, err := sjson.SetRawBytes([]byte(`{}`), "properties", body)

	if err != nil {
		return nil, fmt.Errorf("Failed to assign properties, %w", err)
	}

	ceased, err := properties.IsCeased(feature)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive mz:is_ceased, %w", err)
	}

	deprecated, err := properties.IsDeprecated(feature)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive mz:is_deprecated, %w", err)
	}

	superseded, err := properties.IsSuperseded(feature)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive mz:is_superseded, %w", err)
	}

	superseding, err := properties.IsSuperseding(feature)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive mz:is_superseding, %w", err)
	}

	fields := make(map[string]any)
	fields["mz:is_ceased"] = ceased.Flag()
	fields["mz:is_deprecated"] = deprecated.Flag()
	fields["mz:is_superseded"] = superseded.Flag()
	fields["mz:is_superseding"] = superseding.Flag()
	fields["graph_is_principal"] = label == ""
	fields["mz:is_alt"] = 0

	existing_label := gjson.GetBytes(body, "alt_label")

	if label != "" {
		fields["mz:is_alt"] = 1
		fields["alt_label"] = label
	} else if existing_label.Exists() {
		return nil, fmt.Errorf("Unexpected alt_label on a principal record")
	}

	for key, value := range fields {

		existing := gjson.GetBytes(body, key)

		if existing.Exists() {

			matches := existing.Raw == fmt.Sprint(value)

			if key == "alt_label" {
				matches = existing.Type == gjson.String && existing.String() == label
			}

			if !matches {
				return nil, fmt.Errorf("Source property %s conflicts with derived value %v", key, value)
			}

			continue
		}

		body, err = sjson.SetBytes(body, key, value)

		if err != nil {
			return nil, fmt.Errorf("Failed to set %s, %w", key, err)
		}
	}

	return body, nil
}
