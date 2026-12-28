package strategy

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	wof_reader "github.com/whosonfirst/go-whosonfirst/v5/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// The "simple" strategies pick ONE candidate and copy its identity, country and hierarchy verbatim on to the record
// (the record is NOT added to the copied hierarchy; use "whosonfirst://" for that). They differ only in what happens
// when there isn't exactly one obvious candidate:
//
//	scheme        no candidates                     several candidates
//	------------  --------------------------------  ---------------------------
//	first://      error                             the first one
//	forgiving://  `wof:parent_id` = -1, no error    the first one
//	single://     error                             error
//
// They look at `Context.Candidates` only and ignore `Context.Parents`.

func init() {

	schemes_fn := map[string]StrategyInitializationFunc{
		"first":     NewFirstStrategy,
		"forgiving": NewForgivingStrategy,
		"single":    NewSingleStrategy,
	}

	ctx := context.Background()

	for scheme, fn := range schemes_fn {
		MustRegisterStrategy(ctx, scheme, fn)
	}
}

// simpleStrategy is the Strategy behind "first://", "forgiving://" and "single://".
type simpleStrategy struct {
	CandidateOptions
	// choose returns the chosen candidate, nil for "none" or an error to abort.
	choose func(candidates []spr.StandardPlacesResult) (spr.StandardPlacesResult, error)
}

// NewFirstStrategy returns a Strategy that uses the first candidate and fails if there are none.
func NewFirstStrategy(ctx context.Context, uri string) (Strategy, error) {

	return newSimpleStrategy(uri, func(candidates []spr.StandardPlacesResult) (spr.StandardPlacesResult, error) {

		if len(candidates) == 0 {
			return nil, fmt.Errorf("No results")
		}

		return candidates[0], nil
	})
}

// NewForgivingStrategy returns a Strategy that uses the first candidate or, if there are none, sets `wof:parent_id` to -1.
func NewForgivingStrategy(ctx context.Context, uri string) (Strategy, error) {

	return newSimpleStrategy(uri, func(candidates []spr.StandardPlacesResult) (spr.StandardPlacesResult, error) {

		if len(candidates) == 0 {
			return nil, nil
		}

		return candidates[0], nil
	})
}

// NewSingleStrategy returns a Strategy that uses the candidate if there is exactly one and fails otherwise.
func NewSingleStrategy(ctx context.Context, uri string) (Strategy, error) {

	return newSimpleStrategy(uri, func(candidates []spr.StandardPlacesResult) (spr.StandardPlacesResult, error) {

		if len(candidates) != 1 {
			return nil, fmt.Errorf("Number of results != 1")
		}

		return candidates[0], nil
	})
}

// newSimpleStrategy returns a simpleStrategy using 'choose' and the candidate options in 'uri'.
func newSimpleStrategy(uri string, choose func([]spr.StandardPlacesResult) (spr.StandardPlacesResult, error)) (Strategy, error) {

	opts, err := newCandidateOptions(uri)

	if err != nil {
		return nil, err
	}

	return &simpleStrategy{
		CandidateOptions: opts,
		choose:           choose,
	}, nil
}

// Resolve implements `Strategy`.
func (s *simpleStrategy) Resolve(ctx context.Context, c *Context) (*Resolution, error) {

	parent_spr, err := s.choose(c.Candidates)

	if err != nil {
		return nil, err
	}

	if parent_spr == nil {

		slog.Debug("Simple strategy found no candidates; setting wof:parent_id to -1", "id", c.Id, "placetype", c.Placetype)
		unknown := PARENT_ID_UNKNOWN

		return &Resolution{
			ParentId: &unknown,
			Reason:   "no candidates",
		}, nil
	}

	parent_id, err := strconv.ParseInt(parent_spr.Id(), 10, 64)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse ID (%s), %w", parent_spr.Id(), err)
	}

	parent_body, err := wof_reader.LoadBytes(ctx, c.Reader, parent_id)

	if err != nil {
		return nil, fmt.Errorf("Failed to load body for %d, %w", parent_id, err)
	}

	country := properties.Country(parent_body)

	slog.Debug("Simple strategy selected parent candidate", "id", c.Id, "parent_id", parent_id, "country", country, "candidates", len(c.Candidates))

	return &Resolution{
		ParentId:    &parent_id,
		Country:     &country,
		Hierarchies: properties.Hierarchies(parent_body),
		Reason:      fmt.Sprintf("copied from %d", parent_id),
	}, nil
}
