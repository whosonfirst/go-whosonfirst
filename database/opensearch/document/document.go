package document

import (
	"context"
)

// PrepareDocumentFunc is a common method signature for updating a Who's On First document for indexing in OpenSearch.
type PrepareDocumentFunc func(context.Context, []byte) ([]byte, error)

func appendCommonSpelunkerProperties(ctx context.Context, body []byte) ([]byte, error) {

	body, err := AppendNameStats(ctx, body)

	if err != nil {
		return nil, err
	}

	body, err = AppendConcordancesStats(ctx, body)

	if err != nil {
		return nil, err
	}

	body, err = AppendConcordancesMachineTags(ctx, body)

	if err != nil {
		return nil, err
	}

	body, err = AppendPlacetypeDetails(ctx, body)

	if err != nil {
		return nil, err
	}

	return body, nil
}
