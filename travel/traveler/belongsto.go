package traveler

import (
	"context"
	"fmt"
	"io"

	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// BelongsToTravelFunc defines a custom callback function to be invoked for records matching a "wof:belongsto"
// condition. It receives the body of the record and the matching ID that it belongs to.
type BelongsToTravelFunc func(context.Context, []byte, int64) error

// BelongsToTraveler iterates over records and invokes Callback for those matching its belongs-to criteria.
type BelongsToTraveler struct {
	// Callback is a `BelongsToTravelFunc` function to be invoked for records matching a "wof:belongsto" condition.
	Callback BelongsToTravelFunc
	// IteratorURI is a valid `whosonfirst/go-whosonfirst/v5/iterate` URI used to crawl (iterate) records.
	IteratorURI string
	// BelongsTo is the list of WOF IDs that matching records should belong to.
	BelongsTo []int64
}

// NewDefaultBelongsToTravelFunc returns a `BelongsToTravelFunc` instance that prints metadata about records
// matching a "wof:belongsto" condition to STDOUT.
func NewDefaultBelongsToTravelFunc() (BelongsToTravelFunc, error) {

	cb := func(ctx context.Context, f []byte, container_id int64) error {

		id, err := properties.Id(f)

		if err != nil {
			return fmt.Errorf("Failed to derive ID, %w", err)
		}

		name, err := properties.Name(f)

		if err != nil {
			return fmt.Errorf("Failed to derive name, %w", err)
		}

		fmt.Printf("%s (%d) belongs to %d\n", name, id, container_id)
		return nil
	}

	return cb, nil
}

// NewDefaultBelongsToTraveler returns a `BelongsToTraveler` with default values. Specifically
// one that expects to iterate documents in `repo://` mode, using a default callback function (defined
// by `NewDefaultBelongsToTravelFunc`) and an empty list of the IDs that matching records should belong
// to.
func NewDefaultBelongsToTraveler() (*BelongsToTraveler, error) {

	cb, err := NewDefaultBelongsToTravelFunc()

	if err != nil {
		return nil, fmt.Errorf("Failed to create DefaultBelongsToTravelFunc, %v", err)
	}

	belongs := make([]int64, 0)

	t := BelongsToTraveler{
		Callback:    cb,
		IteratorURI: "repo://",
		BelongsTo:   belongs,
	}

	return &t, nil
}

// Travel iterates through all the records emitted by 'uris', skipping alternate geometry files, and invokes
// `t.Callback` once for each "wof:belongsto" value of a record that matches one of the IDs defined in `t.BelongsTo`.
func (t *BelongsToTraveler) Travel(ctx context.Context, uris ...string) error {

	iter, err := iterate.NewIterator(ctx, t.IteratorURI)

	if err != nil {
		return fmt.Errorf("Failed to create new iterator, %w", err)
	}

	for rec, err := range iter.Iterate(ctx, uris...) {

		if err != nil {
			return fmt.Errorf("Failed to iterate URIs, %w", err)
		}

		defer rec.Body.Close()

		is_alt, err := uri.IsAltFile(rec.Path)

		if err != nil {
			return fmt.Errorf("Failed to determine whether %s is alt file, %w", rec.Path, err)
		}

		if is_alt {
			continue
		}

		f, err := io.ReadAll(rec.Body)

		if err != nil {
			return fmt.Errorf("Unable to load '%s' because %w", rec.Path, err)
		}

		belongs_to := properties.BelongsTo(f)

		for _, id := range belongs_to {

			for _, test := range t.BelongsTo {

				if test != id {
					continue
				}

				err := t.Callback(ctx, f, id)

				if err != nil {
					return fmt.Errorf("Unable to process '%s' because %w", rec.Path, err)
				}
			}
		}
	}

	return nil
}
